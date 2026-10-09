// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"google.golang.org/api/googleapi"
	yt "google.golang.org/api/youtube/v3"
)

// Privacy values accepted for videos and playlists.
const (
	PrivacyPrivate  = "private"
	PrivacyUnlisted = "unlisted"
	PrivacyPublic   = "public"
)

// descriptionLimit is the length list results cut descriptions to.
const descriptionLimit = 200

// Video is a video with its metadata and statistics.
type Video struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Tags         []string `json:"tags,omitempty"`
	CategoryID   string   `json:"categoryId,omitempty"`
	ChannelID    string   `json:"channelId"`
	ChannelTitle string   `json:"channelTitle"`
	PublishedAt  string   `json:"publishedAt"`
	Privacy      string   `json:"privacy"`
	// PublishAt is the scheduled publish time of a private video, if any.
	PublishAt    string `json:"publishAt,omitempty"`
	Duration     string `json:"duration,omitempty"` // ISO 8601, e.g. PT4M13S
	ViewCount    uint64 `json:"viewCount"`
	LikeCount    uint64 `json:"likeCount"`
	CommentCount uint64 `json:"commentCount"`
}

func toVideo(v *yt.Video) Video {
	out := Video{ID: v.Id}
	if s := v.Snippet; s != nil {
		out.Title, out.Description, out.Tags, out.CategoryID = s.Title, s.Description, s.Tags, s.CategoryId
		out.ChannelID, out.ChannelTitle, out.PublishedAt = s.ChannelId, s.ChannelTitle, s.PublishedAt
	}
	if s := v.Status; s != nil {
		out.Privacy, out.PublishAt = s.PrivacyStatus, s.PublishAt
	}
	if s := v.Statistics; s != nil {
		out.ViewCount, out.LikeCount, out.CommentCount = s.ViewCount, s.LikeCount, s.CommentCount
	}
	if v.ContentDetails != nil {
		out.Duration = v.ContentDetails.Duration
	}
	return out
}

var videoParts = []string{"snippet", "status", "statistics", "contentDetails"}

// GetVideo returns one video with its full description (videos.list, 1 unit).
func (c *Client) GetVideo(ctx context.Context, id string) (*Video, error) {
	resp, err := c.data.Videos.List(videoParts).Id(id).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	if len(resp.Items) == 0 {
		return nil, &APIError{StatusCode: 404, Reason: "videoNotFound", Message: fmt.Sprintf("video %q not found", id)}
	}
	v := toVideo(resp.Items[0])
	return &v, nil
}

// VideosOptions selects ListVideos.
type VideosOptions struct {
	// PlaylistID lists that playlist's videos. Empty lists the authorized
	// user's own uploads.
	PlaylistID string
	// Limit defaults to 25, max 200.
	Limit int
}

// ListVideos lists videos newest first, with descriptions cut to 200
// characters. Own uploads cost about 1 + n/50 quota units per 50 videos.
func (c *Client) ListVideos(ctx context.Context, opts VideosOptions) ([]Video, error) {
	limit := clampLimit(opts.Limit, 25, 200)
	playlist := opts.PlaylistID
	if playlist == "" {
		ch, err := c.GetChannel(ctx, "")
		if err != nil {
			return nil, err
		}
		playlist = ch.UploadsPlaylistID
	}
	ids, err := c.playlistVideoIDs(ctx, playlist, limit)
	if err != nil {
		return nil, err
	}
	out := []Video{}
	for start := 0; start < len(ids); start += 50 {
		end := min(start+50, len(ids))
		resp, err := c.data.Videos.List(videoParts).Id(strings.Join(ids[start:end], ",")).MaxResults(50).Context(ctx).Do()
		if err != nil {
			return nil, wrapErr(err)
		}
		byID := map[string]*yt.Video{}
		for _, v := range resp.Items {
			byID[v.Id] = v
		}
		for _, id := range ids[start:end] { // keep playlist order
			if v, ok := byID[id]; ok {
				vv := toVideo(v)
				vv.Description = truncate(vv.Description, descriptionLimit)
				out = append(out, vv)
			}
		}
	}
	return out, nil
}

// UploadInput describes a video upload.
type UploadInput struct {
	// Media is the video file content. It is sent with a resumable upload.
	Media io.Reader
	Title string
	// Description and Tags are optional.
	Description string
	Tags        []string
	// Privacy defaults to private. public must be requested explicitly.
	Privacy string
	// CategoryID defaults to "22" (People & Blogs).
	CategoryID string
	// PublishAt schedules publication; it requires (and forces) private.
	PublishAt time.Time
	// Progress, when set, is called with bytes sent so far and the total size
	// (0 when unknown) after each chunk of a resumable upload. Media smaller
	// than one chunk goes out in a single request without callbacks.
	Progress func(sent, total int64)
}

// validPrivacy reports whether p is one of the three privacy values.
func validPrivacy(p string) bool {
	return p == PrivacyPrivate || p == PrivacyUnlisted || p == PrivacyPublic
}

// UploadVideo uploads a video (videos.insert, resumable, about 1,600 quota
// units). The video is private unless in.Privacy says otherwise.
func (c *Client) UploadVideo(ctx context.Context, in UploadInput) (*Video, error) {
	if in.Media == nil || strings.TrimSpace(in.Title) == "" {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "media and title are required"}
	}
	privacy := in.Privacy
	if privacy == "" {
		privacy = PrivacyPrivate
	}
	if !validPrivacy(privacy) {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: fmt.Sprintf("privacy %q must be private, unlisted or public", privacy)}
	}
	status := &yt.VideoStatus{PrivacyStatus: privacy, SelfDeclaredMadeForKids: false}
	if !in.PublishAt.IsZero() {
		if privacy != PrivacyPrivate {
			return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "a scheduled video must be private"}
		}
		status.PublishAt = in.PublishAt.UTC().Format(time.RFC3339)
	}
	cat := in.CategoryID
	if cat == "" {
		cat = "22"
	}
	video := &yt.Video{
		Snippet: &yt.VideoSnippet{Title: in.Title, Description: in.Description, Tags: in.Tags, CategoryId: cat},
		Status:  status,
	}
	call := c.data.Videos.Insert([]string{"snippet", "status"}, video).Context(ctx).
		Media(in.Media, googleapi.ChunkSize(c.chunk))
	if in.Progress != nil {
		call = call.ProgressUpdater(func(cur, total int64) { in.Progress(cur, total) })
	}
	resp, err := call.Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	v := toVideo(resp)
	return &v, nil
}

// UpdateInput holds the video fields to change; nil fields stay as they are.
type UpdateInput struct {
	Title       *string
	Description *string
	Tags        *[]string
	Privacy     *string
	// PublishAt schedules publication (forces private); nil keeps the current value.
	PublishAt *time.Time
}

// UpdateVideo changes a video's title, description, tags or privacy
// (videos.list + videos.update, about 51 quota units). It reads the current
// snippet first because videos.update replaces the whole snippet.
func (c *Client) UpdateVideo(ctx context.Context, id string, in UpdateInput) (*Video, error) {
	if in.Title == nil && in.Description == nil && in.Tags == nil && in.Privacy == nil && in.PublishAt == nil {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "nothing to update"}
	}
	if in.Privacy != nil && !validPrivacy(*in.Privacy) {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: fmt.Sprintf("privacy %q must be private, unlisted or public", *in.Privacy)}
	}
	if in.PublishAt != nil && in.Privacy != nil && *in.Privacy != PrivacyPrivate {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "a scheduled video must be private"}
	}
	resp, err := c.data.Videos.List([]string{"snippet", "status"}).Id(id).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	if len(resp.Items) == 0 {
		return nil, &APIError{StatusCode: 404, Reason: "videoNotFound", Message: fmt.Sprintf("video %q not found", id)}
	}
	cur := resp.Items[0]
	if in.Title != nil {
		cur.Snippet.Title = *in.Title
	}
	if in.Description != nil {
		cur.Snippet.Description = *in.Description
	}
	if in.Tags != nil {
		cur.Snippet.Tags = *in.Tags
	}
	if in.Privacy != nil {
		cur.Status.PrivacyStatus = *in.Privacy
	}
	if in.PublishAt != nil {
		cur.Status.PrivacyStatus = PrivacyPrivate
		cur.Status.PublishAt = in.PublishAt.UTC().Format(time.RFC3339)
	}
	upd := &yt.Video{Id: id, Snippet: cur.Snippet, Status: cur.Status}
	out, err := c.data.Videos.Update([]string{"snippet", "status"}, upd).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	v := toVideo(out)
	return &v, nil
}

// SetThumbnail uploads a custom thumbnail image (thumbnails.set, 50 quota units).
func (c *Client) SetThumbnail(ctx context.Context, videoID string, image io.Reader) error {
	_, err := c.data.Thumbnails.Set(videoID).Media(image).Context(ctx).Do()
	return wrapErr(err)
}

// SearchOptions selects Search.
type SearchOptions struct {
	Query     string
	ChannelID string
	// Type is video, channel or playlist. Empty searches all three.
	Type string
	// Limit defaults to 25, max 200.
	Limit int
}

// SearchResult is one search hit.
type SearchResult struct {
	Kind         string `json:"kind"` // video, channel or playlist
	ID           string `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description,omitempty"`
	ChannelID    string `json:"channelId"`
	ChannelTitle string `json:"channelTitle"`
	PublishedAt  string `json:"publishedAt"`
}

// Search searches YouTube (search.list, 100 quota units per page of up to 50 results).
func (c *Client) Search(ctx context.Context, opts SearchOptions) ([]SearchResult, error) {
	limit := clampLimit(opts.Limit, 25, 200)
	out := []SearchResult{}
	token := ""
	for len(out) < limit {
		call := c.data.Search.List([]string{"snippet"}).Q(opts.Query).MaxResults(int64(min(limit-len(out), 50))).Context(ctx)
		if opts.ChannelID != "" {
			call = call.ChannelId(opts.ChannelID)
		}
		if opts.Type != "" {
			call = call.Type(opts.Type)
		}
		if token != "" {
			call = call.PageToken(token)
		}
		resp, err := call.Do()
		if err != nil {
			return nil, wrapErr(err)
		}
		for _, it := range resp.Items {
			r := SearchResult{}
			if it.Id != nil {
				switch {
				case it.Id.VideoId != "":
					r.Kind, r.ID = "video", it.Id.VideoId
				case it.Id.ChannelId != "":
					r.Kind, r.ID = "channel", it.Id.ChannelId
				case it.Id.PlaylistId != "":
					r.Kind, r.ID = "playlist", it.Id.PlaylistId
				}
			}
			if s := it.Snippet; s != nil {
				r.Title, r.Description = s.Title, truncate(s.Description, descriptionLimit)
				r.ChannelID, r.ChannelTitle, r.PublishedAt = s.ChannelId, s.ChannelTitle, s.PublishedAt
			}
			out = append(out, r)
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
