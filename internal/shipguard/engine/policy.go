package engine

import (
	"fmt"
	"strings"
)

type ResourcePolicy struct {
	RequireCPURequest    bool `yaml:"requireCPURequest" json:"requireCPURequest"`
	RequireMemoryRequest bool `yaml:"requireMemoryRequest" json:"requireMemoryRequest"`
	RequireCPULimit      bool `yaml:"requireCPULimit" json:"requireCPULimit"`
	RequireMemoryLimit   bool `yaml:"requireMemoryLimit" json:"requireMemoryLimit"`

	IncludeInitContainers bool `yaml:"includeInitContainers" json:"includeInitContainers"`

	RequestSeverity Severity `yaml:"requestSeverity" json:"requestSeverity"`
	LimitSeverity   Severity `yaml:"limitSeverity" json:"limitSeverity"`

	Exemptions []ResourceExemption `yaml:"exemptions" json:"exemptions"`
}

type ResourceExemption struct {
	Namespace     string   `yaml:"namespace" json:"namespace"`
	Kind          string   `yaml:"kind" json:"kind"`
	Workload      string   `yaml:"workload" json:"workload"`
	ContainerName string   `yaml:"containerName" json:"containerName"`
	RuleIDs       []string `yaml:"ruleIds" json:"ruleIds"`
	Reason        string   `yaml:"reason" json:"reason"`
}

func DefaultResourcePolicy() ResourcePolicy {
	return ResourcePolicy{
		RequireCPURequest:     true,
		RequireMemoryRequest:  true,
		RequireCPULimit:       false,
		RequireMemoryLimit:    true,
		IncludeInitContainers: true,
		RequestSeverity:       SeverityError,
		LimitSeverity:         SeverityError,
	}
}

func (p ResourcePolicy) Validate() error {
	if !p.RequestSeverity.Valid() {
		return fmt.Errorf(
			"invalid request severity: %s",
			p.RequestSeverity,
		)
	}

	if !p.LimitSeverity.Valid() {
		return fmt.Errorf(
			"invalid limit severity: %s",
			p.LimitSeverity,
		)
	}

	for i, exemption := range p.Exemptions {
		if strings.TrimSpace(exemption.Namespace) == "" ||
			strings.TrimSpace(exemption.Kind) == "" ||
			strings.TrimSpace(exemption.Workload) == "" ||
			strings.TrimSpace(exemption.ContainerName) == "" {
			return fmt.Errorf(
				"exemption %d requires an exact workload identity",
				i,
			)
		}

		if strings.TrimSpace(exemption.Reason) == "" {
			return fmt.Errorf(
				"exemption %d requires a reason",
				i,
			)
		}

		if len(exemption.RuleIDs) == 0 {
			return fmt.Errorf(
				"exemption %d has no rule IDs",
				i,
			)
		}

		for _, id := range exemption.RuleIDs {
			if id != "SG003" && id != "SG004" {
				return fmt.Errorf(
					"rule %s cannot be exempted by resource policy",
					id,
				)
			}
		}
	}

	return nil
}

func (p ResourcePolicy) AppliesTo(
	item Resource,
	ruleID string,
) bool {
	if !item.NativeManifest {
		return false
	}

	if item.ContainerType == "initContainers" &&
		!p.IncludeInitContainers {
		return false
	}

	for _, exemption := range p.Exemptions {
		if exemption.Namespace != item.Namespace ||
			exemption.Kind != item.Kind ||
			exemption.Workload != item.WorkloadName ||
			exemption.ContainerName != item.ContainerName {
			continue
		}

		for _, id := range exemption.RuleIDs {
			if id == ruleID {
				return false
			}
		}
	}

	return true
}
