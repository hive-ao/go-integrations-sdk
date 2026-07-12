// @author Seok Kyun. Choi.
// @since 2026-07-11
package github

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/go-github/v69/github"
)

// WebhookInput describes a GitHub repository webhook to register.
type WebhookInput struct {
	URL         string
	SecretToken string
	ContentType string // "json" or "form"; defaults to "json"
	Events      []string
	Active      bool
}

// ApplyWebhooks registers webhooks on owner/repo that do not already exist,
// matched by URL. Existing webhooks are left untouched (no update support).
func ApplyWebhooks(ctx context.Context, client *github.Client, owner, repo string, hooks []WebhookInput) error {
	existing, _, err := client.Repositories.ListHooks(ctx, owner, repo, nil)
	if err != nil {
		return fmt.Errorf("webhook 목록을 조회할 수 없습니다 (%s/%s): %w", owner, repo, err)
	}

	existingURLs := make(map[string]bool, len(existing))
	for _, h := range existing {
		if url := h.GetConfig().GetURL(); url != "" {
			existingURLs[url] = true
		}
	}

	for _, in := range hooks {
		if existingURLs[in.URL] {
			continue
		}

		contentType := in.ContentType
		if contentType == "" {
			contentType = "json"
		}

		hook := &github.Hook{
			Active: github.Ptr(in.Active),
			Events: in.Events,
			Config: &github.HookConfig{
				URL:         github.Ptr(in.URL),
				ContentType: github.Ptr(contentType),
			},
		}
		if in.SecretToken != "" {
			hook.Config.Secret = github.Ptr(in.SecretToken)
		}

		if _, _, err := client.Repositories.CreateHook(ctx, owner, repo, hook); err != nil {
			return fmt.Errorf("webhook을 등록할 수 없습니다 (%s): %w", in.URL, err)
		}
	}
	return nil
}

// ValidateAndParseWebhook verifies the HMAC signature of an incoming GitHub
// webhook request (X-Hub-Signature-256) against secret, then parses the
// payload into its concrete event type (e.g. *github.IssuesEvent,
// *github.PullRequestEvent) based on the X-GitHub-Event header. GitHub
// webhooks always carry a cryptographic signature, unlike GitLab's plain
// shared-secret token — that's why this function bundles verification with
// parsing. pkg/gitlab.ParseHook wraps payload parsing too, but callers still
// verify X-Gitlab-Token themselves, since there's no signature computation
// worth centralizing there.
func ValidateAndParseWebhook(r *http.Request, secret string) (any, error) {
	payload, err := github.ValidatePayload(r, []byte(secret))
	if err != nil {
		return nil, fmt.Errorf("webhook 서명 검증에 실패했습니다: %w", err)
	}

	event, err := github.ParseWebHook(github.WebHookType(r), payload)
	if err != nil {
		return nil, fmt.Errorf("webhook 페이로드를 파싱할 수 없습니다: %w", err)
	}
	return event, nil
}
