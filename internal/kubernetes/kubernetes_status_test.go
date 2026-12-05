package k8s

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

func TestLogCaptureState(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantNil    bool
		wantReason string
	}{
		{"no status", "spec: {}", true, ""},
		{"packet capture only", `
status:
  captureStatuses:
  - type: Packet
    state:
      running:
        startedAt: "2026-12-06T01:00:00Z"
`, true, ""},
		{"log capture running", `
status:
  captureStatuses:
  - type: Log
    state:
      running:
        startedAt: "2026-12-06T01:00:00Z"
`, false, ""},
		{"log capture completed", `
status:
  captureStatuses:
  - type: Packet
    state:
      running:
        startedAt: "2026-12-06T01:00:00Z"
  - type: Log
    state:
      completed:
        reason: Failure
        message: "fatal error during log upload process"
        startedAt: "2026-12-06T01:00:00Z"
        finishedAt: "2026-12-06T01:01:00Z"
`, false, "Failure"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := &unstructured.Unstructured{}
			if err := yaml.Unmarshal([]byte(tt.input), &obj.Object); err != nil {
				t.Fatal(err)
			}
			state, err := logCaptureState(obj)
			if err != nil {
				t.Fatal(err)
			}
			if (state == nil) != tt.wantNil {
				t.Fatalf("logCaptureState() = %+v, wantNil %v", state, tt.wantNil)
			}
			if state == nil {
				return
			}
			var reason string
			if state.Completed != nil {
				reason = state.Completed.Reason
			}
			if reason != tt.wantReason {
				t.Errorf("reason = %q, want %q", reason, tt.wantReason)
			}
		})
	}
}
