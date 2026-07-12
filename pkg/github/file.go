// @author Seok Kyun. Choi.
// @since 2026-07-12
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v69/github"
)

// FileContent is the result of fetching a single repository file.
type FileContent struct {
	Path    string `json:"path"`
	Ref     string `json:"ref"`
	Content string `json:"content"`
}

// GetFileContent fetches the decoded content of a file at the given ref
// (branch name, tag, or commit SHA). ref defaults to the repository's
// default branch when empty.
func GetFileContent(ctx context.Context, client *github.Client, owner, repo, path, ref string) (*FileContent, error) {
	opt := &github.RepositoryContentGetOptions{}
	if ref != "" {
		opt.Ref = ref
	}

	fileContent, _, _, err := client.Repositories.GetContents(ctx, owner, repo, path, opt)
	if err != nil {
		return nil, fmt.Errorf("파일을 조회할 수 없습니다 (%s/%s %s@%s): %w", owner, repo, path, ref, err)
	}
	if fileContent == nil {
		return nil, fmt.Errorf("경로가 파일이 아니라 디렉터리입니다 (%s/%s %s)", owner, repo, path)
	}

	content, err := fileContent.GetContent()
	if err != nil {
		return nil, fmt.Errorf("파일 내용을 디코딩할 수 없습니다 (%s/%s %s@%s): %w", owner, repo, path, ref, err)
	}

	return &FileContent{Path: path, Ref: ref, Content: content}, nil
}
