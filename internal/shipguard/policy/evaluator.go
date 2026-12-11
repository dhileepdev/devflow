package policy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/rego"
)

const (
	maxPolicySize = 256 * 1024
	maxContainers = 1000
)

type Evaluator struct {
	query   rego.PreparedEvalQuery
	digest  string
	timeout time.Duration
}

type rawDecision struct {
	Version    string      `json:"version"`
	Violations []Violation `json:"violations"`
}

func restrictedCapabilities() *ast.Capabilities {
	capabilities := ast.CapabilitiesForThisVersion()

	blocked := map[string]bool{
		"http.send":     true,
		"net.lookup_ip": true,
		"opa.runtime":   true,
		"time.now_ns":   true,
		"rand.intn":     true,
		"uuid.rfc4122":  true,
		"print":         true,
		"trace":         true,
		"graphql.parse": true,
	}

	allowed := make(
		[]*ast.Builtin,
		0,
		len(capabilities.Builtins),
	)

	for _, builtin := range capabilities.Builtins {
		if !blocked[builtin.Name] {
			allowed = append(allowed, builtin)
		}
	}

	capabilities.Builtins = allowed

	return capabilities
}

func NewEvaluator(
	ctx context.Context,
	source []byte,
	timeout time.Duration,
) (*Evaluator, error) {
	if len(source) == 0 ||
		len(source) > maxPolicySize {

		return nil, fmt.Errorf(
			"invalid policy source size",
		)
	}

	if timeout <= 0 || timeout > 30*time.Second {
		return nil, fmt.Errorf(
			"invalid policy timeout",
		)
	}

	compileCtx, cancel := context.WithTimeout(
		ctx,
		timeout,
	)
	defer cancel()

	query, err := rego.New(
		rego.Query("data.shipguard.workload.decision"),
		rego.Module("workload.rego", string(source)),
		rego.Capabilities(restrictedCapabilities()),
		rego.StrictBuiltinErrors(true),
	).PrepareForEval(compileCtx)

	if err != nil {
		return nil, fmt.Errorf(
			"prepare policy: %w",
			err,
		)
	}

	hash := sha256.Sum256(source)

	return &Evaluator{
		query:   query,
		digest:  hex.EncodeToString(hash[:]),
		timeout: timeout,
	}, nil
}

func validateInput(input Input) error {
	switch input.Environment {
	case Development, Production:
	default:
		return fmt.Errorf("unsupported environment")
	}

	workload := input.Workload

	if workload.Kind == "" ||
		workload.Name == "" ||
		workload.Namespace == "" {

		return fmt.Errorf("incomplete workload identity")
	}

	if len(workload.Containers) == 0 ||
		len(workload.Containers) > maxContainers {

		return fmt.Errorf("invalid container count")
	}

	names := make(map[string]bool)

	for _, container := range workload.Containers {
		if strings.TrimSpace(container.Name) == "" ||
			strings.TrimSpace(container.Image) == "" {

			return fmt.Errorf(
				"incomplete container identity",
			)
		}

		if names[container.Name] {
			return fmt.Errorf(
				"duplicate container name",
			)
		}

		names[container.Name] = true

		if container.Registry != registryOf(
			container.Image,
		) {
			return fmt.Errorf(
				"inconsistent registry evidence",
			)
		}

		if container.DigestPinned != digestPinned(
			container.Image,
		) {
			return fmt.Errorf(
				"inconsistent image digest evidence",
			)
		}
	}

	return nil
}

func (e *Evaluator) Evaluate(
	ctx context.Context,
	input Input,
) Decision {
	result := Decision{
		Status:       Unknown,
		PolicySHA256: e.digest,
		Violations:   make([]Violation, 0),
	}

	if err := validateInput(input); err != nil {
		result.Error = err.Error()
		return result
	}

	evalCtx, cancel := context.WithTimeout(
		ctx,
		e.timeout,
	)
	defer cancel()

	results, err := e.query.Eval(
		evalCtx,
		rego.EvalInput(input),
	)

	if err != nil {
		result.Error = "policy evaluation failed"
		return result
	}

	if len(results) != 1 ||
		len(results[0].Expressions) != 1 {

		result.Error = "undefined or ambiguous decision"
		return result
	}

	encoded, err := json.Marshal(
		results[0].Expressions[0].Value,
	)

	if err != nil {
		result.Error = "encode policy decision"
		return result
	}

	var decision rawDecision

	if err := json.Unmarshal(
		encoded,
		&decision,
	); err != nil {

		result.Error = "invalid policy decision"
		return result
	}

	if decision.Version != "1" ||
		decision.Violations == nil {

		result.Error = "unsupported decision contract"
		return result
	}

	for _, violation := range decision.Violations {
		if violation.ID == "" ||
			violation.Message == "" ||
			violation.Severity != "error" {

			result.Error = "invalid policy violation"
			return result
		}
	}

	sort.Slice(
		decision.Violations,
		func(i, j int) bool {
			a := decision.Violations[i]
			b := decision.Violations[j]

			if a.ID != b.ID {
				return a.ID < b.ID
			}

			if a.Container != b.Container {
				return a.Container < b.Container
			}

			return a.Message < b.Message
		},
	)

	result.Violations = decision.Violations
	result.Status = Pass

	if len(result.Violations) > 0 {
		result.Status = Fail
	}

	return result
}
