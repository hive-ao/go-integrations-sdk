// @author Seok Kyun. Choi.
// @since 2026-07-09
package dooray

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// flexID unmarshals a JSON value into a string regardless of whether Dooray
// sent it quoted or as a bare number. The messenger send endpoints return
// result.id as a JSON number while most other Dooray endpoints quote the
// same kind of snowflake-style id as a string.
type flexID string

// UnmarshalJSON implements json.Unmarshaler for flexID.
func (f *flexID) UnmarshalJSON(data []byte) error {
	*f = flexID(strings.Trim(string(data), `"`))
	return nil
}

// MessengerChannel represents one channel entry from ListMessengerChannels.
type MessengerChannel struct {
	ID           string
	Title        string
	Type         string // direct | private | me | bot
	Status       string
	Participants []string // organizationMemberId of each participant
}

// ListMessengerChannels lists the channels the token owner belongs to.
// Dooray does not paginate this endpoint — it always returns the full list.
func (c *Client) ListMessengerChannels() ([]MessengerChannel, error) {
	u := c.host + "/messenger/v1/channels"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("list messenger channels: %w", err)
	}
	var resp struct {
		Result []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			Type  string `json:"type"`
			Users struct {
				Participants []struct {
					Member struct {
						OrganizationMemberID string `json:"organizationMemberId"`
					} `json:"member"`
				} `json:"participants"`
			} `json:"users"`
			Status string `json:"status"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse messenger channels: %w", err)
	}
	channels := make([]MessengerChannel, len(resp.Result))
	for i, r := range resp.Result {
		participants := make([]string, len(r.Users.Participants))
		for j, p := range r.Users.Participants {
			participants[j] = p.Member.OrganizationMemberID
		}
		channels[i] = MessengerChannel{ID: r.ID, Title: r.Title, Type: r.Type, Status: r.Status, Participants: participants}
	}
	return channels, nil
}

// SendChannelMessage sends a text message to a channel (or thread channel)
// and returns the created message's log ID. Paced according to
// SetSendPacing so bursts don't get flagged as spam by the messenger platform.
func (c *Client) SendChannelMessage(channelID, text string) (string, error) {
	c.paceChannelSend()
	payload := map[string]any{"text": text}
	data, err := c.postJSON(c.host+"/messenger/v1/channels/"+channelID+"/logs", payload)
	if err != nil {
		return "", fmt.Errorf("send channel message: %w", err)
	}
	var resp struct {
		Result struct {
			ID flexID `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse send channel message response: %w", err)
	}
	return string(resp.Result.ID), nil
}

// SendDirectMessage sends a 1:1 direct message to the given organization
// member and returns the created message's log ID.
func (c *Client) SendDirectMessage(organizationMemberID, text string) (string, error) {
	payload := map[string]any{
		"text":                 text,
		"organizationMemberId": organizationMemberID,
	}
	data, err := c.postJSON(c.host+"/messenger/v1/channels/direct-send", payload)
	if err != nil {
		return "", fmt.Errorf("send direct message: %w", err)
	}
	var resp struct {
		Result struct {
			ID flexID `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse send direct message response: %w", err)
	}
	return string(resp.Result.ID), nil
}

// maxMessengerLogsSize is the largest page the messenger logs endpoint
// returns; it silently truncates a larger size to this value.
const maxMessengerLogsSize = 1000

// mentionedMemberRE matches a member mention token inside a message text:
// [@name](dooray://<tenant-id>/members/<organization-member-id> "member").
// Channel mentions (dooray://<tenant-id>/channels/<id>) do not match.
var mentionedMemberRE = regexp.MustCompile(`\]\(dooray://[0-9]+/members/([0-9]+)[\s)]`)

// MessengerAttachmentField is one title/value row of a MessengerAttachment.
type MessengerAttachmentField struct {
	Title string
	Value string
}

// MessengerAttachment is a card attached to a message (bot and webhook
// messages carry their detail here; Text holds only a one-line summary).
type MessengerAttachment struct {
	Title     string
	TitleLink string
	Text      string
	Fields    []MessengerAttachmentField
}

// MessengerMessage is one message entry from ListChannelMessages.
type MessengerMessage struct {
	ID   string
	Seq  int64  // per-channel sequence number; grows with each new message
	Type string // NORMAL | REPLY | FILE | FORWARD | STICKER | SYSTEM | WEBHOOK
	// Flags is NORMAL, or MODIFIED once the sender has edited the message.
	Flags string
	// SenderType and SenderMemberID are empty for SYSTEM messages.
	SenderType     string // "member"
	SenderMemberID string // organizationMemberId of the sender
	SentAt         string // RFC 3339, e.g. 2026-12-11T10:00:00+09:00
	Text           string
	// MentionedMemberIDs lists, in order of first appearance, the
	// organizationMemberId of each member mentioned in Text. Dooray has no
	// separate field for mentions, so this is read from the mention tokens in
	// Text. Channel mentions are not included.
	MentionedMemberIDs []string
	// ThreadChannelID is set when the message has a thread; pass it to
	// ListChannelMessages as the channelID to read the thread's messages.
	ThreadChannelID  string
	ThreadTotalCount int
	// OriginalLogID is the ID of the replied-to (REPLY) or forwarded (FORWARD)
	// message when the response carries it.
	OriginalLogID string
	// FileName is the attached file's name for FILE messages.
	FileName    string
	Attachments []MessengerAttachment
}

// MessengerMessagePage is a list of messages returned by ListChannelMessages
// (one page) and ListChannelMessagesSince (up to its limit).
type MessengerMessagePage struct {
	Messages []MessengerMessage
	// HasMore means different things per function.
	//
	// ListChannelMessages: more messages exist in the direction of the
	// request — older ones for the default and BeforeID, newer ones for AfterID.
	//
	// ListChannelMessagesSince: more messages sent at or after since exist
	// beyond the limit, older than Messages[0]. It is false when exactly limit
	// messages qualify.
	HasMore bool
}

// ListChannelMessagesOptions selects the page ListChannelMessages returns.
// BeforeID and AfterID are mutually exclusive.
type ListChannelMessagesOptions struct {
	// Size is the maximum number of messages. 0 or less means the server
	// default (50); the server caps it at 1000.
	Size int
	// BeforeID returns only messages older than this message, newest first.
	// Leave BeforeID and AfterID empty for the newest messages, newest first.
	BeforeID string
	// AfterID returns only messages newer than this message, oldest first.
	AfterID string
}

// ListChannelMessages reads messages of a channel or thread channel the token
// owner can see. The messages come in the server's order: newest first,
// except with AfterID, where they are oldest first. Neither ID is included in
// its own result. The endpoint has no time filter — to read by time use
// ListChannelMessagesSince.
//
// The endpoint is not in Dooray's published API documentation.
func (c *Client) ListChannelMessages(channelID string, opts ListChannelMessagesOptions) (MessengerMessagePage, error) {
	if channelID == "" {
		return MessengerMessagePage{}, errors.New("list channel messages: channelID is required")
	}
	if opts.BeforeID != "" && opts.AfterID != "" {
		return MessengerMessagePage{}, errors.New("list channel messages: BeforeID and AfterID are mutually exclusive")
	}
	q := url.Values{}
	if opts.Size > 0 {
		q.Set("size", strconv.Itoa(opts.Size))
	}
	switch {
	case opts.BeforeID != "":
		q.Set("logId", opts.BeforeID)
	case opts.AfterID != "":
		q.Set("logId", opts.AfterID)
		q.Set("direction", "next")
	}
	u := c.host + "/messenger/v1/channels/" + url.PathEscape(channelID) + "/logs"
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	body, err := c.get(u)
	if err != nil {
		return MessengerMessagePage{}, fmt.Errorf("list channel messages: %w", err)
	}
	var resp struct {
		Header struct {
			IsSuccessful  *bool  `json:"isSuccessful"`
			ResultCode    int    `json:"resultCode"`
			ResultMessage string `json:"resultMessage"`
		} `json:"header"`
		HasMore bool `json:"hasMore"`
		Result  []struct {
			ID     string `json:"id"`
			Seq    int64  `json:"seq"`
			Type   string `json:"type"`
			Flags  string `json:"flags"`
			Sender struct {
				Type   string `json:"type"`
				Member struct {
					OrganizationMemberID string `json:"organizationMemberId"`
				} `json:"member"`
			} `json:"sender"`
			SentAt string `json:"sentAt"`
			Text   string `json:"text"`
			Thread *struct {
				ChannelID  flexID `json:"channelId"`
				TotalCount flexID `json:"totalCount"`
			} `json:"thread"`
			OriginalLog *struct {
				ID flexID `json:"id"`
			} `json:"originalLog"`
			File *struct {
				FileName string `json:"fileName"`
			} `json:"file"`
			Attachments []struct {
				Title     string `json:"title"`
				TitleLink string `json:"titleLink"`
				Text      string `json:"text"`
				Fields    []struct {
					Title string `json:"title"`
					Value string `json:"value"`
				} `json:"fields"`
			} `json:"attachments"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return MessengerMessagePage{}, fmt.Errorf("parse channel messages: %w", err)
	}
	// Dooray reports some failures (an unknown BeforeID/AfterID) as HTTP 200
	// with header.isSuccessful=false.
	if resp.Header.IsSuccessful != nil && !*resp.Header.IsSuccessful {
		return MessengerMessagePage{}, fmt.Errorf("list channel messages: %w", &APIError{
			Method: "GET", URL: u, StatusCode: 200,
			ResultCode: resp.Header.ResultCode, ResultMessage: resp.Header.ResultMessage, Body: body,
		})
	}
	page := MessengerMessagePage{Messages: make([]MessengerMessage, len(resp.Result)), HasMore: resp.HasMore}
	for i, r := range resp.Result {
		m := MessengerMessage{
			ID: r.ID, Seq: r.Seq, Type: r.Type, Flags: r.Flags,
			SenderType: r.Sender.Type, SenderMemberID: r.Sender.Member.OrganizationMemberID,
			SentAt: r.SentAt, Text: r.Text,
			MentionedMemberIDs: mentionedMemberIDs(r.Text),
		}
		if r.Thread != nil {
			m.ThreadChannelID = string(r.Thread.ChannelID)
			m.ThreadTotalCount, _ = strconv.Atoi(string(r.Thread.TotalCount))
		}
		if r.OriginalLog != nil {
			m.OriginalLogID = string(r.OriginalLog.ID)
		}
		if r.File != nil {
			m.FileName = r.File.FileName
		}
		for _, a := range r.Attachments {
			att := MessengerAttachment{Title: a.Title, TitleLink: a.TitleLink, Text: a.Text}
			for _, f := range a.Fields {
				att.Fields = append(att.Fields, MessengerAttachmentField{Title: f.Title, Value: f.Value})
			}
			m.Attachments = append(m.Attachments, att)
		}
		page.Messages[i] = m
	}
	return page, nil
}

// ListChannelMessagesSince returns the messages of a channel sent at or after
// since, oldest first, at most limit of them (the newest ones when more
// qualify). Unlike in ListChannelMessages, the page's HasMore reports whether
// further qualifying messages exist beyond the limit — older than the first
// returned one — so a caller can tell a complete result from a cut-off one. It
// is false when exactly limit messages qualify.
//
// The messenger endpoint has no time filter, so this pages backwards from the
// newest message until it passes since; it makes one request per up to 1000
// messages read, plus one single-message request when limit messages were found
// and the server has older ones, to see whether the next one still qualifies.
// limit must be positive.
func (c *Client) ListChannelMessagesSince(channelID string, since time.Time, limit int) (MessengerMessagePage, error) {
	if limit <= 0 {
		return MessengerMessagePage{}, errors.New("list channel messages since: limit must be positive")
	}
	var out []MessengerMessage // newest first while collecting
	hasMore := false
	beforeID := ""
collect:
	for {
		// With limit messages in hand, read one more: if it qualifies, the
		// result is cut off.
		page, err := c.ListChannelMessages(channelID, ListChannelMessagesOptions{
			Size:     min(max(limit-len(out), 1), maxMessengerLogsSize),
			BeforeID: beforeID,
		})
		if err != nil {
			return MessengerMessagePage{}, err
		}
		for _, m := range page.Messages {
			sent, err := time.Parse(time.RFC3339, m.SentAt)
			if err != nil {
				return MessengerMessagePage{}, fmt.Errorf("list channel messages since: parse sentAt of message %s: %w", m.ID, err)
			}
			if sent.Before(since) {
				break collect
			}
			if len(out) == limit {
				hasMore = true
				break collect
			}
			out = append(out, m)
		}
		if len(out) == limit && since.IsZero() {
			// Every message qualifies, so the server's own flag answers.
			hasMore = page.HasMore
			break
		}
		if !page.HasMore || len(page.Messages) == 0 {
			break
		}
		beforeID = page.Messages[len(page.Messages)-1].ID
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return MessengerMessagePage{Messages: out, HasMore: hasMore}, nil
}

// mentionedMemberIDs returns the distinct organizationMemberIds mentioned in
// text, in order of first appearance, or nil when there are none.
func mentionedMemberIDs(text string) []string {
	var ids []string
	seen := map[string]bool{}
	for _, m := range mentionedMemberRE.FindAllStringSubmatch(text, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			ids = append(ids, m[1])
		}
	}
	return ids
}
