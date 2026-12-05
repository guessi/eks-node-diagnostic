package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/guessi/eks-node-diagnostic/internal/constants"
	k8s "github.com/guessi/eks-node-diagnostic/internal/kubernetes"
	"github.com/guessi/eks-node-diagnostic/internal/s3utils"
	"github.com/guessi/eks-node-diagnostic/internal/types"
	"github.com/guessi/eks-node-diagnostic/internal/validate"
	"github.com/guessi/eks-node-diagnostic/internal/variables"
	"github.com/guessi/eks-node-diagnostic/internal/version"

	"github.com/urfave/cli/v3"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/yaml"
)

func Entry() *cli.Command {
	return &cli.Command{
		Name:    constants.AppName,
		Usage:   constants.AppUsage,
		Version: variables.GitVersion,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config-file",
				Aliases: []string{"c"},
				Value:   "config.yaml",
			},
		},
		Commands: []*cli.Command{
			{
				Name:    "version",
				Aliases: []string{"v"},
				Usage:   "Print version number",
				Action:  version.Print(),
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			configFile := cmd.String("config-file")

			yamlCfg, err := os.ReadFile(configFile)
			if err != nil {
				return fmt.Errorf("failed to open %s: %w", configFile, err)
			}

			cfg := types.AppConfigs{}
			if err = yaml.Unmarshal(yamlCfg, &cfg); err != nil {
				return fmt.Errorf("failed to load %s: %w", configFile, err)
			}

			// Set destinationType with default if not specified
			if cfg.DestinationType == "" {
				cfg.DestinationType = constants.DestinationTypeS3
			}

			if err := validate.AppConfigs(cfg); err != nil {
				return err
			}

			// Keep the parent context for waiting, which has its own timeout
			parentCtx := ctx

			// Set timeout with default if not specified
			timeout := cfg.Timeout
			if timeout == 0 {
				timeout = constants.DefaultTimeout
			}
			ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
			defer cancel()

			// Set expiredSeconds with default if not specified
			expiredSeconds := cfg.ExpiredSeconds
			if expiredSeconds == 0 {
				expiredSeconds = constants.DefaultExpireSeconds
			}

			k8sclient, err := k8s.NewKubeClient()
			if err != nil {
				return fmt.Errorf("failed to create kubernetes client: %w", err)
			}

			if err := k8sclient.ValidateCRD(); err != nil {
				return err
			}

			var hasErrors bool
			var created []string

			if cfg.DestinationType == constants.DestinationTypeNode {
				for _, nodeName := range cfg.Nodes {
					err = k8sclient.Apply(ctx, nodeName, constants.DestinationTypeNode, cfg.Categories)
					if err != nil {
						fmt.Printf("failed to apply nodediagnostic for %s: %s\n", nodeName, err)
						hasErrors = true
					} else {
						fmt.Printf("nodediagnostic.eks.amazonaws.com/%s created\n", nodeName)
						created = append(created, nodeName)
					}
				}
			} else {
				s3client, err := s3utils.NewS3Client(ctx, cfg.BucketRegion)
				if err != nil {
					return fmt.Errorf("failed to create S3 client: %w", err)
				}

				// Validate bucket existence once before processing nodes
				if err := s3utils.ValidateBucket(ctx, s3client, cfg.BucketName); err != nil {
					return err
				}

				for _, nodeName := range cfg.Nodes {
					url, err := s3utils.PresignUrlPutObject(
						ctx,
						s3client,
						types.PresignUrlPutObjectInput{
							BucketRegion:   cfg.BucketRegion,
							BucketName:     cfg.BucketName,
							NodeName:       nodeName,
							ExpiredSeconds: expiredSeconds,
						},
					)
					if err != nil {
						fmt.Printf("failed to generate presigned URL for %s: %s\n", nodeName, err)
						hasErrors = true
						continue
					}

					err = k8sclient.Apply(ctx, nodeName, url, cfg.Categories)
					if err != nil {
						fmt.Printf("failed to apply nodediagnostic for %s: %s\n", nodeName, err)
						hasErrors = true
					} else {
						fmt.Printf("nodediagnostic.eks.amazonaws.com/%s created\n", nodeName)
						created = append(created, nodeName)
					}
				}
			}

			if cfg.Wait && len(created) > 0 {
				waitTimeout := cfg.WaitTimeout
				if waitTimeout == 0 {
					waitTimeout = constants.DefaultWaitTimeout
				}
				waitCtx, waitCancel := context.WithTimeout(parentCtx, time.Duration(waitTimeout)*time.Second)
				defer waitCancel()

				if err := waitForLogCapture(waitCtx, k8sclient, created); err != nil {
					fmt.Println(err)
					hasErrors = true
				}
			}

			if hasErrors {
				return fmt.Errorf("one or more nodes failed to process")
			}
			return nil
		},
	}
}

// waitForLogCapture polls the NodeDiagnostic of each node until its log capture
// completes, and returns an error if any of them failed or did not complete in time.
func waitForLogCapture(ctx context.Context, k8sclient *k8s.CustomizedClient, nodes []string) error {
	fmt.Printf("waiting for log capture on %d node(s)...\n", len(nodes))

	pending := nodes
	lastState := map[string]*k8s.CaptureState{}
	lastErr := map[string]error{}
	var failed int

	ticker := time.NewTicker(constants.WaitPollInterval * time.Second)
	defer ticker.Stop()

	for {
		var remaining []string
		for _, nodeName := range pending {
			state, err := k8sclient.LogCaptureState(ctx, nodeName)
			if err != nil {
				// NotFound and Forbidden will not recover by retrying
				if apierrors.IsNotFound(err) || apierrors.IsForbidden(err) {
					fmt.Printf("failed to get nodediagnostic status for %s: %s\n", nodeName, err)
					failed++
					continue
				}
				if ctx.Err() == nil {
					lastErr[nodeName] = err
				}
				remaining = append(remaining, nodeName)
				continue
			}
			delete(lastErr, nodeName)
			lastState[nodeName] = state

			if state == nil || state.Completed == nil {
				remaining = append(remaining, nodeName)
				continue
			}
			fmt.Printf("nodediagnostic.eks.amazonaws.com/%s %s: %s\n", nodeName, state.Completed.Reason, state.Completed.Message)
			if state.Completed.Reason == constants.CaptureReasonFailure {
				failed++
			}
		}
		pending = remaining

		if len(pending) == 0 {
			break
		}

		select {
		case <-ctx.Done():
			for _, nodeName := range pending {
				switch {
				case lastErr[nodeName] != nil:
					fmt.Printf("nodediagnostic.eks.amazonaws.com/%s timed out, last error: %s\n", nodeName, lastErr[nodeName])
				case lastState[nodeName] == nil:
					fmt.Printf("nodediagnostic.eks.amazonaws.com/%s timed out, no status reported, please ensure Node Monitoring Agent is running on the node\n", nodeName)
				default:
					fmt.Printf("nodediagnostic.eks.amazonaws.com/%s timed out, log capture is still running\n", nodeName)
				}
			}
			return fmt.Errorf("timed out waiting for log capture on %d node(s)", len(pending))
		case <-ticker.C:
		}
	}

	if failed > 0 {
		return fmt.Errorf("log capture failed on %d node(s)", failed)
	}
	return nil
}
