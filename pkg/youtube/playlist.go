// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"context"
	"fmt"

	yt "google.golang.org/api/youtube/v3"
)

// Playlist is a playlist.
type Playlist struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Privacy     string `json:"privacy"`
	ItemCount   int64  `json:"itemCount"`
	ChannelID   string `json:"channelId"`
	PublishedAt string `json:"publishedAt"`
}

func toPlaylist(p *yt.Playlist) Playlist {
	out := Playlist{ID: p.Id}
	if s := p.Snippet; s != nil {
		out.Title, out.Description, out.ChannelID, out.PublishedAt = s.Title, s.Description, s.ChannelId, s.PublishedAt
	}
	if p.Status != nil {
		out.Privacy = p.Status.PrivacyStatus
	}
	if p.ContentDetails != nil {
		out.ItemCount = p.ContentDetails.ItemCount
	}
	return out
}

var playlistParts = []string{"snippet", "status", "contentDetails"}

// PlaylistsOptions selects ListPlaylists.
type PlaylistsOptions struct {
	// ChannelID lists that channel's playlists. Empty lists the authorized user's own.
	ChannelID string
	// Limit defaults to 25, max 200.
	Limit int
}

// ListPlaylists lists playlists (playlists.list, 1 quota unit per page).
func (c *Client) ListPlaylists(ctx context.Context, opts PlaylistsOptions) ([]Playlist, error) {
	limit := clampLimit(opts.Limit, 25, 200)
	out := []Playlist{}
	token := ""
	for len(out) < limit {
		call := c.data.Playlists.List(playlistParts).MaxResults(int64(min(limit-len(out), 50))).Context(ctx)
		if opts.ChannelID != "" {
			call = call.ChannelId(opts.ChannelID)
		} else {
			call = call.Mine(true)
		}
		if token != "" {
			call = call.PageToken(token)
		}
		resp, err := call.Do()
		if err != nil {
			return nil, wrapErr(err)
		}
		for _, p := range resp.Items {
			out = append(out, toPlaylist(p))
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

// GetPlaylist returns one playlist.
func (c *Client) GetPlaylist(ctx context.Context, id string) (*Playlist, error) {
	resp, err := c.data.Playlists.List(playlistParts).Id(id).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	if len(resp.Items) == 0 {
		return nil, &APIError{StatusCode: 404, Reason: "playlistNotFound", Message: fmt.Sprintf("playlist %q not found", id)}
	}
	p := toPlaylist(resp.Items[0])
	return &p, nil
}

// PlaylistItem is one entry of a playlist.
type PlaylistItem struct {
	ID       string `json:"id"`
	VideoID  string `json:"videoId"`
	Title    string `json:"title"`
	Position int64  `json:"position"`
}

// ListPlaylistItems lists a playlist's entries in order (playlistItems.list). Limit defaults to 25, max 200.
func (c *Client) ListPlaylistItems(ctx context.Context, playlistID string, limit int) ([]PlaylistItem, error) {
	limit = clampLimit(limit, 25, 200)
	out := []PlaylistItem{}
	token := ""
	for len(out) < limit {
		call := c.data.PlaylistItems.List([]string{"snippet", "contentDetails"}).PlaylistId(playlistID).
			MaxResults(int64(min(limit-len(out), 50))).Context(ctx)
		if token != "" {
			call = call.PageToken(token)
		}
		resp, err := call.Do()
		if err != nil {
			return nil, wrapErr(err)
		}
		for _, it := range resp.Items {
			pi := PlaylistItem{ID: it.Id}
			if it.Snippet != nil {
				pi.Title, pi.Position = it.Snippet.Title, it.Snippet.Position
				if it.Snippet.ResourceId != nil {
					pi.VideoID = it.Snippet.ResourceId.VideoId
				}
			}
			if pi.VideoID == "" && it.ContentDetails != nil {
				pi.VideoID = it.ContentDetails.VideoId
			}
			out = append(out, pi)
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

// playlistVideoIDs returns up to limit video IDs of a playlist, in order.
func (c *Client) playlistVideoIDs(ctx context.Context, playlistID string, limit int) ([]string, error) {
	items, err := c.ListPlaylistItems(ctx, playlistID, limit)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(items))
	for _, it := range items {
		if it.VideoID != "" {
			ids = append(ids, it.VideoID)
		}
	}
	return ids, nil
}

// CreatePlaylistInput describes a new playlist.
type CreatePlaylistInput struct {
	Title       string
	Description string
	// Privacy defaults to private.
	Privacy string
}

// CreatePlaylist creates a playlist (playlists.insert, 50 quota units).
func (c *Client) CreatePlaylist(ctx context.Context, in CreatePlaylistInput) (*Playlist, error) {
	if in.Title == "" {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "title is required"}
	}
	privacy := in.Privacy
	if privacy == "" {
		privacy = PrivacyPrivate
	}
	if !validPrivacy(privacy) {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: fmt.Sprintf("privacy %q must be private, unlisted or public", privacy)}
	}
	resp, err := c.data.Playlists.Insert([]string{"snippet", "status"}, &yt.Playlist{
		Snippet: &yt.PlaylistSnippet{Title: in.Title, Description: in.Description},
		Status:  &yt.PlaylistStatus{PrivacyStatus: privacy},
	}).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	p := toPlaylist(resp)
	return &p, nil
}

// UpdatePlaylistInput holds the playlist fields to change; nil fields stay as they are.
type UpdatePlaylistInput struct {
	Title       *string
	Description *string
	Privacy     *string
}

// UpdatePlaylist changes a playlist's title, description or privacy
// (playlists.list + playlists.update).
func (c *Client) UpdatePlaylist(ctx context.Context, id string, in UpdatePlaylistInput) (*Playlist, error) {
	if in.Title == nil && in.Description == nil && in.Privacy == nil {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "nothing to update"}
	}
	if in.Privacy != nil && !validPrivacy(*in.Privacy) {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: fmt.Sprintf("privacy %q must be private, unlisted or public", *in.Privacy)}
	}
	resp, err := c.data.Playlists.List([]string{"snippet", "status"}).Id(id).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	if len(resp.Items) == 0 {
		return nil, &APIError{StatusCode: 404, Reason: "playlistNotFound", Message: fmt.Sprintf("playlist %q not found", id)}
	}
	cur := resp.Items[0]
	if in.Title != nil {
		cur.Snippet.Title = *in.Title
	}
	if in.Description != nil {
		cur.Snippet.Description = *in.Description
	}
	if in.Privacy != nil {
		cur.Status.PrivacyStatus = *in.Privacy
	}
	out, err := c.data.Playlists.Update([]string{"snippet", "status"}, &yt.Playlist{Id: id, Snippet: cur.Snippet, Status: cur.Status}).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	p := toPlaylist(out)
	return &p, nil
}

// AddPlaylistItem appends a video to a playlist (playlistItems.insert, 50 quota units).
func (c *Client) AddPlaylistItem(ctx context.Context, playlistID, videoID string) (*PlaylistItem, error) {
	resp, err := c.data.PlaylistItems.Insert([]string{"snippet"}, &yt.PlaylistItem{
		Snippet: &yt.PlaylistItemSnippet{
			PlaylistId: playlistID,
			ResourceId: &yt.ResourceId{Kind: "youtube#video", VideoId: videoID},
		},
	}).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	pi := PlaylistItem{ID: resp.Id, VideoID: videoID}
	if resp.Snippet != nil {
		pi.Title, pi.Position = resp.Snippet.Title, resp.Snippet.Position
	}
	return &pi, nil
}
