package k8s

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
)

// LogCaptureState returns the log capture state of the NodeDiagnostic for the
// given node, or nil if Node Monitoring Agent has not reported one yet.
func (k *CustomizedClient) LogCaptureState(ctx context.Context, node string) (*CaptureState, error) {
	obj, err := k.client.Resource(nodeDiagnosticGVR).Get(ctx, node, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return logCaptureState(obj)
}

func logCaptureState(obj *unstructured.Unstructured) (*CaptureState, error) {
	var nd NodeDiagnostic
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(obj.Object, &nd); err != nil {
		return nil, err
	}
	if nd.Status == nil {
		return nil, nil
	}
	for _, s := range nd.Status.CaptureStatuses {
		if s.Type == "Log" {
			return &s.State, nil
		}
	}
	return nil, nil
}
