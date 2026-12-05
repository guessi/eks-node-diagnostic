package types

import (
	"reflect"
	"testing"

	"sigs.k8s.io/yaml"
)

func TestAppConfigsUnmarshal(t *testing.T) {
	in := `
region: us-east-1
destinationType: s3
bucketName: my-bucket
nodes:
- i-0123456789abcdef0
categories:
- Base
expiredSeconds: 600
timeout: 60
wait: true
waitTimeout: 900
`
	want := AppConfigs{
		BucketRegion:    "us-east-1",
		DestinationType: "s3",
		BucketName:      "my-bucket",
		Nodes:           []string{"i-0123456789abcdef0"},
		Categories:      []string{"Base"},
		ExpiredSeconds:  600,
		Timeout:         60,
		Wait:            true,
		WaitTimeout:     900,
	}

	var got AppConfigs
	if err := yaml.Unmarshal([]byte(in), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
