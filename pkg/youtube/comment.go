// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"context"
	"strings"

	yt "google.golang.org/api/youtube/v3"
)

// Comment is a top-level comment of a video.
type Comment struct {
	// ID is the top-level comment ID — the parent for ReplyToComment.
	ID          string `json:"id"`
	ThreadID    string `json:"threadId"`
	Author      string `json:"author"`
	Text        string `json:"text"`
	LikeCount   int64  `json:"likeCount"`
	ReplyCount  int64  `json:"replyCount"`
	PublishedAt string `json:"publishedAt"`
}

// ListComments lists a video's top-level comments, newest first
// (commentThreads.list, 1 quota unit per page). Limit defaults to 25, max 200.
func (c *Client) ListComments(ctx context.Context, videoID string, limit int) ([]Comment, error) {
	limit = clampLimit(limit, 25, 200)
	out := []Comment{}
	token := ""
	for len(out) < limit {
		call := c.data.CommentThreads.List([]string{"snippet"}).VideoId(videoID).Order("time").
			TextFormat("plainText").MaxResults(int64(min(limit-len(out), 100))).Context(ctx)
		if token != "" {
			call = call.PageToken(token)
		}
		resp, err := call.Do()
		if err != nil {
			return nil, wrapErr(err)
		}
		for _, th := range resp.Items {
			if th.Snippet == nil || th.Snippet.TopLevelComment == nil {
				continue
			}
			cm := Comment{ID: th.Snippet.TopLevelComment.Id, ThreadID: th.Id, ReplyCount: th.Snippet.TotalReplyCount}
			if s := th.Snippet.TopLevelComment.Snippet; s != nil {
				cm.Author, cm.Text, cm.LikeCount, cm.PublishedAt = s.AuthorDisplayName, s.TextDisplay, s.LikeCount, s.PublishedAt
			}
			out = append(out, cm)
		}
		token = resp.NextPageToken
		if token == "" || len(resp.Items) == 0 {
			break
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// Reply is a posted reply.
type Reply struct {
	ID          string `json:"id"`
	ParentID    string `json:"parentId"`
	Text        string `json:"text"`
	PublishedAt string `json:"publishedAt"`
}

// ReplyToComment posts a reply to a top-level comment (comments.insert, 50 quota units).
func (c *Client) ReplyToComment(ctx context.Context, parentID, text string) (*Reply, error) {
	if strings.TrimSpace(parentID) == "" || strings.TrimSpace(text) == "" {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "parent comment ID and text are required"}
	}
	resp, err := c.data.Comments.Insert([]string{"snippet"}, &yt.Comment{
		Snippet: &yt.CommentSnippet{ParentId: parentID, TextOriginal: text},
	}).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	r := &Reply{ID: resp.Id, ParentID: parentID, Text: text}
	if resp.Snippet != nil {
		r.PublishedAt = resp.Snippet.PublishedAt
	}
	return r, nil
}
