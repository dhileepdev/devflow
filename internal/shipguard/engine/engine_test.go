package engine

import "testing"

func ptr(n int64) *int64 { return &n }
func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input []Resource
		count int
		bad   bool
	}{
		{"pass", []Resource{{Name: "api", RequestMilliCPU: ptr(100), LimitMilliCPU: ptr(200)}}, 0, false},
		{"fail", []Resource{{Name: "api", RequestMilliCPU: ptr(300), LimitMilliCPU: ptr(200), RequestMiB: ptr(300), LimitMiB: ptr(200)}}, 2, false},
		{"negative", []Resource{{Name: "api", RequestMiB: ptr(-1)}}, 0, true},
		{"duplicate", []Resource{{Name: "api"}, {Name: "api"}}, 0, true},
		{"empty", nil, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, e := Check(tc.input)
			if (e != nil) != tc.bad || len(r.Findings) != tc.count {
				t.Fatalf("report=%+v err=%v", r, e)
			}
		})
	}
}
