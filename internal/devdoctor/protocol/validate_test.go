package protocol

import "testing"

func validRequest() Request {
	return Request{
		Version: Version,
		Target: Target{
			Context:   "development",
			Namespace: "payments",
			Kind:      "deployment",
			Name:      "payments-api",
		},
	}
}

func validResponse() Response {
	return Response{
		Version:  Version,
		Target:   validRequest().Target,
		Status:   StatusDiagnosed,
		Complete: true,
		Evidence: []Evidence{
			{
				ID:      "E001",
				Source:  "kubernetes",
				Subject: "payments-api/app",
				Signal:  "terminationReason",
				Value:   "OOMKilled",
			},
		},
		Findings: []Finding{
			{
				RuleID:      "DD001",
				Title:       "Memory exhaustion",
				Confidence:  ConfidenceHigh,
				EvidenceIDs: []string{"E001"},
			},
		},
	}
}

func TestRequestValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Request)
	}{
		{
			"invalid version",
			func(r *Request) {
				r.Version = "unknown"
			},
		},
		{
			"empty context",
			func(r *Request) {
				r.Target.Context = ""
			},
		},
		{
			"invalid namespace",
			func(r *Request) {
				r.Target.Namespace = "../secret"
			},
		},
		{
			"unsupported kind",
			func(r *Request) {
				r.Target.Kind = "secret"
			},
		},
	}

	if err := validRequest().Validate(); err != nil {
		t.Fatal(err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := validRequest()
			tt.mutate(&request)

			if request.Validate() == nil {
				t.Fatal("invalid request accepted")
			}
		})
	}
}

func TestResponseValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Response)
	}{
		{
			"target mismatch",
			func(r *Response) {
				r.Target.Namespace = "production"
			},
		},
		{
			"missing evidence",
			func(r *Response) {
				r.Evidence = nil
			},
		},
		{
			"duplicate evidence",
			func(r *Response) {
				r.Evidence = append(
					r.Evidence,
					r.Evidence[0],
				)
			},
		},
		{
			"invalid confidence",
			func(r *Response) {
				r.Findings[0].Confidence = "CERTAIN"
			},
		},
		{
			"diagnosis without findings",
			func(r *Response) {
				r.Findings = nil
			},
		},
		{
			"incomplete no findings",
			func(r *Response) {
				r.Status = StatusNoFindings
				r.Complete = false
				r.Findings = nil
			},
		},
	}

	if err := validResponse().Validate(
		validRequest(),
	); err != nil {
		t.Fatal(err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := validResponse()
			tt.mutate(&response)

			if response.Validate(
				validRequest(),
			) == nil {
				t.Fatal("invalid response accepted")
			}
		})
	}
}

func TestExitCodes(t *testing.T) {
	tests := []struct {
		status   Status
		complete bool
		expected int
	}{
		{StatusDiagnosed, true, 0},
		{StatusDiagnosed, false, 2},
		{StatusNoFindings, true, 0},
		{StatusNoFindings, false, 2},
		{StatusInconclusive, true, 2},
		{StatusInconclusive, false, 2},
		{"UNKNOWN", true, 2},
	}

	for _, tt := range tests {
		response := Response{
			Status:   tt.status,
			Complete: tt.complete,
		}

		if response.ExitCode() != tt.expected {
			t.Fatalf(
				"unexpected exit for %+v",
				tt,
			)
		}
	}
}
