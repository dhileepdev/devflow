package engine

import "fmt"

type Resource struct {
	Name            string `json:"name"`
	RequestMilliCPU *int64 `json:"requestMilliCPU"`
	LimitMilliCPU   *int64 `json:"limitMilliCPU"`
	RequestMiB      *int64 `json:"requestMiB"`
	LimitMiB        *int64 `json:"limitMiB"`
}
type Finding struct {
	RuleID   string `json:"ruleId"`
	Resource string `json:"resource"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}
type Report struct {
	SchemaVersion int       `json:"schemaVersion"`
	Findings      []Finding `json:"findings"`
}

func Check(resources []Resource) (Report, error) {
	report := Report{SchemaVersion: 1, Findings: []Finding{}}
	if len(resources) == 0 {
		return report, fmt.Errorf("at least one resource required")
	}
	seen := map[string]bool{}
	for _, r := range resources {
		if r.Name == "" || seen[r.Name] {
			return report, fmt.Errorf("empty or duplicate resource name: %q", r.Name)
		}
		seen[r.Name] = true
		for _, p := range []*int64{r.RequestMilliCPU, r.LimitMilliCPU, r.RequestMiB, r.LimitMiB} {
			if p != nil && *p < 0 {
				return report, fmt.Errorf("negative quantity for %s", r.Name)
			}
		}
		for _, v := range []struct {
			id, unit       string
			request, limit *int64
		}{{"SG001", "mCPU", r.RequestMilliCPU, r.LimitMilliCPU}, {"SG002", "MiB", r.RequestMiB, r.LimitMiB}} {
			if v.request != nil && v.limit != nil && *v.request > *v.limit {
				report.Findings = append(report.Findings, Finding{v.id, r.Name, "error", fmt.Sprintf("request %d %s exceeds limit %d %s", *v.request, v.unit, *v.limit, v.unit)})
			}
		}
	}
	return report, nil
}
