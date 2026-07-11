// @author Seok Kyun. Choi.
// @since 2026-07-11
package gitlab

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ListIssueCommentsInput filters the comments (notes) of a single issue.
type ListIssueCommentsInput struct {
	ProjectPath   string
	IssueIID      int
	IncludeSystem bool
	Page          int
	PerPage       int
}

// ListIssueComments lists the comments of an issue. System notes (e.g.
// "changed the milestone") are excluded unless in.IncludeSystem is true —
// the GitLab Notes API has no server-side filter for this, so it is applied
// client-side. The returned *gitlab.Response carries pagination metadata.
func ListIssueComments(client *gitlab.Client, in ListIssueCommentsInput) ([]*gitlab.Note, *gitlab.Response, error) {
	opt := &gitlab.ListIssueNotesOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}

	notes, resp, err := client.Notes.ListIssueNotes(in.ProjectPath, in.IssueIID, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("댓글 목록을 조회할 수 없습니다 (%s #%d): %w", in.ProjectPath, in.IssueIID, err)
	}

	if in.IncludeSystem {
		return notes, resp, nil
	}

	filtered := notes[:0]
	for _, n := range notes {
		if !n.System {
			filtered = append(filtered, n)
		}
	}
	return filtered, resp, nil
}

// GetIssueComment fetches a single comment by note ID.
func GetIssueComment(client *gitlab.Client, projectPath string, iid, noteID int) (*gitlab.Note, error) {
	note, _, err := client.Notes.GetIssueNote(projectPath, iid, noteID)
	if err != nil {
		return nil, fmt.Errorf("댓글을 조회할 수 없습니다 (%s #%d, note %d): %w", projectPath, iid, noteID, err)
	}
	return note, nil
}

// CreateIssueComment posts a new comment on an issue.
func CreateIssueComment(client *gitlab.Client, projectPath string, iid int, body string) (*gitlab.Note, error) {
	opt := &gitlab.CreateIssueNoteOptions{Body: gitlab.Ptr(body)}

	note, _, err := client.Notes.CreateIssueNote(projectPath, iid, opt)
	if err != nil {
		return nil, fmt.Errorf("댓글을 작성할 수 없습니다 (%s #%d): %w", projectPath, iid, err)
	}
	return note, nil
}

// UpdateIssueComment changes the body of an existing comment.
func UpdateIssueComment(client *gitlab.Client, projectPath string, iid, noteID int, body string) (*gitlab.Note, error) {
	opt := &gitlab.UpdateIssueNoteOptions{Body: gitlab.Ptr(body)}

	note, _, err := client.Notes.UpdateIssueNote(projectPath, iid, noteID, opt)
	if err != nil {
		return nil, fmt.Errorf("댓글을 수정할 수 없습니다 (%s #%d, note %d): %w", projectPath, iid, noteID, err)
	}
	return note, nil
}
