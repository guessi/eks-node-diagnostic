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
		{"full object from API server", `
apiVersion: eks.amazonaws.com/v1alpha1
kind: NodeDiagnostic
metadata:
  name: i-0123456789abcdef0
  uid: 0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0
  resourceVersion: "123456"
  generation: 1
  creationTimestamp: "2026-12-06T01:00:00Z"
  managedFields:
  - apiVersion: eks.amazonaws.com/v1alpha1
    fieldsType: FieldsV1
    fieldsV1:
      f:spec:
        f:logCapture:
          .: {}
          f:destination: {}
    manager: eks-node-diagnostic
    operation: Update
    time: "2026-12-06T01:00:00Z"
spec:
  logCapture:
    categories:
    - All
    destination: "https://example-bucket.s3.us-west-2.amazonaws.com/node-diagnostic/log.tar.gz?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Signature=abc"
  packetCapture:
    mode: tcpdump
    duration: 30s
    chunkSizeMB: 10
    upload:
      url: https://example-bucket.s3.amazonaws.com/
      fields:
        key: captures/${filename}
status:
  conditions:
  - type: Ready
    status: "True"
    reason: Ready
    message: ""
    lastTransitionTime: "2026-12-06T01:01:00Z"
    observedGeneration: 1
  captureStatuses:
  - type: Packet
    state:
      completed:
        reason: Success
        message: ok
        captureID: abc
        observedGeneration: 1
        startedAt: "2026-12-06T01:00:00Z"
        finishedAt: "2026-12-06T01:00:30Z"
  - type: Log
    state:
      completed:
        reason: SuccessWithErrors
        message: "successfully uploaded logs with some errors"
        startedAt: "2026-12-06T01:00:00Z"
        finishedAt: "2026-12-06T01:01:00Z"
`, false, "SuccessWithErrors"},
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
