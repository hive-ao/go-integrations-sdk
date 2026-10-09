// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

var ctx = context.Background()

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c, err := NewClient(ctx, Options{HTTPClient: srv.Client(), Endpoint: srv.URL, ChunkSize: 256 * 1024})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(body))
}

func readBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	b, _ := io.ReadAll(r.Body)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("body %q: %v", b, err)
	}
	return m
}

func TestGetChannelMine(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/youtube/v3/channels" || q.Get("mine") != "true" || strings.Join(q["part"], ",") != "snippet,statistics,contentDetails" {
			t.Errorf("request %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		writeJSON(w, `{"items":[{"id":"UC1","snippet":{"title":"Chan","customUrl":"@chan"},
			"statistics":{"subscriberCount":"1200","viewCount":"99000","videoCount":"34"},
			"contentDetails":{"relatedPlaylists":{"uploads":"UU1"}}}]}`)
	})
	ch, err := c.GetChannel(ctx, "")
	if err != nil || ch.ID != "UC1" || ch.SubscriberCount != 1200 || ch.ViewCount != 99000 || ch.UploadsPlaylistID != "UU1" {
		t.Errorf("got %+v %v", ch, err)
	}
}

func TestGetChannelNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, `{"items":[]}`) })
	_, err := c.GetChannel(ctx, "UCx")
	if KindOf(err) != KindNotFound {
		t.Errorf("err = %v kind %q", err, KindOf(err))
	}
}

func TestGetVideoAndErrors(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") != "v1" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		writeJSON(w, `{"items":[{"id":"v1","snippet":{"title":"T","description":"D","tags":["a","b"],"categoryId":"22","channelId":"UC1"},
			"status":{"privacyStatus":"private","publishAt":"2030-01-01T00:00:00Z"},
			"statistics":{"viewCount":"10","likeCount":"2","commentCount":"1"},"contentDetails":{"duration":"PT4M13S"}}]}`)
	})
	v, err := c.GetVideo(ctx, "v1")
	if err != nil || v.Privacy != "private" || v.ViewCount != 10 || v.Duration != "PT4M13S" || len(v.Tags) != 2 || v.PublishAt == "" {
		t.Errorf("got %+v %v", v, err)
	}
}

func TestListVideosOwnUploadsTruncatesDescription(t *testing.T) {
	long := strings.Repeat("가", 300)
	var paths []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/youtube/v3/channels":
			writeJSON(w, `{"items":[{"id":"UC1","contentDetails":{"relatedPlaylists":{"uploads":"UU1"}}}]}`)
		case "/youtube/v3/playlistItems":
			if r.URL.Query().Get("playlistId") != "UU1" {
				t.Errorf("playlist %s", r.URL.RawQuery)
			}
			writeJSON(w, `{"items":[{"id":"i1","snippet":{"resourceId":{"videoId":"b"}}},{"id":"i2","snippet":{"resourceId":{"videoId":"a"}}}]}`)
		case "/youtube/v3/videos":
			if r.URL.Query().Get("id") != "b,a" {
				t.Errorf("ids %s", r.URL.Query().Get("id"))
			}
			writeJSON(w, `{"items":[{"id":"a","snippet":{"title":"A","description":"`+long+`"}},{"id":"b","snippet":{"title":"B"}}]}`)
		}
	})
	got, err := c.ListVideos(ctx, VideosOptions{Limit: 2})
	if err != nil || len(got) != 2 || got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("got %+v %v", got, err)
	}
	if n := len([]rune(got[1].Description)); n != descriptionLimit+1 {
		t.Errorf("description runes = %d", n)
	}
	if len(paths) != 3 {
		t.Errorf("calls %v", paths)
	}
}

func TestSearch(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("q") != "go" || q.Get("type") != "video" || q.Get("channelId") != "UC1" || q.Get("maxResults") != "2" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		writeJSON(w, `{"items":[{"id":{"videoId":"v1"},"snippet":{"title":"One","channelId":"UC1"}},{"id":{"channelId":"UC2"},"snippet":{"title":"Two"}}]}`)
	})
	got, err := c.Search(ctx, SearchOptions{Query: "go", Type: "video", ChannelID: "UC1", Limit: 2})
	if err != nil || len(got) != 2 || got[0].Kind != "video" || got[0].ID != "v1" || got[1].Kind != "channel" {
		t.Errorf("got %+v %v", got, err)
	}
}

// uploadServer emulates the video upload endpoint. Media smaller than one
// chunk goes out as a single multipart request; larger media starts a
// resumable session (POST) and is sent in chunks ("incomplete" until the last).
func uploadServer(t *testing.T, captured *map[string]any, uploaded *[]byte, resumable *bool) http.HandlerFunc {
	var received []byte
	reply := func(w http.ResponseWriter) {
		writeJSON(w, `{"id":"newvid","snippet":{"title":"My Title","categoryId":"22"},"status":{"privacyStatus":"`+
			((*captured)["status"].(map[string]any)["privacyStatus"]).(string)+`"}}`)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/upload/youtube/v3/videos":
			if strings.Join(r.URL.Query()["part"], ",") != "snippet,status" {
				t.Errorf("part %v", r.URL.Query()["part"])
			}
			switch r.URL.Query().Get("uploadType") {
			case "resumable":
				*resumable = true
				*captured = readBody(t, r)
				w.Header().Set("Location", "http://"+r.Host+"/session/1")
			case "multipart":
				_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
				mr := multipart.NewReader(r.Body, params["boundary"])
				meta, _ := mr.NextPart()
				mb, _ := io.ReadAll(meta)
				if err := json.Unmarshal(mb, captured); err != nil {
					t.Errorf("metadata %q: %v", mb, err)
				}
				media, _ := mr.NextPart()
				*uploaded, _ = io.ReadAll(media)
				reply(w)
			default:
				t.Errorf("uploadType %q", r.URL.Query().Get("uploadType"))
			}
		case r.URL.Path == "/session/1": // the library sends chunks with the original method (POST)
			chunk, _ := io.ReadAll(r.Body)
			received = append(received, chunk...)
			// Content-Range is "bytes a-b/total", or "bytes a-b/*" while the total is still unknown;
			// the final chunk of an unknown-size stream is "bytes */total".
			var from, to int
			var total string
			cr := r.Header.Get("Content-Range")
			if strings.HasPrefix(cr, "bytes */") {
				*uploaded = received
				reply(w)
				return
			}
			if _, err := fmt.Sscanf(strings.Replace(cr, "/", " ", 1), "bytes %d-%d %s", &from, &to, &total); err != nil {
				t.Errorf("Content-Range %q", cr)
			}
			if total == "*" {
				w.Header().Set("Range", fmt.Sprintf("bytes=0-%d", to))
				w.Header().Set("X-Http-Status-Code-Override", "308") // the library asks for 200 + this header instead of a real 308
				w.WriteHeader(200)
				return
			}
			if n, _ := strconv.Atoi(total); to+1 < n {
				w.Header().Set("Range", fmt.Sprintf("bytes=0-%d", to))
				w.Header().Set("X-Http-Status-Code-Override", "308") // the library asks for 200 + this header instead of a real 308
				w.WriteHeader(200)
				return
			}
			*uploaded = received
			reply(w)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
	}
}

func TestUploadVideoDefaultsToPrivate(t *testing.T) {
	var meta map[string]any
	var data []byte
	var resumable bool
	c := newTestClient(t, uploadServer(t, &meta, &data, &resumable))
	var lastSent int64
	v, err := c.UploadVideo(ctx, UploadInput{
		Media: bytes.NewReader([]byte("fake video bytes")), Title: "My Title", Description: "d", Tags: []string{"x"},
		Progress: func(sent, total int64) { lastSent = sent },
	})
	if err != nil {
		t.Fatal(err)
	}
	status := meta["status"].(map[string]any)
	snippet := meta["snippet"].(map[string]any)
	if status["privacyStatus"] != "private" || snippet["title"] != "My Title" || snippet["categoryId"] != "22" || snippet["description"] != "d" {
		t.Errorf("metadata %+v", meta)
	}
	if string(data) != "fake video bytes" || lastSent != 0 { // small media goes out in one request: no progress callbacks
		t.Errorf("uploaded %q progress %d", data, lastSent)
	}
	if v.ID != "newvid" || v.Privacy != "private" {
		t.Errorf("video %+v", v)
	}
}

func TestUploadVideoLargeFileIsResumableAndChunked(t *testing.T) {
	var meta map[string]any
	var data []byte
	var resumable bool
	c := newTestClient(t, uploadServer(t, &meta, &data, &resumable)) // ChunkSize 256 KiB
	payload := bytes.Repeat([]byte("0123456789"), 70000)             // 700,000 bytes > 2 chunks
	var calls int
	v, err := c.UploadVideo(ctx, UploadInput{Media: bytes.NewReader(payload), Title: "Big", Progress: func(sent, total int64) { calls++ }})
	if err != nil || v.ID != "newvid" {
		t.Fatalf("got %+v %v", v, err)
	}
	if !resumable || !bytes.Equal(data, payload) || calls < 3 {
		t.Errorf("resumable=%v uploaded=%d/%d progress calls=%d", resumable, len(data), len(payload), calls)
	}
	if meta["status"].(map[string]any)["privacyStatus"] != "private" {
		t.Errorf("meta %+v", meta)
	}
}

func TestUploadVideoPublicAndScheduled(t *testing.T) {
	var meta map[string]any
	var data []byte
	var resumable bool
	c := newTestClient(t, uploadServer(t, &meta, &data, &resumable))
	if _, err := c.UploadVideo(ctx, UploadInput{Media: strings.NewReader("x"), Title: "t", Privacy: PrivacyPublic}); err != nil {
		t.Fatal(err)
	}
	if meta["status"].(map[string]any)["privacyStatus"] != "public" {
		t.Errorf("meta %+v", meta)
	}
	when := time.Date(2030, 5, 1, 9, 0, 0, 0, time.FixedZone("KST", 9*3600))
	if _, err := c.UploadVideo(ctx, UploadInput{Media: strings.NewReader("x"), Title: "t", PublishAt: when}); err != nil {
		t.Fatal(err)
	}
	st := meta["status"].(map[string]any)
	if st["privacyStatus"] != "private" || st["publishAt"] != "2030-05-01T00:00:00Z" {
		t.Errorf("status %+v", st)
	}
}

func TestUploadVideoValidation(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { t.Errorf("unexpected request %s", r.URL) })
	cases := []UploadInput{
		{Title: "t"},
		{Media: strings.NewReader("x")},
		{Media: strings.NewReader("x"), Title: "t", Privacy: "secret"},
		{Media: strings.NewReader("x"), Title: "t", Privacy: PrivacyPublic, PublishAt: time.Now().Add(time.Hour)},
	}
	for i, in := range cases {
		if _, err := c.UploadVideo(ctx, in); KindOf(err) != KindInvalidArgument {
			t.Errorf("case %d: %v", i, err)
		}
	}
}

func TestUpdateVideoReadModifyWrite(t *testing.T) {
	var put map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSON(w, `{"items":[{"id":"v1","snippet":{"title":"Old","description":"keep","categoryId":"10","tags":["t"]},"status":{"privacyStatus":"private"}}]}`)
			return
		}
		if r.Method != http.MethodPut || strings.Join(r.URL.Query()["part"], ",") != "snippet,status" {
			t.Errorf("request %s %s", r.Method, r.URL)
		}
		put = readBody(t, r)
		writeJSON(w, `{"id":"v1","snippet":{"title":"New"},"status":{"privacyStatus":"unlisted"}}`)
	})
	title, privacy := "New", PrivacyUnlisted
	v, err := c.UpdateVideo(ctx, "v1", UpdateInput{Title: &title, Privacy: &privacy})
	if err != nil || v.Title != "New" {
		t.Fatalf("got %+v %v", v, err)
	}
	sn := put["snippet"].(map[string]any)
	if put["id"] != "v1" || sn["title"] != "New" || sn["description"] != "keep" || sn["categoryId"] != "10" ||
		put["status"].(map[string]any)["privacyStatus"] != "unlisted" {
		t.Errorf("put %+v", put)
	}
	if _, err := c.UpdateVideo(ctx, "v1", UpdateInput{}); KindOf(err) != KindInvalidArgument {
		t.Errorf("empty update: %v", err)
	}
}

func TestSetThumbnail(t *testing.T) {
	var got []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/upload/youtube/v3/thumbnails/set" || r.URL.Query().Get("videoId") != "v1" {
			t.Errorf("request %s", r.URL)
		}
		got, _ = io.ReadAll(r.Body)
		writeJSON(w, `{"items":[{"default":{"url":"u"}}]}`)
	})
	if err := c.SetThumbnail(ctx, "v1", strings.NewReader("PNGDATA")); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte("PNGDATA")) {
		t.Errorf("body %q", got)
	}
}

func TestPlaylists(t *testing.T) {
	var inserted map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/youtube/v3/playlists" && r.Method == http.MethodGet:
			if r.URL.Query().Get("mine") != "true" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			writeJSON(w, `{"items":[{"id":"p1","snippet":{"title":"List"},"status":{"privacyStatus":"public"},"contentDetails":{"itemCount":3}}]}`)
		case r.URL.Path == "/youtube/v3/playlists" && r.Method == http.MethodPost:
			inserted = readBody(t, r)
			writeJSON(w, `{"id":"p2","snippet":{"title":"New"},"status":{"privacyStatus":"private"}}`)
		case r.URL.Path == "/youtube/v3/playlistItems" && r.Method == http.MethodPost:
			inserted = readBody(t, r)
			writeJSON(w, `{"id":"it1","snippet":{"title":"Vid","position":0}}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
	})
	ps, err := c.ListPlaylists(ctx, PlaylistsOptions{})
	if err != nil || len(ps) != 1 || ps[0].ItemCount != 3 || ps[0].Privacy != "public" {
		t.Errorf("list %+v %v", ps, err)
	}
	p, err := c.CreatePlaylist(ctx, CreatePlaylistInput{Title: "New"})
	if err != nil || p.ID != "p2" || inserted["status"].(map[string]any)["privacyStatus"] != "private" {
		t.Errorf("create %+v %v body %+v", p, err, inserted)
	}
	it, err := c.AddPlaylistItem(ctx, "p2", "v9")
	rid := inserted["snippet"].(map[string]any)["resourceId"].(map[string]any)
	if err != nil || it.ID != "it1" || rid["videoId"] != "v9" || rid["kind"] != "youtube#video" || inserted["snippet"].(map[string]any)["playlistId"] != "p2" {
		t.Errorf("add %+v %v body %+v", it, err, inserted)
	}
	if _, err := c.CreatePlaylist(ctx, CreatePlaylistInput{}); KindOf(err) != KindInvalidArgument {
		t.Errorf("empty title: %v", err)
	}
}

func TestComments(t *testing.T) {
	var reply map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/youtube/v3/commentThreads":
			if r.URL.Query().Get("videoId") != "v1" || r.URL.Query().Get("order") != "time" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			writeJSON(w, `{"items":[{"id":"th1","snippet":{"totalReplyCount":2,"topLevelComment":{"id":"c1","snippet":{"authorDisplayName":"Kim","textDisplay":"hi","likeCount":5}}}}]}`)
		case r.URL.Path == "/youtube/v3/comments" && r.Method == http.MethodPost:
			reply = readBody(t, r)
			writeJSON(w, `{"id":"c2","snippet":{"publishedAt":"2026-10-09T00:00:00Z"}}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
	})
	cs, err := c.ListComments(ctx, "v1", 0)
	if err != nil || len(cs) != 1 || cs[0].ID != "c1" || cs[0].ThreadID != "th1" || cs[0].ReplyCount != 2 || cs[0].Author != "Kim" {
		t.Errorf("list %+v %v", cs, err)
	}
	r, err := c.ReplyToComment(ctx, "c1", "thanks")
	sn := reply["snippet"].(map[string]any)
	if err != nil || r.ID != "c2" || sn["parentId"] != "c1" || sn["textOriginal"] != "thanks" {
		t.Errorf("reply %+v %v body %+v", r, err, reply)
	}
	if _, err := c.ReplyToComment(ctx, "", "x"); KindOf(err) != KindInvalidArgument {
		t.Errorf("empty parent: %v", err)
	}
}

func TestCaptions(t *testing.T) {
	var up []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/youtube/v3/captions" && r.Method == http.MethodGet:
			if r.URL.Query().Get("videoId") != "v1" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			writeJSON(w, `{"items":[{"id":"cap1","snippet":{"language":"ko","name":"Korean","trackKind":"standard","status":"serving"}}]}`)
		case r.URL.Path == "/upload/youtube/v3/captions" && r.Method == http.MethodPost:
			up, _ = io.ReadAll(r.Body)
			writeJSON(w, `{"id":"cap2","snippet":{"language":"en","isDraft":true}}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
	})
	caps, err := c.ListCaptions(ctx, "v1")
	if err != nil || len(caps) != 1 || caps[0].Language != "ko" {
		t.Errorf("list %+v %v", caps, err)
	}
	cp, err := c.UploadCaption(ctx, UploadCaptionInput{VideoID: "v1", Language: "en", Media: strings.NewReader("1\n00:00:01,000 --> 00:00:02,000\nhi"), IsDraft: true})
	if err != nil || cp.ID != "cap2" || !cp.IsDraft || !bytes.Contains(up, []byte("00:00:01,000")) || !bytes.Contains(up, []byte(`"videoId":"v1"`)) {
		t.Errorf("upload %+v %v body %q", cp, err, up)
	}
}

func TestRunReport(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/v2/reports" || q.Get("ids") != "channel==MINE" || q.Get("metrics") != "views,likes" ||
			q.Get("dimensions") != "day" || q.Get("startDate") != "2026-10-01" || q.Get("endDate") != "2026-10-07" ||
			q.Get("filters") != "video==v1;country==KR" || q.Get("sort") != "-views" || q.Get("maxResults") != "2" {
			t.Errorf("request %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		writeJSON(w, `{"columnHeaders":[{"name":"day","columnType":"DIMENSION"},{"name":"views","columnType":"METRIC"},{"name":"likes","columnType":"METRIC"}],
			"rows":[["2026-10-01",10,1],["2026-10-02",20,2]]}`)
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(ctx, Options{HTTPClient: srv.Client(), AnalyticsEndpoint: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := c.RunReport(ctx, ReportOptions{
		Metrics: []string{"views", "likes"}, Dimensions: []string{"day"}, Start: "2026-10-01", End: "2026-10-07",
		Video: "v1", Filters: "country==KR", Sort: "-views", Limit: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.RowCount != 2 || !rep.Truncated || len(rep.Columns) != 3 || rep.Columns[1].Type != "METRIC" || rep.Rows[1][1] != float64(20) {
		t.Errorf("report %+v", rep)
	}
	if _, err := c.RunReport(ctx, ReportOptions{}); KindOf(err) != KindInvalidArgument {
		t.Errorf("no metrics: %v", err)
	}
}

func TestErrorClassification(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		want   string
	}{
		"quota":     {403, `{"error":{"code":403,"message":"q","errors":[{"reason":"quotaExceeded"}]}}`, KindQuota},
		"forbidden": {403, `{"error":{"code":403,"message":"no","errors":[{"reason":"forbidden"}]}}`, KindForbidden},
		"auth":      {401, `{"error":{"code":401,"message":"bad token"}}`, KindAuth},
		"notfound":  {404, `{"error":{"code":404,"message":"x"}}`, KindNotFound},
		"invalid":   {400, `{"error":{"code":400,"message":"x"}}`, KindInvalidArgument},
		"other":     {500, `{"error":{"code":500,"message":"x"}}`, KindError},
	}
	for name, tc := range cases {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			w.Write([]byte(tc.body))
		})
		_, err := c.GetVideo(ctx, "v")
		var ae *APIError
		if !errors.As(err, &ae) || KindOf(err) != tc.want {
			t.Errorf("%s: err=%v kind=%q want %q", name, err, KindOf(err), tc.want)
		}
	}
	if KindOf(nil) != "" || KindOf(errors.New("x")) != KindError || KindOf(ErrNoToken) != KindAuth {
		t.Error("KindOf basics")
	}
	if KindOf(wrapErr(&oauth2.RetrieveError{ErrorCode: "invalid_grant"})) != KindAuth {
		t.Error("invalid_grant not auth")
	}
}

type memStore struct {
	tok   *oauth2.Token
	saved int
}

func (m *memStore) Load(context.Context) (*oauth2.Token, error) { return m.tok, nil }
func (m *memStore) Save(_ context.Context, t *oauth2.Token) error {
	m.tok, m.saved = t, m.saved+1
	return nil
}

func TestNewClientAuth(t *testing.T) {
	if _, err := NewClient(ctx, Options{}); err == nil {
		t.Error("missing config accepted")
	}
	cfg, err := OAuthConfig([]byte(`{"installed":{"client_id":"id","client_secret":"s","redirect_uris":["http://localhost"],"auth_uri":"https://a/auth","token_uri":"https://a/token"}}`), "http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewClient(ctx, Options{OAuth: cfg, Store: &memStore{}}); !errors.Is(err, ErrNoToken) || KindOf(err) != KindAuth {
		t.Errorf("no token: %v", err)
	}
	u := AuthURL(cfg, "st")
	for _, want := range []string{"access_type=offline", "prompt=consent", "state=st", "youtube.upload", "yt-analytics.readonly", "youtube.force-ssl"} {
		if !strings.Contains(u, want) {
			t.Errorf("AuthURL missing %q: %s", want, u)
		}
	}
	if _, err := OAuthConfig([]byte(`not json`), ""); err == nil {
		t.Error("bad client secret accepted")
	}
}

func TestPersistingSourceSavesRefreshedToken(t *testing.T) {
	store := &memStore{}
	n := 0
	ps := &persistingSource{ctx: ctx, src: tokenFunc(func() (*oauth2.Token, error) {
		n++
		return &oauth2.Token{AccessToken: []string{"a", "a", "b"}[n-1]}, nil
	}), store: store, last: "a"}
	for i := 0; i < 3; i++ {
		if _, err := ps.Token(); err != nil {
			t.Fatal(err)
		}
	}
	if store.saved != 1 || store.tok.AccessToken != "b" {
		t.Errorf("saved %d tok %+v", store.saved, store.tok)
	}
}

type tokenFunc func() (*oauth2.Token, error)

func (f tokenFunc) Token() (*oauth2.Token, error) { return f() }
