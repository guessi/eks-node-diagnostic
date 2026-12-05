package validate

import (
	"testing"
)

func TestNodeName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		// instance ID: valid
		{"bare instance id", "i-0123456789abcdef0", false},

		// instance ID: invalid
		{"instance id too short", "i-0123456789abcdef", true},
		{"instance id too long", "i-0123456789abcdef01", true},
		{"instance id uppercase hex", "i-0123456789ABCDEF0", true},
		{"instance id wrong prefix", "x-0123456789abcdef0", true},

		// resource name: valid
		{"resource name with ec2.internal", "i-0123456789abcdef0.ec2.internal", false},
		{"resource name with us-west-2", "i-0123456789abcdef0.us-west-2.compute.internal", false},
		{"resource name with cn-northwest-1", "i-0123456789abcdef0.cn-northwest-1.compute.internal", false},
		{"resource name with us-gov-west-1", "i-0123456789abcdef0.us-gov-west-1.compute.internal", false},

		// resource name: invalid
		{"resource name with short instance id", "i-0123456789abcdef.us-west-2.compute.internal", true},
		{"resource name with us-east-1 compute suffix", "i-0123456789abcdef0.us-east-1.compute.internal", true},
		{"resource name with wrong suffix", "i-0123456789abcdef0.example.com", true},

		// ip-name: valid
		{"ip name with ec2.internal", "ip-10-0-0-1.ec2.internal", false},
		{"ip name with us-west-2", "ip-10-24-34-0.us-west-2.compute.internal", false},
		{"ip name with us-east-2", "ip-10-0-0-1.us-east-2.compute.internal", false},
		{"ip name with ap-southeast-1", "ip-172-31-0-5.ap-southeast-1.compute.internal", false},
		{"ip name with cn-north-1", "ip-10-0-0-1.cn-north-1.compute.internal", false},
		{"ip name with cn-northwest-1", "ip-10-0-0-1.cn-northwest-1.compute.internal", false},
		{"ip name with us-gov-west-1", "ip-10-0-0-1.us-gov-west-1.compute.internal", false},
		{"ip name with us-gov-east-1", "ip-10-0-0-1.us-gov-east-1.compute.internal", false},
		{"ip name with max octets", "ip-255-255-255-255.ec2.internal", false},
		{"ip name with min first octet", "ip-1-0-0-0.ec2.internal", false},

		// ip-name: invalid IPv4
		{"ip name with octet over 255", "ip-999-0-0-1.ec2.internal", true},
		{"ip name with leading zero", "ip-010-0-0-1.ec2.internal", true},
		{"ip name with first octet zero", "ip-0-0-0-1.ec2.internal", true},

		// ip-name: invalid suffix
		{"ip name with us-east-1 compute suffix", "ip-10-0-0-1.us-east-1.compute.internal", true},
		{"ip name with wrong suffix", "ip-10-0-0-1.example.com", true},
		{"ip name missing .internal", "ip-10-0-0-1.ec2", true},
		{"ip name with fake region", "ip-10-0-0-1.xx-east-1.compute.internal", true},
		{"ip name with region number zero", "ip-10-0-0-1.ap-east-0.compute.internal", true},
		{"ip name with fake us-gov region", "ip-10-0-0-1.us-gov-central-1.compute.internal", true},
		{"ip name with us-gov missing direction", "ip-10-0-0-1.us-gov-1.compute.internal", true},
		{"ip name with cn ec2.internal", "ip-10-0-0-1.cn-north-1.ec2.internal", true},

		// other
		{"empty input", "", true},
		{"invalid node name", "not-a-valid-node", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NodeName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("NodeName(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

// Every region of the aws, aws-cn and aws-us-gov partitions should be accepted
// in both IP name and resource name formats.
func TestNodeNameAllRegions(t *testing.T) {
	regions := []string{
		"af-south-1",
		"ap-east-1", "ap-east-2",
		"ap-northeast-1", "ap-northeast-2", "ap-northeast-3",
		"ap-south-1", "ap-south-2",
		"ap-southeast-1", "ap-southeast-2", "ap-southeast-3", "ap-southeast-4",
		"ap-southeast-5", "ap-southeast-6", "ap-southeast-7",
		"ca-central-1", "ca-west-1",
		"eu-central-1", "eu-central-2",
		"eu-north-1",
		"eu-south-1", "eu-south-2",
		"eu-west-1", "eu-west-2", "eu-west-3",
		"il-central-1",
		"me-central-1", "me-south-1",
		"mx-central-1",
		"sa-east-1",
		"us-east-2", "us-west-1", "us-west-2",
		"cn-north-1", "cn-northwest-1",
		"us-gov-east-1", "us-gov-west-1",
	}

	for _, region := range regions {
		for _, host := range []string{"ip-10-0-0-1", "i-0123456789abcdef0"} {
			name := host + "." + region + ".compute.internal"
			if err := NodeName(name); err != nil {
				t.Errorf("NodeName(%q) error = %v, want nil", name, err)
			}
		}
	}
}
