// @author Seok Kyun. Choi.
// @since 2026-07-13
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// ListWorkflows lists the workflow definitions (.github/workflows/*.yml) of
// a repository.
func ListWorkflows(ctx context.Context, client *github.Client, owner, repo string, page, perPage int) (*github.Workflows, *github.Response, error) {
	opt := &github.ListOptions{Page: page, PerPage: perPage}

	workflows, resp, err := client.Actions.ListWorkflows(ctx, owner, repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("워크플로우 목록을 조회할 수 없습니다 (%s/%s): %w", owner, repo, err)
	}
	return workflows, resp, nil
}

// ListWorkflowRunsInput filters the workflow runs of a repository across
// every workflow.
type ListWorkflowRunsInput struct {
	Owner   string
	Repo    string
	Status  string
	Branch  string
	Event   string
	Actor   string
	Page    int
	PerPage int
	// Created filters runs by creation/update time using GitHub's date
	// qualifier syntax (e.g. ">=2026-07-19T00:00:00Z"), useful for
	// polling for runs since a cursor. See GitHub's "Understanding the
	// search syntax" docs for the full qualifier grammar.
	Created string
}

// ListWorkflowRuns lists the workflow runs of in.Owner/in.Repo. The returned
// *github.Response carries pagination metadata.
func ListWorkflowRuns(ctx context.Context, client *github.Client, in ListWorkflowRunsInput) (*github.WorkflowRuns, *github.Response, error) {
	opt := &github.ListWorkflowRunsOptions{
		Status:      in.Status,
		Branch:      in.Branch,
		Event:       in.Event,
		Actor:       in.Actor,
		Created:     in.Created,
		ListOptions: github.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}

	runs, resp, err := client.Actions.ListRepositoryWorkflowRuns(ctx, in.Owner, in.Repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("워크플로우 실행 목록을 조회할 수 없습니다 (%s/%s): %w", in.Owner, in.Repo, err)
	}
	return runs, resp, nil
}

// GetWorkflowRun fetches a single workflow run by ID.
func GetWorkflowRun(ctx context.Context, client *github.Client, owner, repo string, runID int64) (*github.WorkflowRun, error) {
	run, _, err := client.Actions.GetWorkflowRunByID(ctx, owner, repo, runID)
	if err != nil {
		return nil, fmt.Errorf("워크플로우 실행을 조회할 수 없습니다 (%s/%s #%d): %w", owner, repo, runID, err)
	}
	return run, nil
}

// ListWorkflowJobsInput filters the jobs of a single workflow run.
type ListWorkflowJobsInput struct {
	Owner   string
	Repo    string
	RunID   int64
	Page    int
	PerPage int
}

// ListWorkflowJobs lists the jobs of the workflow run identified by
// in.RunID.
func ListWorkflowJobs(ctx context.Context, client *github.Client, in ListWorkflowJobsInput) (*github.Jobs, *github.Response, error) {
	opt := &github.ListWorkflowJobsOptions{
		ListOptions: github.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}

	jobs, resp, err := client.Actions.ListWorkflowJobs(ctx, in.Owner, in.Repo, in.RunID, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("워크플로우 job 목록을 조회할 수 없습니다 (%s/%s #%d): %w", in.Owner, in.Repo, in.RunID, err)
	}
	return jobs, resp, nil
}

// GetWorkflowJob fetches a single workflow job by ID.
func GetWorkflowJob(ctx context.Context, client *github.Client, owner, repo string, jobID int64) (*github.WorkflowJob, error) {
	job, _, err := client.Actions.GetWorkflowJobByID(ctx, owner, repo, jobID)
	if err != nil {
		return nil, fmt.Errorf("워크플로우 job을 조회할 수 없습니다 (%s/%s #%d): %w", owner, repo, jobID, err)
	}
	return job, nil
}
