package kube

import (
	"testing"
	"time"
)

func TestOptionsValidate(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{
			name: "valid options",
			opts: Options{
				Context:   "staging-gke",
				Namespace: "payments",
				Timeout:   10 * time.Second,
			},
		},
		{
			name: "missing context",
			opts: Options{
				Namespace: "payments",
				Timeout:   time.Second,
			},
			wantErr: true,
		},
		{
			name: "invalid namespace",
			opts: Options{
				Context:   "staging",
				Namespace: "Invalid_Namespace",
				Timeout:   time.Second,
			},
			wantErr: true,
		},
		{
			name: "missing namespace",
			opts: Options{
				Context: "staging",
				Timeout: time.Second,
			},
			wantErr: true,
		},
		{
			name: "invalid timeout",
			opts: Options{
				Context:   "staging",
				Namespace: "payments",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"unexpected error: %v",
					err,
				)
			}
		})
	}
}
