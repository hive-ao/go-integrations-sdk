// @author Seok Kyun. Choi.
// @since 2026-09-08
package dooray

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDefaultFileHost(t *testing.T) {
	t.Parallel()

	cases := []struct {
		host string
		want string
	}{
		{"https://api.dooray.com", "https://file-api.dooray.com"},
		{"http://api.dooray.com", "http://file-api.dooray.com"},
		{"https://internal-gateway.example.com", "https://internal-gateway.example.com"},
	}
	for _, c := range cases {
		if got := defaultFileHost(c.host); got != c.want {
			t.Errorf("defaultFileHost(%q) = %q, want %q", c.host, got, c.want)
		}
	}
}

func TestGetDriveMemberIDTypoFallback(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/drive/v1/drives/d1" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"result":{"project":{"id":"p1"},"name":null,"type":"private","members":[
			{"organiationMemberId":"1","role":"owner"},
			{"organizationMemberId":"2","role":"member"}
		]}}`))
	}))
	defer server.Close()

	client := New(server.URL, "token")
	detail, err := client.GetDrive("d1")
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Members) != 2 {
		t.Fatalf("members = %#v", detail.Members)
	}
	if detail.Members[0].OrganizationMemberID != "1" {
		t.Errorf("members[0].OrganizationMemberID = %q, want %q (typo-spelled field)", detail.Members[0].OrganizationMemberID, "1")
	}
	if detail.Members[1].OrganizationMemberID != "2" {
		t.Errorf("members[1].OrganizationMemberID = %q, want %q (correctly-spelled field)", detail.Members[1].OrganizationMemberID, "2")
	}
}

func TestListSharedLinksQuotedTotalCount(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/drive/v1/drives/d1/files/f1/shared-links" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("valid"); got != "true" {
			t.Fatalf("valid = %q", got)
		}
		// Dooray's own doc example quotes totalCount ("1") unlike every
		// other list endpoint — json.Number must accept this.
		_, _ = w.Write([]byte(`{"totalCount":"1","result":[{"id":"l1","sharedLink":"https://example.com/s/1","scope":"member"}]}`))
	}))
	defer server.Close()

	client := New(server.URL, "token")
	links, total, err := client.ListSharedLinks("d1", "f1", true)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(links) != 1 || links[0].ID != "l1" {
		t.Fatalf("links = %#v, total = %d", links, total)
	}
}

func TestUploadFileMultipart(t *testing.T) {
	t.Parallel()

	const content = "hello drive"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/uploads/drive/v1/drives/d1/files" {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("parentId"); got != "folder1" {
			t.Fatalf("parentId = %q", got)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("parse multipart form: %v", err)
		}
		f, header, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		defer f.Close()
		if header.Filename != "hello.txt" {
			t.Fatalf("filename = %q", header.Filename)
		}
		body, err := io.ReadAll(f)
		if err != nil {
			t.Fatal(err)
		}
		if string(body) != content {
			t.Fatalf("body = %q, want %q", body, content)
		}
		_, _ = w.Write([]byte(`{"result":{"id":"f1","driveId":"d1","name":"hello.txt","version":1,"type":"file","subType":"doc"}}`))
	}))
	defer server.Close()

	client := New(server.URL, "token")
	file, err := client.UploadFile("d1", "folder1", "hello.txt", strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if file.ID != "f1" || file.Name != "hello.txt" {
		t.Fatalf("file = %#v", file)
	}
}

func TestUpdateFileContentMultipart(t *testing.T) {
	t.Parallel()

	const content = "new version bytes"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No "?media=raw" query and no trailing slash quirks — matches the
		// file-api redirect Location Dooray actually sends for this
		// endpoint (verified against a live tenant, 2026-09-08), which
		// differs from DownloadFile's GET (keeps ?media=raw).
		if r.Method != http.MethodPut || r.URL.Path != "/uploads/drive/v1/drives/d1/files/f1" || r.URL.RawQuery != "" {
			t.Fatalf("request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("parse multipart form: %v", err)
		}
		f, _, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		defer f.Close()
		body, err := io.ReadAll(f)
		if err != nil {
			t.Fatal(err)
		}
		if string(body) != content {
			t.Fatalf("body = %q, want %q", body, content)
		}
		_, _ = w.Write([]byte(`{"result":{"id":"f1","version":2}}`))
	}))
	defer server.Close()

	client := New(server.URL, "token")
	v, err := client.UpdateFileContent("d1", "f1", "hello.txt", strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if v.ID != "f1" || v.Version != 2 {
		t.Fatalf("version = %#v", v)
	}
}

func TestDownloadFileStreamsAndPropagatesAPIError(t *testing.T) {
	t.Parallel()

	const content = "file bytes"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/downloads/drive/v1/drives/d1/files/ok":
			_, _ = w.Write([]byte(content))
		case "/downloads/drive/v1/drives/d1/files/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"header":{"resultCode":-1,"resultMessage":"not found"}}`))
		default:
			t.Fatalf("path = %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := New(server.URL, "token")

	rc, err := client.DownloadFile("d1", "ok")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != content {
		t.Fatalf("body = %q, want %q", body, content)
	}

	_, err = client.DownloadFile("d1", "missing")
	if err == nil {
		t.Fatal("want error for missing file")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("err = %v, want *APIError with status 404", err)
	}
}
