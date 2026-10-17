// @author Seok Kyun. Choi.
// @since 2026-07-13
package gitlab

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/xanzy/go-gitlab"
)

// ListProjectPipelinesInput filters the pipelines of a single project.
type ListProjectPipelinesInput struct {
	ProjectPath string
	Status      string
	Ref         string
	SHA         string
	Source      string
	Page        int
	PerPage     int
	OrderBy     string
	Sort        string
}

// ListProjectPipelines lists the pipelines of in.ProjectPath. The returned
// *gitlab.Response carries pagination metadata (TotalItems, CurrentPage,
// ItemsPerPage).
func ListProjectPipelines(client *gitlab.Client, in ListProjectPipelinesInput) ([]*gitlab.PipelineInfo, *gitlab.Response, error) {
	opt := &gitlab.ListProjectPipelinesOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.Status != "" {
		opt.Status = gitlab.Ptr(gitlab.BuildStateValue(in.Status))
	}
	if in.Ref != "" {
		opt.Ref = gitlab.Ptr(in.Ref)
	}
	if in.SHA != "" {
		opt.SHA = gitlab.Ptr(in.SHA)
	}
	if in.Source != "" {
		opt.Source = gitlab.Ptr(in.Source)
	}
	if in.OrderBy != "" {
		opt.OrderBy = gitlab.Ptr(in.OrderBy)
	}
	if in.Sort != "" {
		opt.Sort = gitlab.Ptr(in.Sort)
	}

	pipelines, resp, err := client.Pipelines.ListProjectPipelines(in.ProjectPath, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("파이프라인 목록을 조회할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return pipelines, resp, nil
}

// GetPipeline fetches a single pipeline by ID, including duration, web URL
// and detailed status.
func GetPipeline(client *gitlab.Client, projectPath string, pipelineID int) (*gitlab.Pipeline, error) {
	pipeline, _, err := client.Pipelines.GetPipeline(projectPath, pipelineID)
	if err != nil {
		return nil, fmt.Errorf("파이프라인을 조회할 수 없습니다 (%s #%d): %w", projectPath, pipelineID, err)
	}
	return pipeline, nil
}

// GetPipelineTestReport fetches the JUnit test report of a pipeline
// (artifacts:reports:junit): total/success/failed/skipped/error counts and
// the per-suite cases. A pipeline without a JUnit report yields zero counts.
func GetPipelineTestReport(client *gitlab.Client, projectPath string, pipelineID int) (*gitlab.PipelineTestReport, error) {
	report, _, err := client.Pipelines.GetPipelineTestReport(projectPath, pipelineID)
	if err != nil {
		return nil, fmt.Errorf("파이프라인 테스트 리포트를 조회할 수 없습니다 (%s #%d): %w", projectPath, pipelineID, err)
	}
	return report, nil
}

// PipelineTestReportSummary is the response of
// GET /projects/:id/pipelines/:pid/test_report_summary. go-gitlab v0.108.0 has
// no type for it.
type PipelineTestReportSummary struct {
	Total      PipelineTestReportSummaryTotal   `json:"total"`
	TestSuites []PipelineTestReportSummarySuite `json:"test_suites"`
}

// PipelineTestReportSummaryTotal holds the pipeline-wide counts.
type PipelineTestReportSummaryTotal struct {
	Time       float64 `json:"time"`
	Count      int     `json:"count"`
	Success    int     `json:"success"`
	Failed     int     `json:"failed"`
	Skipped    int     `json:"skipped"`
	Error      int     `json:"error"`
	SuiteError *string `json:"suite_error"`
}

// PipelineTestReportSummarySuite holds the counts of one test suite.
type PipelineTestReportSummarySuite struct {
	Name         string  `json:"name"`
	TotalTime    float64 `json:"total_time"`
	TotalCount   int     `json:"total_count"`
	SuccessCount int     `json:"success_count"`
	FailedCount  int     `json:"failed_count"`
	SkippedCount int     `json:"skipped_count"`
	ErrorCount   int     `json:"error_count"`
	BuildIDs     []int   `json:"build_ids"`
	SuiteError   *string `json:"suite_error"`
}

// GetPipelineTestReportSummary fetches the test report summary of a pipeline.
// Unlike GetPipelineTestReport it is served from GitLab's database, so it
// stays available after the JUnit artifacts expire.
func GetPipelineTestReportSummary(ctx context.Context, client *gitlab.Client, projectPath string, pipelineID int) (*PipelineTestReportSummary, error) {
	u := fmt.Sprintf("projects/%s/pipelines/%d/test_report_summary", gitlab.PathEscape(projectPath), pipelineID)
	req, err := client.NewRequest(http.MethodGet, u, nil, []gitlab.RequestOptionFunc{gitlab.WithContext(ctx)})
	if err != nil {
		return nil, fmt.Errorf("파이프라인 테스트 리포트 요약을 조회할 수 없습니다 (%s #%d): %w", projectPath, pipelineID, err)
	}
	summary := new(PipelineTestReportSummary)
	if _, err := client.Do(req, summary); err != nil {
		return nil, fmt.Errorf("파이프라인 테스트 리포트 요약을 조회할 수 없습니다 (%s #%d): %w", projectPath, pipelineID, err)
	}
	return summary, nil
}

// ListPipelineJobs lists the jobs of the pipeline identified by pipelineID,
// one per stage.
func ListPipelineJobs(client *gitlab.Client, projectPath string, pipelineID int, page, perPage int) ([]*gitlab.Job, *gitlab.Response, error) {
	opt := &gitlab.ListJobsOptions{
		ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage},
	}

	jobs, resp, err := client.Jobs.ListPipelineJobs(projectPath, pipelineID, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("파이프라인 job 목록을 조회할 수 없습니다 (%s #%d): %w", projectPath, pipelineID, err)
	}
	return jobs, resp, nil
}

// GetJob fetches a single job by ID.
func GetJob(client *gitlab.Client, projectPath string, jobID int) (*gitlab.Job, error) {
	job, _, err := client.Jobs.GetJob(projectPath, jobID)
	if err != nil {
		return nil, fmt.Errorf("job을 조회할 수 없습니다 (%s #%d): %w", projectPath, jobID, err)
	}
	return job, nil
}

// GetJobTrace fetches the log (trace) of a single job.
func GetJobTrace(client *gitlab.Client, projectPath string, jobID int) (string, error) {
	trace, _, err := client.Jobs.GetTraceFile(projectPath, jobID)
	if err != nil {
		return "", fmt.Errorf("job 로그를 조회할 수 없습니다 (%s #%d): %w", projectPath, jobID, err)
	}

	b, err := io.ReadAll(trace)
	if err != nil {
		return "", fmt.Errorf("job 로그를 읽을 수 없습니다 (%s #%d): %w", projectPath, jobID, err)
	}
	return string(b), nil
}

// RetryJob retries a single failed or canceled job.
func RetryJob(client *gitlab.Client, projectPath string, jobID int) (*gitlab.Job, error) {
	job, _, err := client.Jobs.RetryJob(projectPath, jobID)
	if err != nil {
		return nil, fmt.Errorf("job을 재시도할 수 없습니다 (%s #%d): %w", projectPath, jobID, err)
	}
	return job, nil
}

// PlayJob triggers a manual job (GitLab CI "when: manual").
func PlayJob(client *gitlab.Client, projectPath string, jobID int) (*gitlab.Job, error) {
	job, _, err := client.Jobs.PlayJob(projectPath, jobID, nil)
	if err != nil {
		return nil, fmt.Errorf("job을 실행할 수 없습니다 (%s #%d): %w", projectPath, jobID, err)
	}
	return job, nil
}

// RetryPipelineBuild retries every failed or canceled job of a pipeline —
// the same action as GitLab's UI "Retry" button. Jobs that already
// succeeded are left untouched.
func RetryPipelineBuild(client *gitlab.Client, projectPath string, pipelineID int) (*gitlab.Pipeline, error) {
	pipeline, _, err := client.Pipelines.RetryPipelineBuild(projectPath, pipelineID)
	if err != nil {
		return nil, fmt.Errorf("파이프라인을 재시도할 수 없습니다 (%s #%d): %w", projectPath, pipelineID, err)
	}
	return pipeline, nil
}

// CancelJob cancels a single running job. The job can be retried afterwards
// via RetryJob.
func CancelJob(client *gitlab.Client, projectPath string, jobID int) (*gitlab.Job, error) {
	job, _, err := client.Jobs.CancelJob(projectPath, jobID)
	if err != nil {
		return nil, fmt.Errorf("job을 취소할 수 없습니다 (%s #%d): %w", projectPath, jobID, err)
	}
	return job, nil
}

// CancelPipelineBuild cancels every running job of a pipeline. The
// pipeline can be retried afterwards via RetryPipelineBuild.
func CancelPipelineBuild(client *gitlab.Client, projectPath string, pipelineID int) (*gitlab.Pipeline, error) {
	pipeline, _, err := client.Pipelines.CancelPipelineBuild(projectPath, pipelineID)
	if err != nil {
		return nil, fmt.Errorf("파이프라인을 취소할 수 없습니다 (%s #%d): %w", projectPath, pipelineID, err)
	}
	return pipeline, nil
}
