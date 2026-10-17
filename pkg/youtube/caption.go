// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"context"
	"io"
	"strings"

	yt "google.golang.org/api/youtube/v3"
)

// Caption is a caption track of a video.
type Caption struct {
	ID          string `json:"id"`
	Language    string `json:"language"`
	Name        string `json:"name,omitempty"`
	TrackKind   string `json:"trackKind"` // standard, asr, forced
	Status      string `json:"status"`
	IsDraft     bool   `json:"isDraft"`
	LastUpdated string `json:"lastUpdated"`
}

func toCaption(c *yt.Caption) Caption {
	out := Caption{ID: c.Id}
	if s := c.Snippet; s != nil {
		out.Language, out.Name, out.TrackKind, out.Status, out.IsDraft, out.LastUpdated =
			s.Language, s.Name, s.TrackKind, s.Status, s.IsDraft, s.LastUpdated
	}
	return out
}

// ListCaptions lists the caption tracks of a video (captions.list, 50 quota units).
func (c *Client) ListCaptions(ctx context.Context, videoID string) ([]Caption, error) {
	resp, err := c.data.Captions.List([]string{"snippet"}, videoID).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	out := make([]Caption, 0, len(resp.Items))
	for _, it := range resp.Items {
		out = append(out, toCaption(it))
	}
	return out, nil
}

// UploadCaptionInput describes a caption track upload.
type UploadCaptionInput struct {
	VideoID  string
	Language string // BCP-47, e.g. "ko"
	Name     string
	// Media is the caption file (SRT, SBV, VTT …).
	Media io.Reader
	// IsDraft uploads the track unpublished.
	IsDraft bool
}

// UploadCaption uploads a caption track (captions.insert, 400 quota units).
func (c *Client) UploadCaption(ctx context.Context, in UploadCaptionInput) (*Caption, error) {
	if in.VideoID == "" || strings.TrimSpace(in.Language) == "" || in.Media == nil {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "video ID, language and media are required"}
	}
	resp, err := c.data.Captions.Insert([]string{"snippet"}, &yt.Caption{
		Snippet: &yt.CaptionSnippet{VideoId: in.VideoID, Language: in.Language, Name: in.Name, IsDraft: in.IsDraft},
	}).Media(in.Media).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	cp := toCaption(resp)
	return &cp, nil
}
