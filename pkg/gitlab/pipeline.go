// @author Seok Kyun. Choi.
// @since 2026-07-13
package gitlab

import (
	"fmt"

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
