// @author Seok Kyun. Choi.
// @since 2026-07-12
package github

import (
	"context"
	"fmt"
	"io"
	"net/http"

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

	if fileContent.GetEncoding() == "none" {
		// contents API는 1MB를 넘는 파일의 content를 비우고 encoding을 none으로 준다 — 원문으로 다시 받는다.
		content, err := downloadFile(ctx, client, fileContent.GetDownloadURL())
		if err != nil {
			return nil, fmt.Errorf("큰 파일을 내려받을 수 없습니다 (%s/%s %s@%s): %w", owner, repo, path, ref, err)
		}
		return &FileContent{Path: path, Ref: ref, Content: content}, nil
	}

	content, err := fileContent.GetContent()
	if err != nil {
		return nil, fmt.Errorf("파일 내용을 디코딩할 수 없습니다 (%s/%s %s@%s): %w", owner, repo, path, ref, err)
	}

	return &FileContent{Path: path, Ref: ref, Content: content}, nil
}

// downloadFile reads a file's raw bytes through its download URL. The URL
// already pins the requested ref.
func downloadFile(ctx context.Context, client *github.Client, url string) (string, error) {
	if url == "" {
		return "", fmt.Errorf("다운로드 주소가 없습니다")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Client().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
