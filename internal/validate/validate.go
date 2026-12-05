package validate

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/guessi/eks-node-diagnostic/internal/constants"
	"github.com/guessi/eks-node-diagnostic/internal/types"
)

// Node name: bare instance ID (i-[a-f0-9]{17}), or private DNS name in either
// IP name (ip-{IPv4}.{suffix}) or resource name (i-[a-f0-9]{17}.{suffix}) format
// ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/hostname-types.html#ec2-instance-private-hostnames
// ref: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
var nodeNameRegexp = regexp.MustCompile(buildNodeNamePattern())

func buildNodeNamePattern() string {
	octet := `(25[0-5]|2[0-4]\d|1\d\d|[1-9]\d|\d)`
	firstOctet := `(25[0-5]|2[0-4]\d|1\d\d|[1-9]\d|[1-9])`
	ipv4 := firstOctet + `(-` + octet + `){3}`

	regionPrefix := `(af|ap|ca|cn|eu|il|mx|me|sa)`
	regionDirection := `(east|west|north|south|central|northeast|northwest|southeast)`
	usRegion := `us-(east-[2-9]|west-[1-9]|gov-(east|west)-[1-9])`
	region := `(` + usRegion + `|` + regionPrefix + `-` + regionDirection + `-[1-9])`
	dnsSuffix := `\.(ec2\.internal|` + region + `\.compute\.internal)`

	instanceID := `i-[a-f0-9]{17}`
	ipName := `ip-` + ipv4
	privateDNSName := `(` + ipName + `|` + instanceID + `)` + dnsSuffix

	return `^(` + instanceID + `|` + privateDNSName + `)$`
}

func empty(objectType, input string) error {
	if input == "" {
		return fmt.Errorf("%s must be set", objectType)
	}
	return nil
}

func NodeName(nodeName string) error {
	if err := empty("node-name", nodeName); err != nil {
		return err
	}

	if !nodeNameRegexp.MatchString(nodeName) {
		return fmt.Errorf("invalid node-name: %s", nodeName)
	}
	return nil
}

func inRange(fieldName string, input, start, end int) error {
	if input < start || input > end {
		return fmt.Errorf("%s must be between %d and %d", fieldName, start, end)
	}
	return nil
}

func destinationType(dt string) error {
	switch dt {
	case constants.DestinationTypeS3, constants.DestinationTypeNode:
		return nil
	default:
		return fmt.Errorf("destination-type must be %q or %q", constants.DestinationTypeS3, constants.DestinationTypeNode)
	}
}

func categories(input []string) error {
	for _, c := range input {
		if !slices.Contains(constants.LogCategories, c) {
			return fmt.Errorf("invalid category %q, must be one of %s", c, strings.Join(constants.LogCategories, ", "))
		}
	}
	return nil
}

func AppConfigs(config types.AppConfigs) error {
	if err := destinationType(config.DestinationType); err != nil {
		return err
	}

	if len(config.Nodes) == 0 {
		return fmt.Errorf("nodes must not be empty")
	}

	for _, nodeName := range config.Nodes {
		if err := NodeName(nodeName); err != nil {
			return err
		}
	}

	if err := categories(config.Categories); err != nil {
		return err
	}

	// S3-specific validations
	if config.DestinationType == constants.DestinationTypeS3 {
		if err := empty("region", config.BucketRegion); err != nil {
			return err
		}

		if err := empty("bucket-name", config.BucketName); err != nil {
			return err
		}

		// Allow 0 for expiredSeconds (will use default), otherwise validate range
		if config.ExpiredSeconds != 0 {
			if err := inRange("expire-seconds", config.ExpiredSeconds, constants.MinExpireSeconds, constants.MaxExpireSeconds); err != nil {
				return err
			}
		}
	}

	// Allow 0 for timeout (will use default), otherwise validate range
	if config.Timeout != 0 {
		if err := inRange("timeout", config.Timeout, constants.MinTimeout, constants.MaxTimeout); err != nil {
			return err
		}
	}

	// Allow 0 for waitTimeout (will use default), otherwise validate range
	if config.WaitTimeout != 0 {
		if err := inRange("waitTimeout", config.WaitTimeout, constants.MinWaitTimeout, constants.MaxWaitTimeout); err != nil {
			return err
		}
	}

	return nil
}
