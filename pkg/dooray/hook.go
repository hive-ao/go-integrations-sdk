// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"encoding/json"
	"fmt"
)

// ProjectHookType selects whether a project hook fires on task events or
// project events. The set of valid SendEvents values in CreateProjectHookInput
// depends on this.
type ProjectHookType string

const (
	ProjectHookTypeTask    ProjectHookType = "task"
	ProjectHookTypeProject ProjectHookType = "project"
)

// CreateProjectHookInput configures a new project hook.
type CreateProjectHookInput struct {
	URL  string
	Type ProjectHookType // defaults to ProjectHookTypeTask if empty

	// SendEvents lists the event names Dooray should POST to URL for. Valid
	// values depend on Type:
	//   task:    postCreated, postTagChanged, postWorkflowChanged, postDueDateChanged,
	//            postCommentCreated, postSubjectChanged, postBodyChanged, postUserChanged,
	//            postMilestoneChanged, postParentChanged, postMoved
	//   project: stateChanged, codeChanged, memberChanged
	// The HookEvent* constants cover the events ParseWebhook can decode; postParentChanged,
	// postMoved, and the project-type events have no documented payload shape yet and must
	// be passed as raw strings if registered.
	SendEvents []string

	// IncludeBody/EmbedInlineImage apply only to the postCreated, postBodyChanged,
	// postCommentCreated, and postCommentUpdated events.
	IncludeBody      bool
	EmbedInlineImage bool
}

// CreateProjectHook registers a webhook that Dooray calls at in.URL when the
// given project's task or project events occur, and returns the created hook ID.
func (c *Client) CreateProjectHook(projectID string, in CreateProjectHookInput) (string, error) {
	hookType := in.Type
	if hookType == "" {
		hookType = ProjectHookTypeTask
	}
	payload := map[string]any{
		"url":        in.URL,
		"type":       hookType,
		"sendEvents": in.SendEvents,
	}
	if in.IncludeBody || in.EmbedInlineImage {
		payload["option"] = map[string]any{
			"body": map[string]any{
				"include":          in.IncludeBody,
				"embedInlineImage": in.EmbedInlineImage,
			},
		}
	}
	data, err := c.postJSON(c.projectBase(projectID)+"/hooks", payload)
	if err != nil {
		return "", fmt.Errorf("create project hook: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create project hook response: %w", err)
	}
	return resp.Result.ID, nil
}
