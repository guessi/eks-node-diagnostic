package k8s

import (
	"github.com/guessi/eks-node-diagnostic/internal/constants"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
)

type CustomizedClient struct {
	client          *dynamic.DynamicClient
	discoveryClient *discovery.DiscoveryClient
}

var nodeDiagnosticGVR = schema.GroupVersionResource{
	Group:    constants.NodeDiagnosticResourceGroup,
	Version:  constants.NodeDiagnosticResourceVersion,
	Resource: constants.NodeDiagnosticResourceName,
}

// CaptureState mirrors status.captureStatuses[].state of NodeDiagnostic
type CaptureState struct {
	Running   *CaptureStateRunning   `json:"running,omitempty"`
	Completed *CaptureStateCompleted `json:"completed,omitempty"`
}

type CaptureStateRunning struct {
	StartedAt string `json:"startedAt"`
}

type CaptureStateCompleted struct {
	Reason     string `json:"reason"`
	Message    string `json:"message"`
	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt"`
}

type captureStatus struct {
	Type  string       `json:"type"`
	State CaptureState `json:"state"`
}

type nodeDiagnosticStatus struct {
	Status struct {
		CaptureStatuses []captureStatus `json:"captureStatuses"`
	} `json:"status"`
}
