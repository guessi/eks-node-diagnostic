package k8s

import (
	"github.com/guessi/eks-node-diagnostic/internal/constants"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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

// NodeDiagnostic mirrors the fields of eks.amazonaws.com/v1alpha1 NodeDiagnostic used by this tool
// ref: https://github.com/aws/eks-node-monitoring-agent/blob/main/api/v1alpha1/nodediagnostic.go
type NodeDiagnostic struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              NodeDiagnosticSpec    `json:"spec,omitempty"`
	Status            *NodeDiagnosticStatus `json:"status,omitempty"`
}

type NodeDiagnosticSpec struct {
	LogCapture *LogCapture `json:"logCapture,omitempty"`
}

type LogCapture struct {
	Destination string   `json:"destination"`
	Categories  []string `json:"categories,omitempty"`
}

type NodeDiagnosticStatus struct {
	CaptureStatuses []CaptureStatus `json:"captureStatuses,omitempty"`
}

type CaptureStatus struct {
	Type  string       `json:"type"`
	State CaptureState `json:"state"`
}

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
