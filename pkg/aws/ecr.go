// @author Seok Kyun. Choi.
// @since 2026-10-26
package aws

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ecr"
	ecrtypes "github.com/aws/aws-sdk-go-v2/service/ecr/types"
	"github.com/aws/smithy-go"
)

// ECRRepository is one ECR repository of the default registry.
type ECRRepository struct {
	Name          string     `json:"name"`
	URI           string     `json:"uri,omitempty"`
	ARN           string     `json:"arn,omitempty"`
	CreatedAt     *time.Time `json:"createdAt,omitempty"`
	TagMutability string     `json:"tagMutability,omitempty"` // MUTABLE, IMMUTABLE, …
	ScanOnPush    bool       `json:"scanOnPush"`
	Found         bool       `json:"found"` // false only for a name GetECRRepositories could not find; then only Name is set
}

// ECRImage is one image of a repository. Tags is empty for an untagged image.
type ECRImage struct {
	Digest       string     `json:"digest"`
	Tags         []string   `json:"tags"`
	PushedAt     *time.Time `json:"pushedAt,omitempty"`
	SizeBytes    int64      `json:"sizeBytes"`
	MediaType    string     `json:"mediaType,omitempty"`
	LastPulledAt *time.Time `json:"lastPulledAt,omitempty"`
}

// ECRRepositoryPolicy is the resource policy of one repository. Text is the
// policy JSON exactly as ECR returned it. Found is false when the repository
// has no policy; then only Repository and the requested RegistryID are set.
type ECRRepositoryPolicy struct {
	Repository string `json:"repository"`
	RegistryID string `json:"registryId,omitempty"`
	Text       string `json:"text,omitempty"`
	Found      bool   `json:"found"`
}

// IsNotFound reports whether err is ECR's RepositoryNotFoundException or
// ImageNotFoundException, or a ResourceNotFoundException (Secrets Manager,
// CloudWatch Logs and others).
func IsNotFound(err error) bool {
	var ae smithy.APIError
	if !errors.As(err, &ae) {
		return false
	}
	switch ae.ErrorCode() {
	case "RepositoryNotFoundException", "ImageNotFoundException", "ResourceNotFoundException":
		return true
	}
	return false
}

func toECRRepository(r ecrtypes.Repository) ECRRepository {
	out := ECRRepository{
		Name: str(r.RepositoryName), URI: str(r.RepositoryUri), ARN: str(r.RepositoryArn),
		CreatedAt: r.CreatedAt, TagMutability: string(r.ImageTagMutability), Found: true,
	}
	if r.ImageScanningConfiguration != nil {
		out.ScanOnPush = r.ImageScanningConfiguration.ScanOnPush
	}
	return out
}

// ListECRRepositories lists the repositories of the default registry by name
// (ECR DescribeRepositories without names). Limit defaults to 100, max 1000.
// A credential limited to specific repository ARNs is denied here; IsAuth
// reports it, and GetECRRepositories is the call to use.
func (c *Client) ListECRRepositories(ctx context.Context, limit int) ([]ECRRepository, error) {
	limit = clampLimit(limit, 100, 1000)
	out := []ECRRepository{}
	in := &ecr.DescribeRepositoriesInput{}
	for {
		resp, err := c.ecr.DescribeRepositories(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("ecr DescribeRepositories: %w", err)
		}
		for _, r := range resp.Repositories {
			out = append(out, toECRRepository(r))
		}
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		in.NextToken = resp.NextToken
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// GetECRRepositories looks the named repositories up one DescribeRepositories
// call at a time, in the order given. A missing repository is not an error:
// its entry has Found false. Any other failure, access denied included,
// is returned.
func (c *Client) GetECRRepositories(ctx context.Context, names []string) ([]ECRRepository, error) {
	out := make([]ECRRepository, 0, len(names))
	for _, name := range names {
		resp, err := c.ecr.DescribeRepositories(ctx, &ecr.DescribeRepositoriesInput{RepositoryNames: []string{name}})
		if err != nil {
			if IsNotFound(err) {
				out = append(out, ECRRepository{Name: name})
				continue
			}
			return nil, fmt.Errorf("ecr DescribeRepositories %s: %w", name, err)
		}
		if len(resp.Repositories) == 0 {
			out = append(out, ECRRepository{Name: name})
			continue
		}
		out = append(out, toECRRepository(resp.Repositories[0]))
	}
	return out, nil
}

// ListECRImages lists the images of a repository, most recently pushed first
// (ECR DescribeImages). A non-empty tag restricts it to that tag; a tag that
// does not exist yields an empty result. A missing repository is an error
// for which IsNotFound is true. Limit defaults to 20, max 1000. All images
// are read before sorting, because DescribeImages has no defined order.
func (c *Client) ListECRImages(ctx context.Context, repo, tag string, limit int) ([]ECRImage, error) {
	limit = clampLimit(limit, 20, 1000)
	in := &ecr.DescribeImagesInput{RepositoryName: &repo}
	if tag != "" {
		in.ImageIds = []ecrtypes.ImageIdentifier{{ImageTag: &tag}}
	}
	out := []ECRImage{}
	for {
		resp, err := c.ecr.DescribeImages(ctx, in)
		if err != nil {
			if tag != "" && isImageNotFound(err) {
				return out, nil
			}
			return nil, fmt.Errorf("ecr DescribeImages %s: %w", repo, err)
		}
		for _, d := range resp.ImageDetails {
			img := ECRImage{
				Digest: str(d.ImageDigest), Tags: append([]string{}, d.ImageTags...), PushedAt: d.ImagePushedAt,
				MediaType: str(d.ArtifactMediaType), LastPulledAt: d.LastRecordedPullTime,
			}
			if d.ImageSizeInBytes != nil {
				img.SizeBytes = *d.ImageSizeInBytes
			}
			out = append(out, img)
		}
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		in.NextToken = resp.NextToken
	}
	sort.SliceStable(out, func(i, j int) bool { return pushedAt(out[i]).After(pushedAt(out[j])) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// GetECRRepositoryPolicy reads the resource policy of one repository (ECR
// GetRepositoryPolicy). An empty registryID means the default registry (the
// credential's account). A repository without a policy is not an error: Found
// is false. A missing repository is an error for which IsNotFound is true.
func (c *Client) GetECRRepositoryPolicy(ctx context.Context, repo, registryID string) (ECRRepositoryPolicy, error) {
	in := &ecr.GetRepositoryPolicyInput{RepositoryName: &repo}
	if registryID != "" {
		in.RegistryId = &registryID
	}
	resp, err := c.ecr.GetRepositoryPolicy(ctx, in)
	if err != nil {
		if isPolicyNotFound(err) {
			return ECRRepositoryPolicy{Repository: repo, RegistryID: registryID}, nil
		}
		return ECRRepositoryPolicy{}, fmt.Errorf("ecr GetRepositoryPolicy %s: %w", repo, err)
	}
	return ECRRepositoryPolicy{
		Repository: repo, RegistryID: str(resp.RegistryId), Text: str(resp.PolicyText), Found: true,
	}, nil
}

func isPolicyNotFound(err error) bool {
	var ae smithy.APIError
	return errors.As(err, &ae) && ae.ErrorCode() == "RepositoryPolicyNotFoundException"
}

func isImageNotFound(err error) bool {
	var ae smithy.APIError
	return errors.As(err, &ae) && ae.ErrorCode() == "ImageNotFoundException"
}

// pushedAt is the push time, zero when unknown.
func pushedAt(i ECRImage) time.Time {
	if i.PushedAt == nil {
		return time.Time{}
	}
	return *i.PushedAt
}
