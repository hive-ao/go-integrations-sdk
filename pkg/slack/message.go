// @author Seok Kyun. Choi.
// @since 2026-08-23
package slack

import (
	"fmt"

	"github.com/slack-go/slack"
)

// Message is a single Slack message.
type Message struct {
	Timestamp       string `json:"timestamp"`
	UserID          string `json:"user_id,omitempty"`
	Text            string `json:"text"`
	ThreadTimestamp string `json:"thread_timestamp,omitempty"`
	ReplyCount      int    `json:"reply_count,omitempty"`  // replies in the thread this message starts; 0 for non-thread messages
	LatestReply     string `json:"latest_reply,omitempty"` // ts of the newest reply
}

func newMessage(m slack.Message) Message {
	return Message{
		Timestamp:       m.Timestamp,
		UserID:          m.User,
		Text:            m.Text,
		ThreadTimestamp: m.ThreadTimestamp,
		ReplyCount:      m.ReplyCount,
		LatestReply:     m.LatestReply,
	}
}

// wrapCode fences text as a Slack code block when code is true.
func wrapCode(text string, code bool) string {
	if !code {
		return text
	}
	return fmt.Sprintf("```\n%s\n```", text)
}

// ListMessages fetches the most recent messages in a channel, newest first
// (Slack's own conversations.history ordering). limit defaults to 20.
func (c *Client) ListMessages(channelID string, limit int) ([]Message, error) {
	if limit <= 0 {
		limit = 20
	}

	resp, err := c.api.GetConversationHistory(&slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Limit:     limit,
	})
	if err != nil {
		return nil, &APIError{Op: "list messages", Err: err}
	}

	messages := make([]Message, len(resp.Messages))
	for i, m := range resp.Messages {
		messages[i] = newMessage(m)
	}
	return messages, nil
}

// ListMessagesSince fetches every message in a channel with a timestamp
// strictly after oldest (Slack's conversations.history Oldest filter is
// exclusive by default), returned oldest-first so a poller can use the last
// element's Timestamp as its next cursor. An empty oldest fetches the
// channel's entire history — the first poll of a new target. Fully
// paginated.
func (c *Client) ListMessagesSince(channelID, oldest string) ([]Message, error) {
	var messages []Message
	cursor := ""
	for {
		resp, err := c.api.GetConversationHistory(&slack.GetConversationHistoryParameters{
			ChannelID: channelID,
			Oldest:    oldest,
			Cursor:    cursor,
		})
		if err != nil {
			return nil, &APIError{Op: "list messages since", Err: err}
		}
		for _, m := range resp.Messages {
			messages = append(messages, newMessage(m))
		}
		if !resp.HasMore {
			break
		}
		cursor = resp.ResponseMetaData.NextCursor
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	return messages, nil
}

// ListThreadReplies fetches every reply in a thread. Per Slack's own API
// behavior, the first element is the thread's parent message, not a reply
// — callers that only want replies skip index 0. Fully paginated.
func (c *Client) ListThreadReplies(channelID, threadTS string) ([]Message, error) {
	var messages []Message
	cursor := ""
	for {
		page, hasMore, next, err := c.api.GetConversationReplies(&slack.GetConversationRepliesParameters{
			ChannelID: channelID,
			Timestamp: threadTS,
			Cursor:    cursor,
		})
		if err != nil {
			return nil, &APIError{Op: "list thread replies", Err: err}
		}
		for _, m := range page {
			messages = append(messages, newMessage(m))
		}
		if !hasMore || next == "" {
			break
		}
		cursor = next
	}

	return messages, nil
}

// ListMessagesOptions selects one page of ListMessagesPage.
type ListMessagesOptions struct {
	Limit  int    // page size; defaults to 20
	Oldest string // only messages after this ts (exclusive); empty for no lower bound
	Latest string // only messages before this ts (exclusive); empty for no upper bound
	Cursor string // NextCursor of the previous page; empty for the first page
}

// ListMessagesPage fetches one page of channel messages, newest first,
// optionally bounded by a ts range. nextCursor is empty on the last page.
func (c *Client) ListMessagesPage(channelID string, opts ListMessagesOptions) (messages []Message, nextCursor string, err error) {
	if opts.Limit <= 0 {
		opts.Limit = 20
	}
	resp, err := c.api.GetConversationHistory(&slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Limit:     opts.Limit,
		Oldest:    opts.Oldest,
		Latest:    opts.Latest,
		Cursor:    opts.Cursor,
	})
	if err != nil {
		return nil, "", &APIError{Op: "list messages page", Err: err}
	}
	messages = make([]Message, len(resp.Messages))
	for i, m := range resp.Messages {
		messages[i] = newMessage(m)
	}
	if resp.HasMore {
		nextCursor = resp.ResponseMetaData.NextCursor
	}
	return messages, nextCursor, nil
}

// ListThreadRepliesOptions selects which replies ListThreadRepliesLatest keeps.
type ListThreadRepliesOptions struct {
	Limit  int    // keep only the newest Limit replies; 0 keeps all
	Latest string // only replies before this ts (exclusive), to read older replies; empty for no bound
}

// ListThreadRepliesLatest fetches a thread's parent message and its newest
// opts.Limit replies (oldest-first within the result). total is the thread's
// full reply count as reported by the parent, so the caller can tell whether
// the result was cut. Slack returns replies oldest-first, so every page is
// still fetched, but only the newest replies are kept.
func (c *Client) ListThreadRepliesLatest(channelID, threadTS string, opts ListThreadRepliesOptions) (parent Message, replies []Message, total int, err error) {
	cursor := ""
	foundParent := false
	for {
		page, hasMore, next, err := c.api.GetConversationReplies(&slack.GetConversationRepliesParameters{
			ChannelID: channelID,
			Timestamp: threadTS,
			Latest:    opts.Latest,
			Cursor:    cursor,
		})
		if err != nil {
			return Message{}, nil, 0, &APIError{Op: "list thread replies latest", Err: err}
		}
		for _, m := range page {
			msg := newMessage(m)
			if !foundParent && msg.Timestamp == threadTS {
				parent, foundParent = msg, true
				continue
			}
			replies = append(replies, msg)
			if opts.Limit > 0 && len(replies) > opts.Limit {
				replies = replies[1:]
			}
		}
		if !hasMore || next == "" {
			break
		}
		cursor = next
	}
	return parent, replies, parent.ReplyCount, nil
}

// PostMessage sends text to a channel, returning the new message's
// timestamp (its ID for later Reply/Update calls). When code is true, text
// is sent as a fenced code block.
func (c *Client) PostMessage(channelID, text string, code bool) (string, error) {
	_, ts, err := c.api.PostMessage(channelID, slack.MsgOptionText(wrapCode(text, code), false))
	if err != nil {
		return "", &APIError{Op: "post message", Err: err}
	}
	return ts, nil
}

// PostReply sends text as a threaded reply to threadTS in channelID,
// returning the new message's timestamp.
func (c *Client) PostReply(channelID, threadTS, text string, code bool) (string, error) {
	_, ts, err := c.api.PostMessage(channelID,
		slack.MsgOptionText(wrapCode(text, code), false),
		slack.MsgOptionTS(threadTS),
	)
	if err != nil {
		return "", &APIError{Op: "post reply", Err: err}
	}
	return ts, nil
}

// UpdateMessage replaces the text of an existing message.
func (c *Client) UpdateMessage(channelID, timestamp, text string) error {
	_, _, _, err := c.api.UpdateMessage(channelID, timestamp, slack.MsgOptionText(text, false))
	if err != nil {
		return &APIError{Op: "update message", Err: err}
	}
	return nil
}

// PostDM opens (or resumes) a direct message conversation with userID and
// sends text, returning the new message's timestamp.
func (c *Client) PostDM(userID, text string, code bool) (string, error) {
	ch, _, _, err := c.api.OpenConversation(&slack.OpenConversationParameters{Users: []string{userID}})
	if err != nil {
		return "", &APIError{Op: "post dm", Err: err}
	}
	return c.PostMessage(ch.ID, text, code)
}
