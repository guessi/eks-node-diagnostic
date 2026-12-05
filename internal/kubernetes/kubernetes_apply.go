package k8s

import (
	"context"
	"fmt"

	"github.com/guessi/eks-node-diagnostic/internal/constants"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func (k *CustomizedClient) Apply(ctx context.Context, node, url string, categories []string) error {
	logCapture := map[string]interface{}{
		"destination": url,
	}
	if len(categories) > 0 {
		// unstructured objects only accept []interface{}, not []string
		cats := make([]interface{}, len(categories))
		for i, c := range categories {
			cats[i] = c
		}
		logCapture["categories"] = cats
	}

	// TODO: apply with structured object
	obj := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": fmt.Sprintf("%s/%s", constants.NodeDiagnosticResourceGroup, constants.NodeDiagnosticResourceVersion),
			"kind":       constants.NodeDiagnosticResourceKind,
			"metadata": map[string]interface{}{
				"name": node,
			},
			"spec": map[string]interface{}{
				"logCapture": logCapture,
			},
		},
	}
	gvr := schema.GroupVersionResource{
		Group:    constants.NodeDiagnosticResourceGroup,
		Version:  constants.NodeDiagnosticResourceVersion,
		Resource: constants.NodeDiagnosticResourceName,
	}
	_, err := k.client.Resource(gvr).Create(ctx, obj, metav1.CreateOptions{})
	if errors.IsAlreadyExists(err) {
		return fmt.Errorf("nodediagnostic %q already exists, please delete it before retrying", node)
	}
	return err
}
