package k8s

import (
	"reflect"
	"testing"
)

func TestNewNodeDiagnostic(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		categories     []string
		wantLogCapture map[string]interface{}
	}{
		{
			"without categories",
			"node",
			nil,
			map[string]interface{}{"destination": "node"},
		},
		{
			"empty categories",
			"node",
			[]string{},
			map[string]interface{}{"destination": "node"},
		},
		{
			"with categories",
			"node",
			[]string{"Base", "Networking"},
			map[string]interface{}{"destination": "node", "categories": []interface{}{"Base", "Networking"}},
		},
		{
			"presigned url kept as is",
			"https://b.s3.us-west-2.amazonaws.com/node-diagnostic/log.tar.gz?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Signature=a%2Bb",
			nil,
			map[string]interface{}{"destination": "https://b.s3.us-west-2.amazonaws.com/node-diagnostic/log.tar.gz?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Signature=a%2Bb"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj, err := newNodeDiagnostic("i-0123456789abcdef0", tt.url, tt.categories)
			if err != nil {
				t.Fatal(err)
			}
			// the dynamic client deep copies the object, which panics on non-JSON types
			obj = obj.DeepCopy()

			want := map[string]interface{}{
				"apiVersion": "eks.amazonaws.com/v1alpha1",
				"kind":       "NodeDiagnostic",
				"metadata": map[string]interface{}{
					"name": "i-0123456789abcdef0",
				},
				"spec": map[string]interface{}{
					"logCapture": tt.wantLogCapture,
				},
			}
			if !reflect.DeepEqual(obj.Object, want) {
				t.Errorf("got %#v, want %#v", obj.Object, want)
			}
		})
	}
}
