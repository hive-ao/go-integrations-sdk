// @author Seok Kyun. Choi.
// @since 2026-07-09
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// WebhookInput describes a GitLab project webhook to register.
type WebhookInput struct {
	URL                    string
	SecretToken            string
	SSLVerify              bool
	PushEventsBranchFilter string
	Events                 WebhookEventsInput
}

// WebhookEventsInput lists the event types that trigger a webhook.
type WebhookEventsInput struct {
	Push                  bool
	TagPush               bool
	Comments              bool
	ConfidentialComments  bool
	WorkItems             bool
	ConfidentialWorkItems bool
	MergeRequests         bool
	Job                   bool
	Pipeline              bool
	WikiPage              bool
	Deployment            bool
	Releases              bool
	ResourceAccessToken   bool
}

// ApplyWebhooks applies webhooks to projectID, matched by URL.
//
// mode controls how a webhook whose URL already exists on the project is
// treated:
//   - ApplyModeSkipExisting (default): left untouched — no update support.
//   - ApplyModeConverge: updated in place to match the desired settings.
//
// Either way, webhooks whose URL doesn't exist yet are always created.
func ApplyWebhooks(client *gitlab.Client, projectID int, hooks []WebhookInput, mode ApplyMode) error {
	existing, _, err := client.Projects.ListProjectHooks(projectID, nil)
	if err != nil {
		return fmt.Errorf("webhook 목록을 조회할 수 없습니다: %w", err)
	}

	existingByURL := make(map[string]*gitlab.ProjectHook, len(existing))
	for _, h := range existing {
		existingByURL[h.URL] = h
	}

	for _, h := range hooks {
		if eh, ok := existingByURL[h.URL]; ok {
			if mode == ApplyModeSkipExisting {
				continue
			}
			if err := editProjectHook(client, projectID, eh.ID, h); err != nil {
				return fmt.Errorf("webhook을 갱신할 수 없습니다 (%s): %w", h.URL, err)
			}
			continue
		}

		if err := addProjectHook(client, projectID, h); err != nil {
			return fmt.Errorf("webhook을 등록할 수 없습니다 (%s): %w", h.URL, err)
		}
	}
	return nil
}

func addProjectHook(client *gitlab.Client, projectID int, h WebhookInput) error {
	opt := &gitlab.AddProjectHookOptions{
		URL:                       gitlab.Ptr(h.URL),
		EnableSSLVerification:     gitlab.Ptr(h.SSLVerify),
		PushEvents:                gitlab.Ptr(h.Events.Push),
		TagPushEvents:             gitlab.Ptr(h.Events.TagPush),
		NoteEvents:                gitlab.Ptr(h.Events.Comments),
		ConfidentialNoteEvents:    gitlab.Ptr(h.Events.ConfidentialComments),
		IssuesEvents:              gitlab.Ptr(h.Events.WorkItems),
		ConfidentialIssuesEvents:  gitlab.Ptr(h.Events.ConfidentialWorkItems),
		MergeRequestsEvents:       gitlab.Ptr(h.Events.MergeRequests),
		JobEvents:                 gitlab.Ptr(h.Events.Job),
		PipelineEvents:            gitlab.Ptr(h.Events.Pipeline),
		WikiPageEvents:            gitlab.Ptr(h.Events.WikiPage),
		DeploymentEvents:          gitlab.Ptr(h.Events.Deployment),
		ReleasesEvents:            gitlab.Ptr(h.Events.Releases),
		ResourceAccessTokenEvents: gitlab.Ptr(h.Events.ResourceAccessToken),
	}
	if h.SecretToken != "" {
		opt.Token = gitlab.Ptr(h.SecretToken)
	}
	if h.PushEventsBranchFilter != "" {
		opt.PushEventsBranchFilter = gitlab.Ptr(h.PushEventsBranchFilter)
	}

	_, _, err := client.Projects.AddProjectHook(projectID, opt)
	return err
}

func editProjectHook(client *gitlab.Client, projectID, hookID int, h WebhookInput) error {
	opt := &gitlab.EditProjectHookOptions{
		URL:                       gitlab.Ptr(h.URL),
		EnableSSLVerification:     gitlab.Ptr(h.SSLVerify),
		PushEvents:                gitlab.Ptr(h.Events.Push),
		TagPushEvents:             gitlab.Ptr(h.Events.TagPush),
		NoteEvents:                gitlab.Ptr(h.Events.Comments),
		ConfidentialNoteEvents:    gitlab.Ptr(h.Events.ConfidentialComments),
		IssuesEvents:              gitlab.Ptr(h.Events.WorkItems),
		ConfidentialIssuesEvents:  gitlab.Ptr(h.Events.ConfidentialWorkItems),
		MergeRequestsEvents:       gitlab.Ptr(h.Events.MergeRequests),
		JobEvents:                 gitlab.Ptr(h.Events.Job),
		PipelineEvents:            gitlab.Ptr(h.Events.Pipeline),
		WikiPageEvents:            gitlab.Ptr(h.Events.WikiPage),
		DeploymentEvents:          gitlab.Ptr(h.Events.Deployment),
		ReleasesEvents:            gitlab.Ptr(h.Events.Releases),
		ResourceAccessTokenEvents: gitlab.Ptr(h.Events.ResourceAccessToken),
	}
	if h.SecretToken != "" {
		opt.Token = gitlab.Ptr(h.SecretToken)
	}
	if h.PushEventsBranchFilter != "" {
		opt.PushEventsBranchFilter = gitlab.Ptr(h.PushEventsBranchFilter)
	}

	_, _, err := client.Projects.EditProjectHook(projectID, hookID, opt)
	return err
}

// ParseHook unmarshals payload into its concrete xanzy/go-gitlab event type
// (e.g. *gitlab.PushEvent, *gitlab.MergeEvent) based on eventType — a thin
// pass-through to xanzy/go-gitlab's own ParseHook. Unlike pkg/github's
// ValidateAndParseWebhook, this does not also verify the request: GitLab's
// X-Gitlab-Token is a plain shared-secret comparison (not a cryptographic
// signature), so bundling verification here wouldn't add the same value it
// does for GitHub's HMAC signature. Callers still verify X-Gitlab-Token
// themselves (e.g. with crypto/subtle.ConstantTimeCompare) before calling this.
func ParseHook(eventType gitlab.EventType, payload []byte) (any, error) {
	return gitlab.ParseHook(eventType, payload)
}
