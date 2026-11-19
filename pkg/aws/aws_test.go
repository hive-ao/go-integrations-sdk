// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/acm"
	acmtypes "github.com/aws/aws-sdk-go-v2/service/acm/types"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	cwltypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
	"github.com/aws/aws-sdk-go-v2/service/codedeploy"
	cdtypes "github.com/aws/aws-sdk-go-v2/service/codedeploy/types"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	ecrtypes "github.com/aws/aws-sdk-go-v2/service/ecr/types"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecstypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	elbtypes "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	r53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	smtypes "github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/aws/smithy-go"
)

// fake implements every service subset; each test sets only the funcs it needs.
type fake struct {
	getCallerIdentity     func(*sts.GetCallerIdentityInput) (*sts.GetCallerIdentityOutput, error)
	describeInstances     func(*ec2.DescribeInstancesInput) (*ec2.DescribeInstancesOutput, error)
	listServices          func(*ecs.ListServicesInput) (*ecs.ListServicesOutput, error)
	describeServices      func(*ecs.DescribeServicesInput) (*ecs.DescribeServicesOutput, error)
	listTasks             func(*ecs.ListTasksInput) (*ecs.ListTasksOutput, error)
	describeTasks         func(*ecs.DescribeTasksInput) (*ecs.DescribeTasksOutput, error)
	listDeployments       func(*codedeploy.ListDeploymentsInput) (*codedeploy.ListDeploymentsOutput, error)
	batchGetDeployments   func(*codedeploy.BatchGetDeploymentsInput) (*codedeploy.BatchGetDeploymentsOutput, error)
	describeRepositories  func(*ecr.DescribeRepositoriesInput) (*ecr.DescribeRepositoriesOutput, error)
	describeImages        func(*ecr.DescribeImagesInput) (*ecr.DescribeImagesOutput, error)
	getRepositoryPolicy   func(*ecr.GetRepositoryPolicyInput) (*ecr.GetRepositoryPolicyOutput, error)
	filterLogEvents       func(*cloudwatchlogs.FilterLogEventsInput) (*cloudwatchlogs.FilterLogEventsOutput, error)
	listObjectsV2         func(*s3.ListObjectsV2Input) (*s3.ListObjectsV2Output, error)
	describeDBInstances   func(*rds.DescribeDBInstancesInput) (*rds.DescribeDBInstancesOutput, error)
	describeParameters    func(*ssm.DescribeParametersInput) (*ssm.DescribeParametersOutput, error)
	listSecrets           func(*secretsmanager.ListSecretsInput) (*secretsmanager.ListSecretsOutput, error)
	getSecretValue        func(*secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error)
	listHostedZones       func(*route53.ListHostedZonesInput) (*route53.ListHostedZonesOutput, error)
	getHostedZone         func(*route53.GetHostedZoneInput) (*route53.GetHostedZoneOutput, error)
	listRecordSets        func(*route53.ListResourceRecordSetsInput) (*route53.ListResourceRecordSetsOutput, error)
	listCertificates      func(*acm.ListCertificatesInput) (*acm.ListCertificatesOutput, error)
	describeCertificate   func(*acm.DescribeCertificateInput) (*acm.DescribeCertificateOutput, error)
	describeLBs           func(*elasticloadbalancingv2.DescribeLoadBalancersInput) (*elasticloadbalancingv2.DescribeLoadBalancersOutput, error)
	describeListeners     func(*elasticloadbalancingv2.DescribeListenersInput) (*elasticloadbalancingv2.DescribeListenersOutput, error)
	describeListenerCerts func(*elasticloadbalancingv2.DescribeListenerCertificatesInput) (*elasticloadbalancingv2.DescribeListenerCertificatesOutput, error)
	describeRules         func(*elasticloadbalancingv2.DescribeRulesInput) (*elasticloadbalancingv2.DescribeRulesOutput, error)
	describeLimits        func(*elasticloadbalancingv2.DescribeAccountLimitsInput) (*elasticloadbalancingv2.DescribeAccountLimitsOutput, error)
}

func (f *fake) GetCallerIdentity(_ context.Context, in *sts.GetCallerIdentityInput, _ ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error) {
	return f.getCallerIdentity(in)
}
func (f *fake) DescribeInstances(_ context.Context, in *ec2.DescribeInstancesInput, _ ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error) {
	return f.describeInstances(in)
}
func (f *fake) ListServices(_ context.Context, in *ecs.ListServicesInput, _ ...func(*ecs.Options)) (*ecs.ListServicesOutput, error) {
	return f.listServices(in)
}
func (f *fake) DescribeServices(_ context.Context, in *ecs.DescribeServicesInput, _ ...func(*ecs.Options)) (*ecs.DescribeServicesOutput, error) {
	return f.describeServices(in)
}
func (f *fake) ListTasks(_ context.Context, in *ecs.ListTasksInput, _ ...func(*ecs.Options)) (*ecs.ListTasksOutput, error) {
	return f.listTasks(in)
}
func (f *fake) DescribeTasks(_ context.Context, in *ecs.DescribeTasksInput, _ ...func(*ecs.Options)) (*ecs.DescribeTasksOutput, error) {
	return f.describeTasks(in)
}
func (f *fake) ListDeployments(_ context.Context, in *codedeploy.ListDeploymentsInput, _ ...func(*codedeploy.Options)) (*codedeploy.ListDeploymentsOutput, error) {
	return f.listDeployments(in)
}
func (f *fake) BatchGetDeployments(_ context.Context, in *codedeploy.BatchGetDeploymentsInput, _ ...func(*codedeploy.Options)) (*codedeploy.BatchGetDeploymentsOutput, error) {
	return f.batchGetDeployments(in)
}
func (f *fake) DescribeRepositories(_ context.Context, in *ecr.DescribeRepositoriesInput, _ ...func(*ecr.Options)) (*ecr.DescribeRepositoriesOutput, error) {
	return f.describeRepositories(in)
}
func (f *fake) DescribeImages(_ context.Context, in *ecr.DescribeImagesInput, _ ...func(*ecr.Options)) (*ecr.DescribeImagesOutput, error) {
	return f.describeImages(in)
}
func (f *fake) GetRepositoryPolicy(_ context.Context, in *ecr.GetRepositoryPolicyInput, _ ...func(*ecr.Options)) (*ecr.GetRepositoryPolicyOutput, error) {
	return f.getRepositoryPolicy(in)
}
func (f *fake) FilterLogEvents(_ context.Context, in *cloudwatchlogs.FilterLogEventsInput, _ ...func(*cloudwatchlogs.Options)) (*cloudwatchlogs.FilterLogEventsOutput, error) {
	return f.filterLogEvents(in)
}
func (f *fake) ListObjectsV2(_ context.Context, in *s3.ListObjectsV2Input, _ ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
	return f.listObjectsV2(in)
}
func (f *fake) DescribeDBInstances(_ context.Context, in *rds.DescribeDBInstancesInput, _ ...func(*rds.Options)) (*rds.DescribeDBInstancesOutput, error) {
	return f.describeDBInstances(in)
}
func (f *fake) DescribeParameters(_ context.Context, in *ssm.DescribeParametersInput, _ ...func(*ssm.Options)) (*ssm.DescribeParametersOutput, error) {
	return f.describeParameters(in)
}

func (f *fake) ListSecrets(_ context.Context, in *secretsmanager.ListSecretsInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.ListSecretsOutput, error) {
	return f.listSecrets(in)
}
func (f *fake) GetSecretValue(_ context.Context, in *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	return f.getSecretValue(in)
}

func newFake(f *fake) *Client {
	return &Client{sts: f, ec2: f, ecs: f, ecr: f, codedeploy: f, logs: f, s3: f, rds: f, ssm: f, secretsmanager: f, route53: f, acm: f, elb: f}
}

var ctx = context.Background()

func TestCallerIdentity(t *testing.T) {
	c := newFake(&fake{getCallerIdentity: func(*sts.GetCallerIdentityInput) (*sts.GetCallerIdentityOutput, error) {
		return &sts.GetCallerIdentityOutput{Account: ptr("123"), Arn: ptr("arn:aws:iam::123:role/x"), UserId: ptr("U")}, nil
	}})
	got, err := c.CallerIdentity(ctx)
	if err != nil || got.Account != "123" || got.ARN != "arn:aws:iam::123:role/x" {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestListEC2Instances(t *testing.T) {
	t1, t2 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	calls := 0
	c := newFake(&fake{describeInstances: func(in *ec2.DescribeInstancesInput) (*ec2.DescribeInstancesOutput, error) {
		calls++
		if calls == 1 {
			names := map[string][]string{}
			for _, f := range in.Filters {
				names[*f.Name] = f.Values
			}
			if names["instance-state-name"][0] != "running" || names["tag:Env"][0] != "prod" || len(in.Filters) != 2 {
				t.Errorf("filters %+v", in.Filters)
			}
			return &ec2.DescribeInstancesOutput{
				NextToken: ptr("n"),
				Reservations: []ec2types.Reservation{{Instances: []ec2types.Instance{{
					InstanceId: ptr("i-old"), InstanceType: ec2types.InstanceTypeT3Micro, LaunchTime: &t1,
					State: &ec2types.InstanceState{Name: ec2types.InstanceStateNameRunning},
				}}}},
			}, nil
		}
		if in.NextToken == nil || *in.NextToken != "n" {
			t.Errorf("next token not passed")
		}
		return &ec2.DescribeInstancesOutput{Reservations: []ec2types.Reservation{{Instances: []ec2types.Instance{{
			InstanceId: ptr("i-new"), LaunchTime: &t2, PrivateIpAddress: ptr("10.0.0.1"),
			Placement: &ec2types.Placement{AvailabilityZone: ptr("ap-northeast-2a")},
			Tags:      []ec2types.Tag{{Key: ptr("Name"), Value: ptr("web")}},
			State:     &ec2types.InstanceState{Name: ec2types.InstanceStateNameRunning},
		}}}}}, nil
	}})
	got, err := c.ListEC2Instances(ctx, EC2Options{States: []string{"running"}, Tags: map[string]string{"Env": "prod"}})
	if err != nil || len(got) != 2 || got[0].ID != "i-new" || got[0].Name != "web" || got[0].Zone != "ap-northeast-2a" || got[1].State != "running" {
		t.Errorf("got %+v %v", got, err)
	}
	calls = 0
	limited, _ := c.ListEC2Instances(ctx, EC2Options{States: []string{"running"}, Tags: map[string]string{"Env": "prod"}, Limit: 1})
	if len(limited) != 1 || limited[0].ID != "i-new" {
		t.Errorf("limit: %d", len(limited))
	}
}

func TestListECSServices(t *testing.T) {
	var arns []string
	for i := 0; i < 12; i++ {
		arns = append(arns, "arn:aws:ecs:r:1:service/c/s"+string(rune('a'+i)))
	}
	var batches []int
	c := newFake(&fake{
		listServices: func(in *ecs.ListServicesInput) (*ecs.ListServicesOutput, error) {
			if *in.Cluster != "c" {
				t.Errorf("cluster %q", *in.Cluster)
			}
			return &ecs.ListServicesOutput{ServiceArns: arns}, nil
		},
		describeServices: func(in *ecs.DescribeServicesInput) (*ecs.DescribeServicesOutput, error) {
			batches = append(batches, len(in.Services))
			var svcs []ecstypes.Service
			for _, a := range in.Services {
				svcs = append(svcs, ecstypes.Service{
					ServiceName: ptr(shortName(a)), Status: ptr("ACTIVE"), DesiredCount: 2, RunningCount: 1, PendingCount: 1,
					TaskDefinition: ptr("arn:aws:ecs:r:1:task-definition/app:7"),
					Deployments:    []ecstypes.Deployment{{Status: ptr("PRIMARY"), RolloutState: ecstypes.DeploymentRolloutStateInProgress, DesiredCount: 2, RunningCount: 1, FailedTasks: 3}},
				})
			}
			return &ecs.DescribeServicesOutput{Services: svcs}, nil
		},
	})
	got, err := c.ListECSServices(ctx, "c", 0)
	if err != nil || len(got) != 12 || len(batches) != 2 || batches[0] != 10 || batches[1] != 2 {
		t.Fatalf("got %d batches %v err %v", len(got), batches, err)
	}
	if got[0].TaskDefinition != "app:7" || got[0].Deployments[0].RolloutState != "IN_PROGRESS" || got[0].Deployments[0].Failed != 3 {
		t.Errorf("service %+v", got[0])
	}
}

func TestListECSTasks(t *testing.T) {
	started := time.Now()
	c := newFake(&fake{
		listTasks: func(in *ecs.ListTasksInput) (*ecs.ListTasksOutput, error) {
			if in.ServiceName == nil || *in.ServiceName != "svc" {
				t.Errorf("service %v", in.ServiceName)
			}
			return &ecs.ListTasksOutput{TaskArns: []string{"arn:aws:ecs:r:1:task/c/abc"}}, nil
		},
		describeTasks: func(in *ecs.DescribeTasksInput) (*ecs.DescribeTasksOutput, error) {
			return &ecs.DescribeTasksOutput{Tasks: []ecstypes.Task{{
				TaskArn: ptr("arn:aws:ecs:r:1:task/c/abc"), TaskDefinitionArn: ptr("arn:aws:ecs:r:1:task-definition/app:7"),
				LastStatus: ptr("RUNNING"), DesiredStatus: ptr("RUNNING"), HealthStatus: ecstypes.HealthStatusHealthy, StartedAt: &started,
			}}}, nil
		},
	})
	got, err := c.ListECSTasks(ctx, "c", "svc", 0)
	if err != nil || len(got) != 1 || got[0].ID != "abc" || got[0].TaskDefinition != "app:7" || got[0].Health != "HEALTHY" {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestTailLogs(t *testing.T) {
	calls := 0
	before := time.Now()
	c := newFake(&fake{filterLogEvents: func(in *cloudwatchlogs.FilterLogEventsInput) (*cloudwatchlogs.FilterLogEventsOutput, error) {
		calls++
		if *in.LogGroupName != "/g" || *in.FilterPattern != "ERROR" {
			t.Errorf("input %+v", in)
		}
		if start := time.UnixMilli(*in.StartTime); before.Sub(start) < 59*time.Minute || before.Sub(start) > 61*time.Minute {
			t.Errorf("start %v", start)
		}
		mk := func(ms int64, m string) cwltypes.FilteredLogEvent {
			return cwltypes.FilteredLogEvent{Timestamp: ptr(ms), Message: ptr(m), LogStreamName: ptr("s")}
		}
		if calls == 1 {
			return &cloudwatchlogs.FilterLogEventsOutput{NextToken: ptr("n"), Events: []cwltypes.FilteredLogEvent{mk(1000, "a"), mk(2000, "b")}}, nil
		}
		return &cloudwatchlogs.FilterLogEventsOutput{Events: []cwltypes.FilteredLogEvent{mk(3000, "c")}}, nil
	}})
	got, err := c.TailLogs(ctx, "/g", LogsOptions{Since: time.Hour, Filter: "ERROR", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 2 || got.Events[0].Message != "b" || got.Events[1].Message != "c" || got.Scanned != 3 || !got.Truncated {
		t.Errorf("got %+v", got)
	}
	if !got.Events[1].Time.Equal(time.UnixMilli(3000)) {
		t.Errorf("time %v", got.Events[1].Time)
	}
}

func TestListS3Objects(t *testing.T) {
	calls := 0
	c := newFake(&fake{listObjectsV2: func(in *s3.ListObjectsV2Input) (*s3.ListObjectsV2Output, error) {
		calls++
		if *in.Bucket != "b" || *in.Prefix != "logs/" {
			t.Errorf("input %+v", in)
		}
		if calls == 1 {
			if *in.MaxKeys != 3 {
				t.Errorf("MaxKeys %d", *in.MaxKeys)
			}
			return &s3.ListObjectsV2Output{IsTruncated: ptr(true), NextContinuationToken: ptr("t"), Contents: []s3types.Object{
				{Key: ptr("logs/a"), Size: ptr(int64(10))}, {Key: ptr("logs/b"), Size: ptr(int64(20))}}}, nil
		}
		if *in.ContinuationToken != "t" || *in.MaxKeys != 1 {
			t.Errorf("page 2 input %+v", in)
		}
		return &s3.ListObjectsV2Output{IsTruncated: ptr(true), NextContinuationToken: ptr("u"), Contents: []s3types.Object{{Key: ptr("logs/c")}}}, nil
	}})
	got, err := c.ListS3Objects(ctx, "b", S3Options{Prefix: "logs/", Limit: 3})
	if err != nil || len(got.Objects) != 3 || !got.Truncated || got.Objects[1].Size != 20 {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestListRDSInstances(t *testing.T) {
	calls := 0
	c := newFake(&fake{describeDBInstances: func(in *rds.DescribeDBInstancesInput) (*rds.DescribeDBInstancesOutput, error) {
		calls++
		if calls == 1 {
			return &rds.DescribeDBInstancesOutput{Marker: ptr("m"), DBInstances: []rdstypes.DBInstance{{
				DBInstanceIdentifier: ptr("db1"), Engine: ptr("postgres"), EngineVersion: ptr("16.3"), DBInstanceClass: ptr("db.t3.micro"),
				DBInstanceStatus: ptr("available"), MultiAZ: ptr(true), AllocatedStorage: ptr(int32(20)),
				Endpoint: &rdstypes.Endpoint{Address: ptr("db1.x.rds.amazonaws.com"), Port: ptr(int32(5432))},
			}}}, nil
		}
		if *in.Marker != "m" {
			t.Errorf("marker %v", in.Marker)
		}
		return &rds.DescribeDBInstancesOutput{DBInstances: []rdstypes.DBInstance{{DBInstanceIdentifier: ptr("db2")}}}, nil
	}})
	got, err := c.ListRDSInstances(ctx, 0)
	if err != nil || len(got) != 2 || got[0].Port != 5432 || !got[0].MultiAZ || got[0].StorageGB != 20 || got[1].ID != "db2" {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestListSSMParametersNeverReturnsValues(t *testing.T) {
	when := time.Now()
	c := newFake(&fake{describeParameters: func(in *ssm.DescribeParametersInput) (*ssm.DescribeParametersOutput, error) {
		f := in.ParameterFilters
		if len(f) != 1 || *f[0].Key != "Path" || *f[0].Option != "Recursive" || f[0].Values[0] != "/app" {
			t.Errorf("filters %+v", f)
		}
		if *in.MaxResults != 50 {
			t.Errorf("MaxResults %d", *in.MaxResults)
		}
		return &ssm.DescribeParametersOutput{Parameters: []ssmtypes.ParameterMetadata{{
			Name: ptr("/app/db"), Type: ssmtypes.ParameterTypeSecureString, Version: 3, Tier: ssmtypes.ParameterTierStandard, LastModifiedDate: &when,
		}}}, nil
	}})
	got, err := c.ListSSMParameters(ctx, "/app", 0)
	if err != nil || len(got) != 1 || got[0].Type != "SecureString" || got[0].Version != 3 {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestIsAuth(t *testing.T) {
	denied := &smithy.GenericAPIError{Code: "AccessDenied", Message: "no"}
	if !IsAuth(denied) || !IsAuth(errors.New("failed to retrieve credentials: x")) {
		t.Error("auth errors not detected")
	}
	if IsAuth(nil) || IsAuth(&smithy.GenericAPIError{Code: "Throttling"}) || IsAuth(errors.New("boom")) {
		t.Error("false positive")
	}
	c := newFake(&fake{getCallerIdentity: func(*sts.GetCallerIdentityInput) (*sts.GetCallerIdentityOutput, error) { return nil, denied }})
	if _, err := c.CallerIdentity(ctx); !IsAuth(err) {
		t.Errorf("wrapped err not detected: %v", err)
	}
}

func TestNewIgnoresAmbientCredentials(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "ENVKEY")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "ENVSECRET")
	t.Setenv("AWS_PROFILE", "other")
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("HOME", t.TempDir())

	if _, err := New(context.Background(), Options{}); !errors.Is(err, ErrNoCredentials) || !IsAuth(err) {
		t.Fatalf("empty options: err=%v", err)
	}
	for _, o := range []Options{
		{SecretAccessKey: "s", Region: "r"},
		{AccessKeyID: "k", Region: "r"},
		{AccessKeyID: "k", SecretAccessKey: "s"},
	} {
		if _, err := New(context.Background(), o); !errors.Is(err, ErrNoCredentials) {
			t.Fatalf("%+v: err=%v", o, err)
		}
	}

	c, err := New(context.Background(), Options{AccessKeyID: "K", SecretAccessKey: "S", Region: "ap-northeast-2"})
	if err != nil {
		t.Fatal(err)
	}
	if c.sts == nil {
		t.Fatal("client not built")
	}
}

func TestListCodeDeployDeployments(t *testing.T) {
	t1, t2, t3 := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 3, 0, 0, 0, 0, time.UTC)
	calls := 0
	c := newFake(&fake{
		listDeployments: func(in *codedeploy.ListDeploymentsInput) (*codedeploy.ListDeploymentsOutput, error) {
			if *in.ApplicationName != "app" || *in.DeploymentGroupName != "grp" {
				t.Errorf("input %+v", in)
			}
			calls++
			if calls == 1 {
				return &codedeploy.ListDeploymentsOutput{Deployments: []string{"d-1", "d-2"}, NextToken: ptr("n")}, nil
			}
			if in.NextToken == nil || *in.NextToken != "n" {
				t.Errorf("next token not passed")
			}
			return &codedeploy.ListDeploymentsOutput{Deployments: []string{"d-3"}}, nil
		},
		batchGetDeployments: func(in *codedeploy.BatchGetDeploymentsInput) (*codedeploy.BatchGetDeploymentsOutput, error) {
			if len(in.DeploymentIds) != 3 {
				t.Errorf("ids %v", in.DeploymentIds)
			}
			return &codedeploy.BatchGetDeploymentsOutput{DeploymentsInfo: []cdtypes.DeploymentInfo{
				{DeploymentId: ptr("d-1"), Status: cdtypes.DeploymentStatusSucceeded, CreateTime: &t1, CompleteTime: &t1, Creator: cdtypes.DeploymentCreatorUser,
					Revision: &cdtypes.RevisionLocation{RevisionType: cdtypes.RevisionLocationTypeS3, S3Location: &cdtypes.S3Location{Bucket: ptr("b"), Key: ptr("k.zip")}}},
				{DeploymentId: ptr("d-3"), Status: cdtypes.DeploymentStatusFailed, CreateTime: &t3,
					ErrorInformation: &cdtypes.ErrorInformation{Code: cdtypes.ErrorCodeHealthConstraints, Message: ptr("bad")}},
				{DeploymentId: ptr("d-2"), Status: cdtypes.DeploymentStatusInProgress, CreateTime: &t2,
					Revision: &cdtypes.RevisionLocation{RevisionType: cdtypes.RevisionLocationTypeGitHub, GitHubLocation: &cdtypes.GitHubLocation{Repository: ptr("o/r"), CommitId: ptr("abc")}}},
			}}, nil
		},
	})
	got, err := c.ListCodeDeployDeployments(ctx, "app", "grp", 0)
	if err != nil || len(got) != 3 || got[0].ID != "d-3" || got[1].ID != "d-2" || got[2].ID != "d-1" {
		t.Fatalf("got %+v %v", got, err)
	}
	if got[0].ErrorCode != "HEALTH_CONSTRAINTS" || got[0].ErrorMessage != "bad" || got[0].Status != "Failed" {
		t.Errorf("error info %+v", got[0])
	}
	if got[1].Revision != "GitHub o/r@abc" || got[2].Revision != "S3 b/k.zip" || got[2].Creator != "user" {
		t.Errorf("detail %+v %+v", got[1], got[2])
	}
}

func TestListCodeDeployDeploymentsLimitAndError(t *testing.T) {
	c := newFake(&fake{
		listDeployments: func(*codedeploy.ListDeploymentsInput) (*codedeploy.ListDeploymentsOutput, error) {
			return &codedeploy.ListDeploymentsOutput{Deployments: []string{"d-1", "d-2", "d-3"}, NextToken: ptr("n")}, nil
		},
		batchGetDeployments: func(in *codedeploy.BatchGetDeploymentsInput) (*codedeploy.BatchGetDeploymentsOutput, error) {
			if len(in.DeploymentIds) != 2 {
				t.Errorf("limit not applied: %v", in.DeploymentIds)
			}
			return nil, errors.New("boom")
		},
	})
	if _, err := c.ListCodeDeployDeployments(ctx, "a", "g", 2); err == nil {
		t.Error("expected error")
	}
}

func ecrRepo(name string) ecrtypes.Repository {
	return ecrtypes.Repository{
		RepositoryName: ptr(name), RepositoryUri: ptr("058264221858.dkr.ecr.ap-northeast-2.amazonaws.com/" + name),
		RepositoryArn: ptr("arn:aws:ecr:ap-northeast-2:058264221858:repository/" + name), ImageTagMutability: ecrtypes.ImageTagMutabilityMutable,
		ImageScanningConfiguration: &ecrtypes.ImageScanningConfiguration{ScanOnPush: true},
	}
}

func TestGetECRRepositoriesMixesMissing(t *testing.T) {
	c := newFake(&fake{describeRepositories: func(in *ecr.DescribeRepositoriesInput) (*ecr.DescribeRepositoriesOutput, error) {
		if len(in.RepositoryNames) != 1 {
			t.Errorf("names must be asked one at a time: %v", in.RepositoryNames)
		}
		if in.RepositoryNames[0] == "gone" {
			return nil, &smithy.GenericAPIError{Code: "RepositoryNotFoundException", Message: "no"}
		}
		return &ecr.DescribeRepositoriesOutput{Repositories: []ecrtypes.Repository{ecrRepo(in.RepositoryNames[0])}}, nil
	}})
	got, err := c.GetECRRepositories(ctx, []string{"b", "gone", "a"})
	if err != nil || len(got) != 3 {
		t.Fatalf("got %+v %v", got, err)
	}
	if got[0].Name != "b" || !got[0].Found || !got[0].ScanOnPush || got[0].TagMutability != "MUTABLE" || got[0].URI == "" {
		t.Errorf("found entry %+v", got[0])
	}
	if got[1].Name != "gone" || got[1].Found || got[1].URI != "" {
		t.Errorf("missing entry %+v", got[1])
	}
	if got[2].Name != "a" || !got[2].Found {
		t.Errorf("order %+v", got[2])
	}
}

func TestGetECRRepositoriesAuthIsError(t *testing.T) {
	c := newFake(&fake{describeRepositories: func(*ecr.DescribeRepositoriesInput) (*ecr.DescribeRepositoriesOutput, error) {
		return nil, &smithy.GenericAPIError{Code: "AccessDeniedException", Message: "denied"}
	}})
	if _, err := c.GetECRRepositories(ctx, []string{"x"}); err == nil || !IsAuth(err) {
		t.Errorf("want auth error, got %v", err)
	}
}

func TestListECRRepositoriesPagesSortsAndLimits(t *testing.T) {
	calls := 0
	c := newFake(&fake{describeRepositories: func(in *ecr.DescribeRepositoriesInput) (*ecr.DescribeRepositoriesOutput, error) {
		if len(in.RepositoryNames) != 0 {
			t.Errorf("names must be empty: %v", in.RepositoryNames)
		}
		calls++
		if calls == 1 {
			return &ecr.DescribeRepositoriesOutput{Repositories: []ecrtypes.Repository{ecrRepo("c"), ecrRepo("a")}, NextToken: ptr("n")}, nil
		}
		if in.NextToken == nil || *in.NextToken != "n" {
			t.Errorf("next token not passed")
		}
		return &ecr.DescribeRepositoriesOutput{Repositories: []ecrtypes.Repository{ecrRepo("b")}}, nil
	}})
	got, err := c.ListECRRepositories(ctx, 2)
	if err != nil || calls != 2 || len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" || !got[0].Found {
		t.Fatalf("got %+v calls=%d %v", got, calls, err)
	}
}

func TestListECRRepositoriesDenied(t *testing.T) {
	c := newFake(&fake{describeRepositories: func(*ecr.DescribeRepositoriesInput) (*ecr.DescribeRepositoriesOutput, error) {
		return nil, &smithy.GenericAPIError{Code: "AccessDeniedException"}
	}})
	if _, err := c.ListECRRepositories(ctx, 0); !IsAuth(err) {
		t.Errorf("want auth error, got %v", err)
	}
}

func TestListECRImagesNewestFirstPagesAndLimit(t *testing.T) {
	t1, t2, t3 := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 3, 0, 0, 0, 0, time.UTC)
	size := int64(42)
	calls := 0
	c := newFake(&fake{describeImages: func(in *ecr.DescribeImagesInput) (*ecr.DescribeImagesOutput, error) {
		if *in.RepositoryName != "r" || len(in.ImageIds) != 0 {
			t.Errorf("input %+v", in)
		}
		calls++
		if calls == 1 {
			return &ecr.DescribeImagesOutput{ImageDetails: []ecrtypes.ImageDetail{
				{ImageDigest: ptr("sha-1"), ImageTags: []string{"v1"}, ImagePushedAt: &t1, ImageSizeInBytes: &size},
				{ImageDigest: ptr("sha-3"), ImagePushedAt: &t3},
			}, NextToken: ptr("n")}, nil
		}
		return &ecr.DescribeImagesOutput{ImageDetails: []ecrtypes.ImageDetail{
			{ImageDigest: ptr("sha-2"), ImageTags: []string{"v2", "latest"}, ImagePushedAt: &t2, ArtifactMediaType: ptr("application/x")},
		}}, nil
	}})
	got, err := c.ListECRImages(ctx, "r", "", 0)
	if err != nil || calls != 2 || len(got) != 3 || got[0].Digest != "sha-3" || got[1].Digest != "sha-2" || got[2].Digest != "sha-1" {
		t.Fatalf("got %+v %v", got, err)
	}
	if got[0].Tags == nil || len(got[0].Tags) != 0 || got[2].SizeBytes != 42 || len(got[1].Tags) != 2 {
		t.Errorf("detail %+v", got)
	}
	calls = 0
	got, err = c.ListECRImages(ctx, "r", "", 2)
	if err != nil || len(got) != 2 || got[1].Digest != "sha-2" {
		t.Errorf("limit not applied after sort: %+v %v", got, err)
	}
}

func TestListECRImagesTag(t *testing.T) {
	c := newFake(&fake{describeImages: func(in *ecr.DescribeImagesInput) (*ecr.DescribeImagesOutput, error) {
		if len(in.ImageIds) != 1 || *in.ImageIds[0].ImageTag != "nope" {
			t.Errorf("image ids %+v", in.ImageIds)
		}
		return nil, &smithy.GenericAPIError{Code: "ImageNotFoundException"}
	}})
	got, err := c.ListECRImages(ctx, "r", "nope", 0)
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("missing tag must be an empty result: %+v %v", got, err)
	}
}

func TestListECRImagesMissingRepo(t *testing.T) {
	c := newFake(&fake{describeImages: func(*ecr.DescribeImagesInput) (*ecr.DescribeImagesOutput, error) {
		return nil, &smithy.GenericAPIError{Code: "RepositoryNotFoundException"}
	}})
	for _, tag := range []string{"", "v1"} {
		if _, err := c.ListECRImages(ctx, "gone", tag, 0); !IsNotFound(err) {
			t.Errorf("tag %q: want IsNotFound, got %v", tag, err)
		}
	}
}

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(&smithy.GenericAPIError{Code: "RepositoryNotFoundException"}) || !IsNotFound(&smithy.GenericAPIError{Code: "ImageNotFoundException"}) {
		t.Error("not-found codes missed")
	}
	if IsNotFound(nil) || IsNotFound(errors.New("boom")) || IsNotFound(&smithy.GenericAPIError{Code: "AccessDenied"}) {
		t.Error("false positive")
	}
}

func TestGetECRRepositoryPolicy(t *testing.T) {
	const text = `{"Version":"2012-10-17",  "Statement":[]}`
	var gotIn *ecr.GetRepositoryPolicyInput
	c := newFake(&fake{getRepositoryPolicy: func(in *ecr.GetRepositoryPolicyInput) (*ecr.GetRepositoryPolicyOutput, error) {
		gotIn = in
		return &ecr.GetRepositoryPolicyOutput{RegistryId: ptr("058264221858"), RepositoryName: in.RepositoryName, PolicyText: ptr(text)}, nil
	}})
	got, err := c.GetECRRepositoryPolicy(ctx, "frefins/backend-total", "")
	if err != nil || !got.Found || got.Text != text || got.RegistryID != "058264221858" || got.Repository != "frefins/backend-total" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if gotIn.RegistryId != nil {
		t.Errorf("empty registryID must not be sent, got %q", *gotIn.RegistryId)
	}
	if _, err := c.GetECRRepositoryPolicy(ctx, "r", "111122223333"); err != nil || gotIn.RegistryId == nil || *gotIn.RegistryId != "111122223333" {
		t.Errorf("registryID not passed: %+v, %v", gotIn, err)
	}
}

func TestGetECRRepositoryPolicyNoPolicy(t *testing.T) {
	c := newFake(&fake{getRepositoryPolicy: func(*ecr.GetRepositoryPolicyInput) (*ecr.GetRepositoryPolicyOutput, error) {
		return nil, &smithy.GenericAPIError{Code: "RepositoryPolicyNotFoundException", Message: "none"}
	}})
	got, err := c.GetECRRepositoryPolicy(ctx, "r", "")
	if err != nil || got.Found || got.Text != "" || got.Repository != "r" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestGetECRRepositoryPolicyErrors(t *testing.T) {
	for code, check := range map[string]func(error) bool{"RepositoryNotFoundException": IsNotFound, "AccessDeniedException": IsAuth} {
		c := newFake(&fake{getRepositoryPolicy: func(*ecr.GetRepositoryPolicyInput) (*ecr.GetRepositoryPolicyOutput, error) {
			return nil, &smithy.GenericAPIError{Code: code, Message: "x"}
		}})
		if _, err := c.GetECRRepositoryPolicy(ctx, "r", ""); err == nil || !check(err) {
			t.Errorf("%s: want matching error, got %v", code, err)
		}
	}
}

func TestListSecrets(t *testing.T) {
	when := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	calls := 0
	c := newFake(&fake{listSecrets: func(in *secretsmanager.ListSecretsInput) (*secretsmanager.ListSecretsOutput, error) {
		calls++
		if calls == 1 {
			f := in.Filters
			if len(f) != 1 || f[0].Key != smtypes.FilterNameStringTypeName || f[0].Values[0] != "abfi/" || *in.MaxResults != 2 {
				t.Errorf("input %+v", in)
			}
			return &secretsmanager.ListSecretsOutput{NextToken: ptr("n"), SecretList: []smtypes.SecretListEntry{
				{Name: ptr("abfi/dev/application"), ARN: ptr("arn:1"), Description: ptr("d"), LastChangedDate: &when},
			}}, nil
		}
		if in.NextToken == nil || *in.NextToken != "n" {
			t.Errorf("next token not passed")
		}
		return &secretsmanager.ListSecretsOutput{SecretList: []smtypes.SecretListEntry{
			{Name: ptr("abfi/dev/b"), LastAccessedDate: &when}, {Name: ptr("abfi/dev/c")},
		}}, nil
	}})
	got, err := c.ListSecrets(ctx, SecretsOptions{Prefix: "abfi/", Limit: 2})
	if err != nil || len(got) != 2 || calls != 2 {
		t.Fatalf("got %+v calls %d %v", got, calls, err)
	}
	if got[0].Name != "abfi/dev/application" || !got[0].LastChanged.Equal(when) || !got[0].LastAccessed.IsZero() || got[1].LastAccessed.IsZero() {
		t.Errorf("fields %+v", got)
	}
}

func TestListSecretsNoPrefixNoFilter(t *testing.T) {
	c := newFake(&fake{listSecrets: func(in *secretsmanager.ListSecretsInput) (*secretsmanager.ListSecretsOutput, error) {
		if in.Filters != nil || *in.MaxResults != 50 {
			t.Errorf("input %+v", in)
		}
		return &secretsmanager.ListSecretsOutput{}, nil
	}})
	if got, err := c.ListSecrets(ctx, SecretsOptions{}); err != nil || got == nil || len(got) != 0 {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestGetSecretValue(t *testing.T) {
	const raw = `{"DOORAY_MESSENGER_CREDENTIAL":"s3cr3t"}`
	when := time.Now()
	c := newFake(&fake{getSecretValue: func(in *secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error) {
		if *in.SecretId != "abfi/dev/application" || in.VersionStage != nil {
			t.Errorf("input %+v", in)
		}
		return &secretsmanager.GetSecretValueOutput{
			Name: ptr("abfi/dev/application"), ARN: ptr("arn:1"), VersionId: ptr("v1"),
			VersionStages: []string{"AWSCURRENT"}, CreatedDate: &when, SecretString: ptr(raw),
		}, nil
	}})
	got, err := c.GetSecretValue(ctx, "abfi/dev/application", "")
	if err != nil || got.SecretString != raw || got.Binary || got.VersionID != "v1" || got.VersionStages[0] != "AWSCURRENT" {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestGetSecretValueVersionStage(t *testing.T) {
	c := newFake(&fake{getSecretValue: func(in *secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error) {
		if in.VersionStage == nil || *in.VersionStage != "AWSPREVIOUS" {
			t.Errorf("stage %v", in.VersionStage)
		}
		return &secretsmanager.GetSecretValueOutput{SecretString: ptr("x")}, nil
	}})
	if _, err := c.GetSecretValue(ctx, "s", "AWSPREVIOUS"); err != nil {
		t.Error(err)
	}
}

func TestGetSecretValueBinaryOnly(t *testing.T) {
	c := newFake(&fake{getSecretValue: func(*secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error) {
		return &secretsmanager.GetSecretValueOutput{Name: ptr("bin"), SecretBinary: []byte{1, 2}}, nil
	}})
	got, err := c.GetSecretValue(ctx, "bin", "")
	if err != nil || !got.Binary || got.SecretString != "" || got.Name != "bin" {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestGetSecretValueErrors(t *testing.T) {
	const secret = "s3cr3t"
	notFound := &smithy.GenericAPIError{Code: "ResourceNotFoundException", Message: "Secrets Manager can't find the specified secret."}
	denied := &smithy.GenericAPIError{Code: "AccessDeniedException", Message: "no"}
	var next error = notFound
	c := newFake(&fake{getSecretValue: func(*secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error) {
		return nil, next
	}})
	_, err := c.GetSecretValue(ctx, "missing", "")
	if err == nil || !IsNotFound(err) || IsAuth(err) {
		t.Errorf("not found: %v", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Error("error leaks value")
	}
	next = denied
	if _, err = c.GetSecretValue(ctx, "x", ""); !IsAuth(err) || IsNotFound(err) {
		t.Errorf("denied: %v", err)
	}
}

func TestSecretMetadataHasNoValueField(t *testing.T) {
	if _, ok := reflect.TypeOf(Secret{}).FieldByNameFunc(func(n string) bool { return strings.Contains(n, "Value") || n == "SecretString" }); ok {
		t.Error("Secret must not carry a value")
	}
}

func (f *fake) ListHostedZones(_ context.Context, in *route53.ListHostedZonesInput, _ ...func(*route53.Options)) (*route53.ListHostedZonesOutput, error) {
	return f.listHostedZones(in)
}
func (f *fake) GetHostedZone(_ context.Context, in *route53.GetHostedZoneInput, _ ...func(*route53.Options)) (*route53.GetHostedZoneOutput, error) {
	return f.getHostedZone(in)
}
func (f *fake) ListResourceRecordSets(_ context.Context, in *route53.ListResourceRecordSetsInput, _ ...func(*route53.Options)) (*route53.ListResourceRecordSetsOutput, error) {
	return f.listRecordSets(in)
}
func (f *fake) ListCertificates(_ context.Context, in *acm.ListCertificatesInput, _ ...func(*acm.Options)) (*acm.ListCertificatesOutput, error) {
	return f.listCertificates(in)
}
func (f *fake) DescribeCertificate(_ context.Context, in *acm.DescribeCertificateInput, _ ...func(*acm.Options)) (*acm.DescribeCertificateOutput, error) {
	return f.describeCertificate(in)
}
func (f *fake) DescribeLoadBalancers(_ context.Context, in *elasticloadbalancingv2.DescribeLoadBalancersInput, _ ...func(*elasticloadbalancingv2.Options)) (*elasticloadbalancingv2.DescribeLoadBalancersOutput, error) {
	return f.describeLBs(in)
}
func (f *fake) DescribeListeners(_ context.Context, in *elasticloadbalancingv2.DescribeListenersInput, _ ...func(*elasticloadbalancingv2.Options)) (*elasticloadbalancingv2.DescribeListenersOutput, error) {
	return f.describeListeners(in)
}
func (f *fake) DescribeListenerCertificates(_ context.Context, in *elasticloadbalancingv2.DescribeListenerCertificatesInput, _ ...func(*elasticloadbalancingv2.Options)) (*elasticloadbalancingv2.DescribeListenerCertificatesOutput, error) {
	return f.describeListenerCerts(in)
}
func (f *fake) DescribeRules(_ context.Context, in *elasticloadbalancingv2.DescribeRulesInput, _ ...func(*elasticloadbalancingv2.Options)) (*elasticloadbalancingv2.DescribeRulesOutput, error) {
	return f.describeRules(in)
}
func (f *fake) DescribeAccountLimits(_ context.Context, in *elasticloadbalancingv2.DescribeAccountLimitsInput, _ ...func(*elasticloadbalancingv2.Options)) (*elasticloadbalancingv2.DescribeAccountLimitsOutput, error) {
	return f.describeLimits(in)
}

func TestRoute53HostedZones(t *testing.T) {
	calls := 0
	c := newFake(&fake{
		listHostedZones: func(in *route53.ListHostedZonesInput) (*route53.ListHostedZonesOutput, error) {
			calls++
			if calls == 1 {
				return &route53.ListHostedZonesOutput{IsTruncated: true, NextMarker: ptr("m"), HostedZones: []r53types.HostedZone{
					{Id: ptr("/hostedzone/Z1"), Name: ptr("a.example.com."), ResourceRecordSetCount: ptr(int64(5)), Config: &r53types.HostedZoneConfig{PrivateZone: true, Comment: ptr("c")}},
				}}, nil
			}
			if in.Marker == nil || *in.Marker != "m" {
				t.Errorf("marker %v", in.Marker)
			}
			return &route53.ListHostedZonesOutput{HostedZones: []r53types.HostedZone{{Id: ptr("/hostedzone/Z2"), Name: ptr("b.")}}}, nil
		},
		getHostedZone: func(in *route53.GetHostedZoneInput) (*route53.GetHostedZoneOutput, error) {
			if *in.Id != "Z1" {
				t.Errorf("id %s", *in.Id)
			}
			return &route53.GetHostedZoneOutput{HostedZone: &r53types.HostedZone{Id: ptr("/hostedzone/Z1"), Name: ptr("a.")},
				DelegationSet: &r53types.DelegationSet{NameServers: []string{"ns1"}}}, nil
		},
	})
	zs, err := c.ListRoute53HostedZones(ctx, 0)
	if err != nil || len(zs) != 2 || zs[0].ID != "Z1" || !zs[0].Private || zs[0].RecordCount != 5 || zs[0].Comment != "c" || zs[1].ID != "Z2" {
		t.Fatalf("got %+v %v", zs, err)
	}
	z, err := c.GetRoute53HostedZone(ctx, "/hostedzone/Z1")
	if err != nil || z.ID != "Z1" || !reflect.DeepEqual(z.NameServers, []string{"ns1"}) {
		t.Errorf("got %+v %v", z, err)
	}
}

func TestListRoute53Records(t *testing.T) {
	ttl := int64(60)
	c := newFake(&fake{listRecordSets: func(in *route53.ListResourceRecordSetsInput) (*route53.ListResourceRecordSetsOutput, error) {
		if *in.HostedZoneId != "Z1" || in.StartRecordName == nil || *in.StartRecordName != "x.example.com." {
			t.Errorf("input %+v", in)
		}
		return &route53.ListResourceRecordSetsOutput{ResourceRecordSets: []r53types.ResourceRecordSet{
			{Name: ptr("x.example.com."), Type: r53types.RRTypeA, AliasTarget: &r53types.AliasTarget{DNSName: ptr("alb.amazonaws.com.")}},
			{Name: ptr("x.example.com."), Type: r53types.RRTypeTxt, TTL: &ttl, ResourceRecords: []r53types.ResourceRecord{{Value: ptr("\"v\"")}}},
			{Name: ptr("y.example.com."), Type: r53types.RRTypeA},
		}}, nil
	}})
	got, err := c.ListRoute53Records(ctx, "/hostedzone/Z1", "A", "X.example.com", 0)
	if err != nil || len(got) != 1 || got[0].Alias != "alb.amazonaws.com." || got[0].TTL != nil {
		t.Errorf("got %+v %v", got, err)
	}
	got, err = c.ListRoute53Records(ctx, "Z1", "", "x.example.com.", 0)
	if err != nil || len(got) != 2 || got[1].TTL == nil || *got[1].TTL != 60 || got[1].Values[0] != "\"v\"" {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestACM(t *testing.T) {
	na := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	c := newFake(&fake{
		listCertificates: func(in *acm.ListCertificatesInput) (*acm.ListCertificatesOutput, error) {
			if !reflect.DeepEqual(in.CertificateStatuses, []acmtypes.CertificateStatus{"ISSUED"}) {
				t.Errorf("statuses %v", in.CertificateStatuses)
			}
			return &acm.ListCertificatesOutput{CertificateSummaryList: []acmtypes.CertificateSummary{
				{CertificateArn: ptr("arn:c"), DomainName: ptr("*.example.com"), Status: acmtypes.CertificateStatusIssued, NotAfter: &na},
			}}, nil
		},
		describeCertificate: func(in *acm.DescribeCertificateInput) (*acm.DescribeCertificateOutput, error) {
			return &acm.DescribeCertificateOutput{Certificate: &acmtypes.CertificateDetail{
				CertificateArn: in.CertificateArn, DomainName: ptr("*.example.com"), Status: acmtypes.CertificateStatusIssued,
				SubjectAlternativeNames: []string{"*.example.com", "example.com"}, InUseBy: []string{"arn:listener"}, NotAfter: &na,
			}}, nil
		},
	})
	l, err := c.ListACMCertificates(ctx, []string{"ISSUED"}, 0)
	if err != nil || len(l) != 1 || l[0].Status != "ISSUED" || l[0].NotAfter == nil {
		t.Errorf("got %+v %v", l, err)
	}
	d, err := c.DescribeACMCertificate(ctx, "arn:c")
	if err != nil || len(d.SANs) != 2 || d.InUseBy[0] != "arn:listener" {
		t.Errorf("got %+v %v", d, err)
	}
	c2 := newFake(&fake{listCertificates: func(in *acm.ListCertificatesInput) (*acm.ListCertificatesOutput, error) {
		if len(in.CertificateStatuses) < 2 {
			t.Errorf("default must request all statuses: %v", in.CertificateStatuses)
		}
		return &acm.ListCertificatesOutput{}, nil
	}})
	if _, err := c2.ListACMCertificates(ctx, nil, 0); err != nil {
		t.Error(err)
	}
}

func TestELB(t *testing.T) {
	calls := 0
	c := newFake(&fake{
		describeLBs: func(*elasticloadbalancingv2.DescribeLoadBalancersInput) (*elasticloadbalancingv2.DescribeLoadBalancersOutput, error) {
			return &elasticloadbalancingv2.DescribeLoadBalancersOutput{LoadBalancers: []elbtypes.LoadBalancer{
				{LoadBalancerArn: ptr("arn:lb"), LoadBalancerName: ptr("alb"), DNSName: ptr("alb.x"), Type: elbtypes.LoadBalancerTypeEnumApplication,
					State: &elbtypes.LoadBalancerState{Code: elbtypes.LoadBalancerStateEnumActive}},
			}}, nil
		},
		describeListeners: func(in *elasticloadbalancingv2.DescribeListenersInput) (*elasticloadbalancingv2.DescribeListenersOutput, error) {
			if *in.LoadBalancerArn != "arn:lb" {
				t.Errorf("lb %s", *in.LoadBalancerArn)
			}
			return &elasticloadbalancingv2.DescribeListenersOutput{Listeners: []elbtypes.Listener{{
				ListenerArn: ptr("arn:l"), Port: ptr(int32(443)), Protocol: elbtypes.ProtocolEnumHttps,
				Certificates:   []elbtypes.Certificate{{CertificateArn: ptr("arn:cert"), IsDefault: ptr(true)}},
				DefaultActions: []elbtypes.Action{{Type: elbtypes.ActionTypeEnumFixedResponse, FixedResponseConfig: &elbtypes.FixedResponseActionConfig{StatusCode: ptr("404")}}},
			}}}, nil
		},
		describeListenerCerts: func(*elasticloadbalancingv2.DescribeListenerCertificatesInput) (*elasticloadbalancingv2.DescribeListenerCertificatesOutput, error) {
			return &elasticloadbalancingv2.DescribeListenerCertificatesOutput{Certificates: []elbtypes.Certificate{
				{CertificateArn: ptr("arn:cert"), IsDefault: ptr(true)}, {CertificateArn: ptr("arn:cert2"), IsDefault: ptr(false)}}}, nil
		},
		describeRules: func(in *elasticloadbalancingv2.DescribeRulesInput) (*elasticloadbalancingv2.DescribeRulesOutput, error) {
			calls++
			if calls == 1 {
				return &elasticloadbalancingv2.DescribeRulesOutput{NextMarker: ptr("m"), Rules: []elbtypes.Rule{{
					RuleArn: ptr("arn:r1"), Priority: ptr("10"),
					Conditions: []elbtypes.RuleCondition{{Field: ptr("host-header"), HostHeaderConfig: &elbtypes.HostHeaderConditionConfig{Values: []string{"a.example.com"}}}},
					Actions:    []elbtypes.Action{{Type: elbtypes.ActionTypeEnumForward, TargetGroupArn: ptr("arn:tg")}},
				}}}, nil
			}
			return &elasticloadbalancingv2.DescribeRulesOutput{Rules: []elbtypes.Rule{{RuleArn: ptr("arn:rd"), Priority: ptr("default"), IsDefault: ptr(true)}}}, nil
		},
		describeLimits: func(*elasticloadbalancingv2.DescribeAccountLimitsInput) (*elasticloadbalancingv2.DescribeAccountLimitsOutput, error) {
			return &elasticloadbalancingv2.DescribeAccountLimitsOutput{Limits: []elbtypes.Limit{{Name: ptr("rules-per-application-load-balancer"), Max: ptr("100")}}}, nil
		},
	})
	lbs, err := c.ListELBLoadBalancers(ctx, 0)
	if err != nil || len(lbs) != 1 || lbs[0].State != "active" || lbs[0].Type != "application" {
		t.Errorf("lbs %+v %v", lbs, err)
	}
	ls, err := c.ListELBListeners(ctx, "arn:lb")
	if err != nil || len(ls) != 1 || ls[0].Port != 443 || ls[0].Protocol != "HTTPS" || ls[0].DefaultCertificateARN != "arn:cert" || ls[0].DefaultActions[0] != "fixed-response 404" {
		t.Errorf("listeners %+v %v", ls, err)
	}
	cs, err := c.ListELBListenerCertificates(ctx, "arn:l")
	if err != nil || len(cs) != 2 || !cs[0].Default || cs[1].Default {
		t.Errorf("certs %+v %v", cs, err)
	}
	rs, err := c.ListELBRules(ctx, "arn:l")
	if err != nil || len(rs) != 2 || rs[0].Conditions[0] != "host-header=a.example.com" || rs[0].Actions[0] != "forward arn:tg" || !rs[1].IsDefault {
		t.Errorf("rules %+v %v", rs, err)
	}
	lim, err := c.GetELBAccountLimits(ctx)
	if err != nil || len(lim) != 1 || lim[0].Max != "100" {
		t.Errorf("limits %+v %v", lim, err)
	}
}

func TestELBAccessDeniedIsAuth(t *testing.T) {
	c := newFake(&fake{describeLimits: func(*elasticloadbalancingv2.DescribeAccountLimitsInput) (*elasticloadbalancingv2.DescribeAccountLimitsOutput, error) {
		return nil, &smithy.GenericAPIError{Code: "AccessDenied", Message: "no"}
	}})
	if _, err := c.GetELBAccountLimits(ctx); !IsAuth(err) {
		t.Errorf("want auth error, got %v", err)
	}
}
