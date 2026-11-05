// @author Seok Kyun. Choi.
// @since 2026-08-23
package slack

import (
	"errors"
	"fmt"
	"strings"

	"github.com/slack-go/slack"
)

// ErrChannelNotFound is returned (wrapped) by FindChannelByName when no
// visible channel has the given name.
var ErrChannelNotFound = errors.New("channel not found")

// Channel is a Slack channel (public, private, or group).
type Channel struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	IsPrivate  bool   `json:"is_private"`
	IsArchived bool   `json:"is_archived"`
	NumMembers int    `json:"num_members"`
	Topic      string `json:"topic,omitempty"`
	Purpose    string `json:"purpose,omitempty"`
}

func newChannel(ch slack.Channel) Channel {
	return Channel{
		ID:         ch.ID,
		Name:       ch.Name,
		IsPrivate:  ch.IsPrivate,
		IsArchived: ch.IsArchived,
		NumMembers: ch.NumMembers,
		Topic:      ch.Topic.Value,
		Purpose:    ch.Purpose.Value,
	}
}

// ListChannels lists every channel visible to the bot, of the given types
// (e.g. "public_channel", "private_channel"; both when types is empty).
// Fully paginated — a very large workspace will make multiple API calls.
func (c *Client) ListChannels(types []string) ([]Channel, error) {
	if len(types) == 0 {
		types = []string{"public_channel", "private_channel"}
	}

	var channels []Channel
	cursor := ""
	for {
		page, next, err := c.api.GetConversations(&slack.GetConversationsParameters{
			Types:  types,
			Cursor: cursor,
			Limit:  200,
		})
		if err != nil {
			return nil, &APIError{Op: "list channels", Err: err}
		}
		for _, ch := range page {
			channels = append(channels, newChannel(ch))
		}
		if next == "" {
			break
		}
		cursor = next
	}

	return channels, nil
}

// GetChannel fetches a single channel by ID.
func (c *Client) GetChannel(id string) (*Channel, error) {
	ch, err := c.api.GetConversationInfo(&slack.GetConversationInfoInput{ChannelID: id})
	if err != nil {
		return nil, &APIError{Op: "get channel", Err: err}
	}
	result := newChannel(*ch)
	return &result, nil
}

// ListChannelMembers lists the user IDs of every member of a channel. Fully
// paginated.
func (c *Client) ListChannelMembers(id string) ([]string, error) {
	var members []string
	cursor := ""
	for {
		page, next, err := c.api.GetUsersInConversation(&slack.GetUsersInConversationParameters{
			ChannelID: id,
			Cursor:    cursor,
			Limit:     200,
		})
		if err != nil {
			return nil, &APIError{Op: "list channel members", Err: err}
		}
		members = append(members, page...)
		if next == "" {
			break
		}
		cursor = next
	}

	return members, nil
}

// FindChannelByName returns the visible channel whose name exactly equals
// name (a leading "#" is ignored). It lists every channel, so prefer an ID
// when one is known. The error wraps ErrChannelNotFound when nothing matches.
func (c *Client) FindChannelByName(name string) (*Channel, error) {
	name = strings.TrimPrefix(strings.TrimSpace(name), "#")
	channels, err := c.ListChannels(nil)
	if err != nil {
		return nil, err
	}
	for i := range channels {
		if channels[i].Name == name {
			return &channels[i], nil
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrChannelNotFound, name)
}
