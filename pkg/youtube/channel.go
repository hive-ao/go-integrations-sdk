// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"context"
	"errors"
	"fmt"

	yt "google.golang.org/api/youtube/v3"
)

// Channel is a channel summary.
type Channel struct {
	ID                string `json:"id"`
	Title             string `json:"title"`
	Description       string `json:"description,omitempty"`
	CustomURL         string `json:"customUrl,omitempty"`
	PublishedAt       string `json:"publishedAt"`
	SubscriberCount   uint64 `json:"subscriberCount"`
	HiddenSubscribers bool   `json:"hiddenSubscriberCount"`
	ViewCount         uint64 `json:"viewCount"`
	VideoCount        uint64 `json:"videoCount"`
	// UploadsPlaylistID lists every upload of the channel.
	UploadsPlaylistID string `json:"uploadsPlaylistId"`
}

func toChannel(c *yt.Channel) Channel {
	out := Channel{ID: c.Id}
	if c.Snippet != nil {
		out.Title, out.Description, out.CustomURL, out.PublishedAt = c.Snippet.Title, c.Snippet.Description, c.Snippet.CustomUrl, c.Snippet.PublishedAt
	}
	if c.Statistics != nil {
		out.SubscriberCount, out.ViewCount, out.VideoCount = c.Statistics.SubscriberCount, c.Statistics.ViewCount, c.Statistics.VideoCount
		out.HiddenSubscribers = c.Statistics.HiddenSubscriberCount
	}
	if c.ContentDetails != nil && c.ContentDetails.RelatedPlaylists != nil {
		out.UploadsPlaylistID = c.ContentDetails.RelatedPlaylists.Uploads
	}
	return out
}

// GetChannel returns a channel by ID, or the authorizing user's own channel
// when id is empty (YouTube Data channels.list, 1 quota unit).
func (c *Client) GetChannel(ctx context.Context, id string) (*Channel, error) {
	call := c.data.Channels.List([]string{"snippet", "statistics", "contentDetails"}).Context(ctx)
	if id == "" {
		call = call.Mine(true)
	} else {
		call = call.Id(id)
	}
	resp, err := call.Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	if len(resp.Items) == 0 {
		if id == "" {
			return nil, errors.New("youtube: the authorized account has no channel")
		}
		return nil, &APIError{StatusCode: 404, Reason: "channelNotFound", Message: fmt.Sprintf("channel %q not found", id)}
	}
	ch := toChannel(resp.Items[0])
	return &ch, nil
}
