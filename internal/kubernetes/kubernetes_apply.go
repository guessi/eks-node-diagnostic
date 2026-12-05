package k8s

import (
	"context"
	"fmt"

	"github.com/guessi/eks-node-diagnostic/internal/constants"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
)

func (k *CustomizedClient) Apply(ctx context.Context, node, url string, categories []string) error {
	obj, err := newNodeDiagnostic(node, url, categories)
	if err != nil {
		return err
	}
	_, err = k.client.Resource(nodeDiagnosticGVR).Create(ctx, obj, metav1.CreateOptions{})
	if errors.IsAlreadyExists(err) {
		return fmt.Errorf("nodediagnostic %q already exists, please delete it before retrying", node)
	}
	return err
}

func newNodeDiagnostic(node, url string, categories []string) (*unstructured.Unstructured, error) {
	nd := &NodeDiagnostic{
		TypeMeta: metav1.TypeMeta{
			APIVersion: fmt.Sprintf("%s/%s", constants.NodeDiagnosticResourceGroup, constants.NodeDiagnosticResourceVersion),
			Kind:       constants.NodeDiagnosticResourceKind,
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: node,
		},
		Spec: NodeDiagnosticSpec{
			LogCapture: &LogCapture{
				Destination: url,
				Categories:  categories,
			},
		},
	}
	content, err := runtime.DefaultUnstructuredConverter.ToUnstructured(nd)
	if err != nil {
		return nil, fmt.Errorf("failed to convert nodediagnostic %q: %w", node, err)
	}
	return &unstructured.Unstructured{Object: content}, nil
}
