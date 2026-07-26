// @author Seok Kyun. Choi.
// @since 2026-07-09
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// FileContent is the result of fetching a single repository file.
type FileContent struct {
	Path    string `json:"path"`
	Ref     string `json:"ref"`
	Content string `json:"content"`
}

// GetFileContent fetches the raw content of a file at the given ref
// (branch name, tag, or commit SHA). ref defaults to the project's default
// branch when empty.
func GetFileContent(client *gitlab.Client, projectPath, filePath, ref string) (*FileContent, error) {
	opt := &gitlab.GetRawFileOptions{}
	if ref != "" {
		opt.Ref = gitlab.Ptr(ref)
	}

	raw, _, err := client.RepositoryFiles.GetRawFile(projectPath, filePath, opt)
	if err != nil {
		return nil, fmt.Errorf("파일을 조회할 수 없습니다 (%s %s@%s): %w", projectPath, filePath, ref, err)
	}

	return &FileContent{
		Path:    filePath,
		Ref:     ref,
		Content: string(raw),
	}, nil
}

// ListRepositoryTreeInput filters a directory listing of a project's
// repository.
type ListRepositoryTreeInput struct {
	ProjectPath string
	Path        string // subdirectory to list; empty lists the repository root
	Ref         string // branch, tag, or commit SHA; defaults to the default branch
	Recursive   bool
	Page        int
	PerPage     int
}

// ListRepositoryTree lists the files and directories at in.Path (or the
// repository root, if empty).
func ListRepositoryTree(client *gitlab.Client, in ListRepositoryTreeInput) ([]*gitlab.TreeNode, *gitlab.Response, error) {
	opt := &gitlab.ListTreeOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.Path != "" {
		opt.Path = gitlab.Ptr(in.Path)
	}
	if in.Ref != "" {
		opt.Ref = gitlab.Ptr(in.Ref)
	}
	if in.Recursive {
		opt.Recursive = gitlab.Ptr(true)
	}

	nodes, resp, err := client.Repositories.ListTree(in.ProjectPath, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("저장소 트리를 조회할 수 없습니다 (%s %s): %w", in.ProjectPath, in.Path, err)
	}
	return nodes, resp, nil
}
