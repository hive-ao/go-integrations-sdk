// @author Seok Kyun. Choi.
// @since 2026-10-08
package slack

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/slack-go/slack"
)

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &Client{api: slack.New("xoxb-test", slack.OptionAPIURL(srv.URL+"/"))}
}

func TestListMessagesPage(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations.history" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_ = r.ParseForm()
		if r.Form.Get("oldest") != "100.0" || r.Form.Get("latest") != "200.0" || r.Form.Get("limit") != "20" || r.Form.Get("cursor") != "c0" {
			t.Fatalf("form = %v", r.Form)
		}
		_, _ = w.Write([]byte(`{"ok":true,"has_more":true,"response_metadata":{"next_cursor":"c1"},"messages":[
			{"ts":"150.0","user":"U1","text":"thread","reply_count":3,"latest_reply":"160.0","thread_ts":"150.0"},
			{"ts":"120.0","user":"U2","text":"plain"}]}`))
	})

	msgs, next, err := c.ListMessagesPage("C1", ListMessagesOptions{Oldest: "100.0", Latest: "200.0", Cursor: "c0"})
	if err != nil {
		t.Fatal(err)
	}
	if next != "c1" || len(msgs) != 2 {
		t.Fatalf("next = %q, msgs = %#v", next, msgs)
	}
	if msgs[0].ReplyCount != 3 || msgs[0].LatestReply != "160.0" || msgs[1].ReplyCount != 0 {
		t.Fatalf("thread info = %#v", msgs)
	}
}

func TestListMessagesPageLastPageHasNoCursor(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"has_more":false,"response_metadata":{"next_cursor":"stale"},"messages":[]}`))
	})
	_, next, err := c.ListMessagesPage("C1", ListMessagesOptions{})
	if err != nil || next != "" {
		t.Fatalf("next = %q, err = %v", next, err)
	}
}

func TestListThreadRepliesLatest(t *testing.T) {
	t.Parallel()

	calls := 0
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations.replies" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_ = r.ParseForm()
		if r.Form.Get("latest") != "999.0" {
			t.Fatalf("latest = %q", r.Form.Get("latest"))
		}
		calls++
		if r.Form.Get("cursor") == "" {
			_, _ = w.Write([]byte(`{"ok":true,"has_more":true,"response_metadata":{"next_cursor":"n"},"messages":[
				{"ts":"1.0","text":"parent","reply_count":4,"thread_ts":"1.0"},
				{"ts":"2.0","text":"r1","thread_ts":"1.0"},
				{"ts":"3.0","text":"r2","thread_ts":"1.0"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"has_more":false,"messages":[
			{"ts":"4.0","text":"r3","thread_ts":"1.0"},
			{"ts":"5.0","text":"r4","thread_ts":"1.0"}]}`))
	})

	parent, replies, total, err := c.ListThreadRepliesLatest("C1", "1.0", ListThreadRepliesOptions{Limit: 2, Latest: "999.0"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || parent.Text != "parent" || total != 4 {
		t.Fatalf("calls = %d, parent = %#v, total = %d", calls, parent, total)
	}
	if len(replies) != 2 || replies[0].Text != "r3" || replies[1].Text != "r4" {
		t.Fatalf("replies = %#v", replies)
	}
}

func TestListThreadRepliesLatestZeroLimitKeepsAll(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"has_more":false,"messages":[
			{"ts":"1.0","text":"parent","reply_count":2,"thread_ts":"1.0"},
			{"ts":"2.0","text":"r1"},{"ts":"3.0","text":"r2"}]}`))
	})
	_, replies, _, err := c.ListThreadRepliesLatest("C1", "1.0", ListThreadRepliesOptions{})
	if err != nil || len(replies) != 2 {
		t.Fatalf("replies = %#v, err = %v", replies, err)
	}
}

func TestFindChannelByName(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"channels":[{"id":"C1","name":"general"},{"id":"C2","name":"dev-team"}]}`))
	})

	ch, err := c.FindChannelByName("#dev-team")
	if err != nil || ch.ID != "C2" {
		t.Fatalf("ch = %#v, err = %v", ch, err)
	}
	if _, err := c.FindChannelByName("dev"); !errors.Is(err, ErrChannelNotFound) {
		t.Fatalf("partial name err = %v", err)
	}
}
