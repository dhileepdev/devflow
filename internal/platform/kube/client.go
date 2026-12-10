package kube

import (
	"fmt"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	// Support kubeconfigs using OIDC auth-provider.
	_ "k8s.io/client-go/plugin/pkg/client/auth"
)

type Options struct {
	Kubeconfig string
	Context    string
	Namespace  string
	Timeout    time.Duration
}

func (o Options) Validate() error {
	if strings.TrimSpace(o.Context) == "" {
		return fmt.Errorf(
			"explicit Kubernetes context is required",
		)
	}

	if problems := validation.IsDNS1123Label(
		o.Namespace,
	); len(problems) > 0 {
		return fmt.Errorf(
			"invalid namespace: %s",
			strings.Join(problems, "; "),
		)
	}

	if o.Timeout <= 0 {
		return fmt.Errorf(
			"positive request timeout is required",
		)
	}

	return nil
}

func NewClient(
	opts Options,
) (kubernetes.Interface, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	loadingRules :=
		clientcmd.NewDefaultClientConfigLoadingRules()

	if opts.Kubeconfig != "" {
		loadingRules.ExplicitPath = opts.Kubeconfig
	}

	overrides := &clientcmd.ConfigOverrides{
		CurrentContext: opts.Context,
	}

	loader :=
		clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			loadingRules,
			overrides,
		)

	config, err := loader.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf(
			"load Kubernetes client configuration: %w",
			err,
		)
	}

	if config.TLSClientConfig.Insecure {
		return nil, fmt.Errorf(
			"insecure Kubernetes TLS configuration is not allowed",
		)
	}

	config.Timeout = opts.Timeout
	config.QPS = 5
	config.Burst = 10
	config.UserAgent = "devflow-shipguard"

	client, err := kubernetes.NewForConfig(
		config,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"construct Kubernetes client: %w",
			err,
		)
	}

	return client, nil
}
