// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"errors"
	"fmt"
	"strings"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/codedeploy"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/aws/smithy-go"
)

// Per-service API subsets. *sts.Client etc. satisfy them; tests substitute fakes.
type (
	stsAPI interface {
		GetCallerIdentity(context.Context, *sts.GetCallerIdentityInput, ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error)
	}
	ec2API interface {
		DescribeInstances(context.Context, *ec2.DescribeInstancesInput, ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error)
	}
	ecsAPI interface {
		ListServices(context.Context, *ecs.ListServicesInput, ...func(*ecs.Options)) (*ecs.ListServicesOutput, error)
		DescribeServices(context.Context, *ecs.DescribeServicesInput, ...func(*ecs.Options)) (*ecs.DescribeServicesOutput, error)
		ListTasks(context.Context, *ecs.ListTasksInput, ...func(*ecs.Options)) (*ecs.ListTasksOutput, error)
		DescribeTasks(context.Context, *ecs.DescribeTasksInput, ...func(*ecs.Options)) (*ecs.DescribeTasksOutput, error)
	}
	codedeployAPI interface {
		ListDeployments(context.Context, *codedeploy.ListDeploymentsInput, ...func(*codedeploy.Options)) (*codedeploy.ListDeploymentsOutput, error)
		BatchGetDeployments(context.Context, *codedeploy.BatchGetDeploymentsInput, ...func(*codedeploy.Options)) (*codedeploy.BatchGetDeploymentsOutput, error)
	}
	logsAPI interface {
		FilterLogEvents(context.Context, *cloudwatchlogs.FilterLogEventsInput, ...func(*cloudwatchlogs.Options)) (*cloudwatchlogs.FilterLogEventsOutput, error)
	}
	s3API interface {
		ListObjectsV2(context.Context, *s3.ListObjectsV2Input, ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
	}
	rdsAPI interface {
		DescribeDBInstances(context.Context, *rds.DescribeDBInstancesInput, ...func(*rds.Options)) (*rds.DescribeDBInstancesOutput, error)
	}
	ssmAPI interface {
		DescribeParameters(context.Context, *ssm.DescribeParametersInput, ...func(*ssm.Options)) (*ssm.DescribeParametersOutput, error)
	}
)

// Options configures New.
type Options struct {
	// Profile is a shared-config profile (~/.aws/config, ~/.aws/credentials).
	// Empty uses the default credential chain (AWS_PROFILE, environment, role).
	Profile string
	// Region overrides the region. Empty uses AWS_REGION / the profile's region.
	Region string
}

// Client is a read-only AWS client over STS, EC2, ECS, CodeDeploy, CloudWatch
// Logs, S3, RDS and SSM. It never reads secret values (SSM parameter values, S3
// object bodies) and provides no write call. Credentials come from the
// standard chain and are never stored.
type Client struct {
	sts        stsAPI
	ec2        ec2API
	ecs        ecsAPI
	codedeploy codedeployAPI
	logs       logsAPI
	s3         s3API
	rds        rdsAPI
	ssm        ssmAPI
}

// New loads the AWS configuration and builds a Client. It makes no AWS call.
func New(ctx context.Context, opts Options) (*Client, error) {
	var lo []func(*config.LoadOptions) error
	if opts.Profile != "" {
		lo = append(lo, config.WithSharedConfigProfile(opts.Profile))
	}
	if opts.Region != "" {
		lo = append(lo, config.WithRegion(opts.Region))
	}
	cfg, err := config.LoadDefaultConfig(ctx, lo...)
	if err != nil {
		return nil, fmt.Errorf("aws: load config: %w", err)
	}
	return newFromConfig(cfg), nil
}

func newFromConfig(cfg awssdk.Config) *Client {
	return &Client{
		sts:        sts.NewFromConfig(cfg),
		ec2:        ec2.NewFromConfig(cfg),
		ecs:        ecs.NewFromConfig(cfg),
		codedeploy: codedeploy.NewFromConfig(cfg),
		logs:       cloudwatchlogs.NewFromConfig(cfg),
		s3:         s3.NewFromConfig(cfg),
		rds:        rds.NewFromConfig(cfg),
		ssm:        ssm.NewFromConfig(cfg),
	}
}

var authCodes = map[string]bool{
	"ExpiredToken": true, "ExpiredTokenException": true, "InvalidClientTokenId": true,
	"UnrecognizedClientException": true, "AccessDenied": true, "AccessDeniedException": true,
	"AuthFailure": true, "UnauthorizedOperation": true, "InvalidAccessKeyId": true,
	"SignatureDoesNotMatch": true, "InvalidToken": true,
}

// IsAuth reports whether err is a credential or permission failure: missing
// or expired credentials, or an access-denied response.
func IsAuth(err error) bool {
	if err == nil {
		return false
	}
	var ae smithy.APIError
	if errors.As(err, &ae) && authCodes[ae.ErrorCode()] {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "failed to retrieve credentials") ||
		strings.Contains(msg, "NoCredentialProviders") ||
		strings.Contains(msg, "no EC2 IMDS role found")
}

// clampLimit applies a default and maximum to a requested limit.
func clampLimit(limit, def, max int) int {
	if limit <= 0 {
		return def
	}
	if limit > max {
		return max
	}
	return limit
}

func str(p *string) string { return awssdk.ToString(p) }
