package types

type AppConfigs struct {
	BucketRegion    string   `json:"region,omitempty"`
	DestinationType string   `json:"destinationType,omitempty"`
	BucketName      string   `json:"bucketName,omitempty"`
	Nodes           []string `json:"nodes,omitempty"`
	Categories      []string `json:"categories,omitempty"`
	ExpiredSeconds  int      `json:"expiredSeconds,omitempty"`
	Timeout         int      `json:"timeout,omitempty"` // in seconds
	Wait            bool     `json:"wait,omitempty"`
	WaitTimeout     int      `json:"waitTimeout,omitempty"` // in seconds
}

type PresignUrlPutObjectInput struct {
	BucketRegion   string
	BucketName     string
	NodeName       string
	ExpiredSeconds int
}
