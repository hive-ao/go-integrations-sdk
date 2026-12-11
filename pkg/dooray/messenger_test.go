// @author Seok Kyun. Choi.
// @since 2026-12-11
package dooray

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

const logsOKHeader = `"header":{"isSuccessful":true,"resultCode":0,"resultMessage":null}`

// logJSON builds a minimal NORMAL message entry.
func logJSON(id string, seq int, sentAt string) string {
	return fmt.Sprintf(`{"id":%q,"seq":%d,"type":"NORMAL","flags":"NORMAL","sender":{"type":"member","member":{"organizationMemberId":"m1"}},"sentAt":%q,"text":"t%d"}`, id, seq, sentAt, seq)
}

func TestListChannelMessagesParsesFields(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/messenger/v1/channels/C1/logs" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "dooray-api t" {
			t.Errorf("Authorization = %q", got)
		}
		_, _ = fmt.Fprintf(w, `{%s,"hasMore":true,"result":[
{"id":"1004","seq":40,"type":"NORMAL","flags":"MODIFIED",
 "sender":{"type":"member","member":{"organizationMemberId":"200"}},
 "sentAt":"2026-12-11T10:04:00+09:00",
 "text":"hi [@A](dooray://111/members/222 \"member\") and [@B](dooray://111/members/333 \"admin\") again [@A](dooray://111/members/222 \"member\") [@ch](dooray://111/channels/444 \"channel\")",
 "thread":{"channelId":"555","lastUpdatedAt":1700000000,"totalCount":"7"},
 "attachments":[{"title":"card","titleLink":"https://x/y","text":"body","color":"red","fields":[{"title":"k","value":"v","short":true}]}]},
{"id":"1003","seq":39,"type":"REPLY","flags":"NORMAL",
 "sender":{"type":"member","member":{"organizationMemberId":"201"}},
 "sentAt":"2026-12-11T10:03:00+09:00","text":"re","originalLog":{"id":"900"}},
{"id":"1002","seq":38,"type":"FILE","flags":"NORMAL",
 "sender":{"type":"member","member":{"organizationMemberId":"202"}},
 "sentAt":"2026-12-11T10:02:00+09:00","text":"a.png","file":{"id":"f1","fileName":"a.png","fileSize":10}},
{"id":"1001","seq":37,"type":"SYSTEM","flags":"NORMAL",
 "sentAt":"2026-12-11T10:01:00+09:00","text":"joined"}
]}`, logsOKHeader)
	}))
	defer server.Close()

	page, err := New(server.URL, "t").ListChannelMessages("C1", ListChannelMessagesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !page.HasMore || len(page.Messages) != 4 {
		t.Fatalf("page = hasMore %v, %d messages", page.HasMore, len(page.Messages))
	}

	first := page.Messages[0]
	want := MessengerMessage{
		ID: "1004", Seq: 40, Type: "NORMAL", Flags: "MODIFIED",
		SenderType: "member", SenderMemberID: "200", SentAt: "2026-12-11T10:04:00+09:00",
		Text:               first.Text,
		MentionedMemberIDs: []string{"222", "333"},
		ThreadChannelID:    "555", ThreadTotalCount: 7,
		Attachments: []MessengerAttachment{{
			Title: "card", TitleLink: "https://x/y", Text: "body",
			Fields: []MessengerAttachmentField{{Title: "k", Value: "v"}},
		}},
	}
	if !reflect.DeepEqual(first, want) {
		t.Fatalf("first = %#v\nwant  %#v", first, want)
	}
	if !strings.HasPrefix(first.Text, "hi [@A](dooray://111/members/222") {
		t.Fatalf("text = %q", first.Text)
	}
	if got := page.Messages[1]; got.Type != "REPLY" || got.OriginalLogID != "900" || got.SenderMemberID != "201" {
		t.Fatalf("reply = %#v", got)
	}
	if got := page.Messages[2]; got.Type != "FILE" || got.FileName != "a.png" {
		t.Fatalf("file = %#v", got)
	}
	if got := page.Messages[3]; got.Type != "SYSTEM" || got.SenderType != "" || got.SenderMemberID != "" || got.Text != "joined" {
		t.Fatalf("system = %#v", got)
	}
}

func TestListChannelMessagesQuery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts ListChannelMessagesOptions
		want url.Values
	}{
		{"default", ListChannelMessagesOptions{}, url.Values{}},
		{"size", ListChannelMessagesOptions{Size: 3}, url.Values{"size": {"3"}}},
		{"non-positive size is omitted", ListChannelMessagesOptions{Size: -1}, url.Values{}},
		{"before", ListChannelMessagesOptions{BeforeID: "L1"}, url.Values{"logId": {"L1"}}},
		{"after", ListChannelMessagesOptions{AfterID: "L1", Size: 2}, url.Values{"logId": {"L1"}, "direction": {"next"}, "size": {"2"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query(); !reflect.DeepEqual(got, tt.want) {
					t.Errorf("query = %v, want %v", got, tt.want)
				}
				_, _ = fmt.Fprintf(w, `{%s,"hasMore":false,"result":[]}`, logsOKHeader)
			}))
			defer server.Close()

			page, err := New(server.URL, "t").ListChannelMessages("C1", tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if page.HasMore || len(page.Messages) != 0 {
				t.Fatalf("page = %#v", page)
			}
		})
	}
}

func TestListChannelMessagesRejectsBadInputWithoutRequest(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL)
	}))
	defer server.Close()
	c := New(server.URL, "t")

	if _, err := c.ListChannelMessages("", ListChannelMessagesOptions{}); err == nil {
		t.Error("empty channelID: want error")
	}
	if _, err := c.ListChannelMessages("C1", ListChannelMessagesOptions{BeforeID: "a", AfterID: "b"}); err == nil {
		t.Error("BeforeID with AfterID: want error")
	}
}

func TestListChannelMessagesAPIError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		body       string
		wantStatus int
		wantCode   int
	}{
		{"unknown log id is a 200 with isSuccessful=false", 200,
			`{"header":{"isSuccessful":false,"resultCode":-300308,"resultMessage":"CHANNEL_LOG_NOT_EXISTS_ERROR"},"hasMore":false,"result":[]}`, 200, -300308},
		{"http error", 500,
			`{"header":{"isSuccessful":false,"resultCode":-400000,"resultMessage":"SERVER_GENERAL_ERROR"}}`, 500, -400000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			_, err := New(server.URL, "t").ListChannelMessages("C1", ListChannelMessagesOptions{BeforeID: "L1"})
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if apiErr.StatusCode != tt.wantStatus || apiErr.ResultCode != tt.wantCode {
				t.Fatalf("apiErr = status %d code %d", apiErr.StatusCode, apiErr.ResultCode)
			}
		})
	}
}

// sinceServer serves a channel whose history is pages[0] (newest), pages[1], …
// Each page is answered when the request's logId equals the last message id of
// the previous page. It records each request's query.
func sinceServer(t *testing.T, pages [][]string, lastIDs []string, queries *[]url.Values) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		*queries = append(*queries, q)
		idx := 0
		if logID := q.Get("logId"); logID != "" {
			idx = -1
			for i, id := range lastIDs {
				if id == logID {
					idx = i + 1
				}
			}
			if idx < 0 || idx >= len(pages) {
				t.Errorf("unexpected logId %q", logID)
				return
			}
		}
		_, _ = fmt.Fprintf(w, `{%s,"hasMore":%v,"result":[%s]}`, logsOKHeader, idx < len(pages)-1, strings.Join(pages[idx], ","))
	}))
}

func ids(ms []MessengerMessage) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.ID
	}
	return out
}

func TestListChannelMessagesSincePagesBackUntilSince(t *testing.T) {
	t.Parallel()

	pages := [][]string{
		{logJSON("m6", 6, "2026-12-11T10:06:00+09:00"), logJSON("m5", 5, "2026-12-11T10:05:00+09:00"), logJSON("m4", 4, "2026-12-11T10:04:00+09:00")},
		{logJSON("m3", 3, "2026-12-11T10:03:00+09:00"), logJSON("m2", 2, "2026-12-11T10:02:00+09:00")},
		{logJSON("m1", 1, "2026-12-11T10:01:00+09:00")},
	}
	var queries []url.Values
	server := sinceServer(t, pages, []string{"m4", "m2"}, &queries)
	defer server.Close()

	// since equals m3's time: m3 is included, m2 is not.
	since := time.Date(2026, 12, 11, 10, 3, 0, 0, time.FixedZone("KST", 9*3600))
	got, err := New(server.URL, "t").ListChannelMessagesSince("C1", since, 5)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"m3", "m4", "m5", "m6"}; !reflect.DeepEqual(ids(got.Messages), want) {
		t.Fatalf("ids = %v, want %v (oldest first)", ids(got.Messages), want)
	}
	wantQueries := []url.Values{
		{"size": {"5"}},
		{"size": {"2"}, "logId": {"m4"}},
	}
	if !reflect.DeepEqual(queries, wantQueries) {
		t.Fatalf("queries = %v, want %v", queries, wantQueries)
	}
}

func TestListChannelMessagesSinceStopsAtLimit(t *testing.T) {
	t.Parallel()

	pages := [][]string{
		{logJSON("m6", 6, "2026-12-11T10:06:00+09:00"), logJSON("m5", 5, "2026-12-11T10:05:00+09:00")},
		{logJSON("m4", 4, "2026-12-11T10:04:00+09:00")},
	}
	var queries []url.Values
	server := sinceServer(t, pages, []string{"m5"}, &queries)
	defer server.Close()

	got, err := New(server.URL, "t").ListChannelMessagesSince("C1", time.Time{}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"m5", "m6"}; !reflect.DeepEqual(ids(got.Messages), want) {
		t.Fatalf("ids = %v, want %v (the newest two, oldest first)", ids(got.Messages), want)
	}
	if len(queries) != 1 {
		t.Fatalf("requests = %d, want 1", len(queries))
	}
}

func TestListChannelMessagesSinceStopsWhenNoMoreHistory(t *testing.T) {
	t.Parallel()

	pages := [][]string{
		{logJSON("m2", 2, "2026-12-11T10:02:00+09:00"), logJSON("m1", 1, "2026-12-11T10:01:00+09:00")},
	}
	var queries []url.Values
	server := sinceServer(t, pages, nil, &queries)
	defer server.Close()

	got, err := New(server.URL, "t").ListChannelMessagesSince("C1", time.Time{}, 50)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"m1", "m2"}; !reflect.DeepEqual(ids(got.Messages), want) {
		t.Fatalf("ids = %v, want %v", ids(got.Messages), want)
	}
	if len(queries) != 1 {
		t.Fatalf("requests = %d, want 1", len(queries))
	}
}

func TestListChannelMessagesSinceCapsPageSize(t *testing.T) {
	t.Parallel()

	var queries []url.Values
	server := sinceServer(t, [][]string{nil}, nil, &queries)
	defer server.Close()

	got, err := New(server.URL, "t").ListChannelMessagesSince("C1", time.Time{}, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 0 || len(queries) != 1 || queries[0].Get("size") != "1000" {
		t.Fatalf("got %d messages, queries = %v", len(got.Messages), queries)
	}
}

func TestListChannelMessagesSinceReportsCutOffAsHasMore(t *testing.T) {
	t.Parallel()

	kst := time.FixedZone("KST", 9*3600)
	at := func(minute int) time.Time { return time.Date(2026, 12, 11, 10, minute, 0, 0, kst) }
	msg := func(n int) string { return logJSON(fmt.Sprintf("m%d", n), n, at(n).Format(time.RFC3339)) }
	size := func(n string) url.Values { return url.Values{"size": {n}} }
	sizeAfter := func(n, logID string) url.Values { return url.Values{"size": {n}, "logId": {logID}} }

	tests := []struct {
		name        string
		pages       [][]string
		lastIDs     []string
		since       time.Time
		limit       int
		wantIDs     []string
		wantHasMore bool
		wantQueries []url.Values
	}{
		{
			name:  "fewer than limit, history exhausted",
			pages: [][]string{{msg(3), msg(2), msg(1)}},
			limit: 5, wantIDs: []string{"m1", "m2", "m3"}, wantHasMore: false,
			wantQueries: []url.Values{size("5")},
		},
		{
			name:  "fewer than limit, stops at since",
			pages: [][]string{{msg(3), msg(2)}, {msg(1)}}, lastIDs: []string{"m2"},
			since: at(2), limit: 5, wantIDs: []string{"m2", "m3"}, wantHasMore: false,
			wantQueries: []url.Values{size("5"), sizeAfter("3", "m2")},
		},
		{
			name:  "exactly limit, history exhausted",
			pages: [][]string{{msg(3), msg(2)}},
			since: at(2), limit: 2, wantIDs: []string{"m2", "m3"}, wantHasMore: false,
			wantQueries: []url.Values{size("2")},
		},
		{
			name:  "exactly limit, the next message is older than since",
			pages: [][]string{{msg(3), msg(2)}, {msg(1)}}, lastIDs: []string{"m2"},
			since: at(2), limit: 2, wantIDs: []string{"m2", "m3"}, wantHasMore: false,
			wantQueries: []url.Values{size("2"), sizeAfter("1", "m2")},
		},
		{
			name:  "limit+1 qualify: the newest limit, oldest first",
			pages: [][]string{{msg(3), msg(2)}, {msg(1)}}, lastIDs: []string{"m2"},
			since: at(1), limit: 2, wantIDs: []string{"m2", "m3"}, wantHasMore: true,
			wantQueries: []url.Values{size("2"), sizeAfter("1", "m2")},
		},
		{
			name:  "cut off found on a later page",
			pages: [][]string{{msg(4), msg(3)}, {msg(2)}, {msg(1)}}, lastIDs: []string{"m3", "m2"},
			since: at(1), limit: 3, wantIDs: []string{"m2", "m3", "m4"}, wantHasMore: true,
			wantQueries: []url.Values{size("3"), sizeAfter("1", "m3"), sizeAfter("1", "m2")},
		},
		{
			name:  "zero since: the server's own flag answers without a probe",
			pages: [][]string{{msg(3), msg(2)}, {msg(1)}}, lastIDs: []string{"m2"},
			limit: 2, wantIDs: []string{"m2", "m3"}, wantHasMore: true,
			wantQueries: []url.Values{size("2")},
		},
		{
			name:  "server returns more than asked",
			pages: [][]string{{msg(4), msg(3), msg(2), msg(1)}},
			limit: 2, wantIDs: []string{"m3", "m4"}, wantHasMore: true,
			wantQueries: []url.Values{size("2")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var queries []url.Values
			server := sinceServer(t, tt.pages, tt.lastIDs, &queries)
			defer server.Close()

			got, err := New(server.URL, "t").ListChannelMessagesSince("C1", tt.since, tt.limit)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(ids(got.Messages), tt.wantIDs) {
				t.Errorf("ids = %v, want %v", ids(got.Messages), tt.wantIDs)
			}
			if got.HasMore != tt.wantHasMore {
				t.Errorf("HasMore = %v, want %v", got.HasMore, tt.wantHasMore)
			}
			if !reflect.DeepEqual(queries, tt.wantQueries) {
				t.Errorf("queries = %v, want %v", queries, tt.wantQueries)
			}
		})
	}
}

func TestListChannelMessagesSinceRejectsNonPositiveLimitWithoutRequest(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL)
	}))
	defer server.Close()

	for _, limit := range []int{0, -3} {
		if _, err := New(server.URL, "t").ListChannelMessagesSince("C1", time.Time{}, limit); err == nil {
			t.Errorf("limit %d: want error", limit)
		}
	}
}

func TestListChannelMessagesSinceReportsUnparseableSentAt(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{%s,"hasMore":false,"result":[%s]}`, logsOKHeader, logJSON("m1", 1, "not-a-time"))
	}))
	defer server.Close()

	_, err := New(server.URL, "t").ListChannelMessagesSince("C1", time.Time{}, 5)
	if err == nil || !strings.Contains(err.Error(), "m1") {
		t.Fatalf("err = %v, want an error naming message m1", err)
	}
}

func TestMentionedMemberIDs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want []string
	}{
		{"none", "no mentions here", nil},
		{"one", `[@A](dooray://1/members/22 "member")`, []string{"22"}},
		{"admin title", `[@A](dooray://1/members/22 "admin")`, []string{"22"}},
		{"duplicates collapse, order kept", `[@B](dooray://1/members/33 "member") [@A](dooray://1/members/22 "member") [@B](dooray://1/members/33 "member")`, []string{"33", "22"}},
		{"channel mention is not a member", `[@ch](dooray://1/channels/44 "channel")`, nil},
		{"escaped quotes inside embedded JSON", `[@A](dooray://1/members/22 \"member\")`, []string{"22"}},
		{"bare url is not a mention", `see dooray://1/members/22`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := mentionedMemberIDs(tt.text); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
