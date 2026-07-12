// @author Seok Kyun. Choi.
// @since 2026-07-12
package github

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// ProtectedBranchInput describes a branch protection rule to apply.
// GitHub's branch protection model doesn't map 1:1 to GitLab's push/merge
// access levels — it centers on requiring pull requests (with N approvals)
// before merging, plus force-push/deletion toggles.
type ProtectedBranchInput struct {
	Name                   string
	RequirePullRequest     bool
	RequiredApprovingCount int
	EnforceAdmins          bool
	AllowForcePushes       bool
	AllowDeletions         bool
}

// ApplyProtectedBranches applies branch protection rules to owner/repo.
// Branches whose existing protection already matches the desired settings
// are left untouched; changed ones are overwritten via UpdateBranchProtection
// (GitHub's API replaces the full protection config on every call, unlike
// GitLab which requires an unprotect-then-reprotect round trip).
func ApplyProtectedBranches(ctx context.Context, client *github.Client, owner, repo string, branches []ProtectedBranchInput) error {
	for _, pb := range branches {
		existing, _, err := client.Repositories.GetBranchProtection(ctx, owner, repo, pb.Name)
		if err != nil && !errors.Is(err, github.ErrBranchNotProtected) {
			return fmt.Errorf("브랜치 보호 상태를 조회할 수 없습니다 (%s): %w", pb.Name, err)
		}
		if existing != nil && protectedBranchMatches(existing, pb) {
			continue
		}

		req := &github.ProtectionRequest{
			EnforceAdmins:    pb.EnforceAdmins,
			AllowForcePushes: github.Ptr(pb.AllowForcePushes),
			AllowDeletions:   github.Ptr(pb.AllowDeletions),
		}
		if pb.RequirePullRequest {
			req.RequiredPullRequestReviews = &github.PullRequestReviewsEnforcementRequest{
				RequiredApprovingReviewCount: pb.RequiredApprovingCount,
			}
		}

		if _, _, err := client.Repositories.UpdateBranchProtection(ctx, owner, repo, pb.Name, req); err != nil {
			return fmt.Errorf("브랜치 보호를 적용할 수 없습니다 (%s): %w", pb.Name, err)
		}
	}
	return nil
}

// protectedBranchMatches reports whether existing already reflects pb.
func protectedBranchMatches(existing *github.Protection, pb ProtectedBranchInput) bool {
	if (existing.EnforceAdmins != nil && existing.EnforceAdmins.Enabled) != pb.EnforceAdmins {
		return false
	}
	if (existing.AllowForcePushes != nil && existing.AllowForcePushes.Enabled) != pb.AllowForcePushes {
		return false
	}
	if (existing.AllowDeletions != nil && existing.AllowDeletions.Enabled) != pb.AllowDeletions {
		return false
	}

	hasPR := existing.RequiredPullRequestReviews != nil
	if hasPR != pb.RequirePullRequest {
		return false
	}
	if pb.RequirePullRequest && existing.RequiredPullRequestReviews.RequiredApprovingReviewCount != pb.RequiredApprovingCount {
		return false
	}
	return true
}
