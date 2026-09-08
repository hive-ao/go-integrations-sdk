// @author Seok Kyun. Choi.
// @since 2026-09-08
package dooray

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Drive represents one drive entry as returned by ListDrives. A private
// (personal) drive has no ProjectID/Name.
type Drive struct {
	ID        string
	ProjectID string
	Name      string
	Type      string // private | project
}

// ListDrivesOptions holds filters for ListDrives. Zero values are omitted
// from the request and Dooray applies its own defaults (type=private).
type ListDrivesOptions struct {
	ProjectID string
	Type      string // private | project
	Scope     string // private | public — only meaningful when Type == "project"
	State     string // active | archived | deleted
}

// ListDrives lists drives visible to the token owner.
func (c *Client) ListDrives(opts ListDrivesOptions) ([]Drive, int, error) {
	u := c.host + "/drive/v1/drives"
	var q []string
	if opts.ProjectID != "" {
		q = append(q, "projectId="+opts.ProjectID)
	}
	if opts.Type != "" {
		q = append(q, "type="+opts.Type)
	}
	if opts.Scope != "" {
		q = append(q, "scope="+opts.Scope)
	}
	if opts.State != "" {
		q = append(q, "state="+opts.State)
	}
	if len(q) > 0 {
		u += "?" + strings.Join(q, "&")
	}

	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list drives: %w", err)
	}
	var resp struct {
		TotalCount int `json:"totalCount"`
		Result     []struct {
			ID      string `json:"id"`
			Project struct {
				ID string `json:"id"`
			} `json:"project"`
			Name *string `json:"name"` // null for a private drive
			Type string  `json:"type"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse drives: %w", err)
	}
	drives := make([]Drive, len(resp.Result))
	for i, r := range resp.Result {
		name := ""
		if r.Name != nil {
			name = *r.Name
		}
		drives[i] = Drive{ID: r.ID, ProjectID: r.Project.ID, Name: name, Type: r.Type}
	}
	return drives, resp.TotalCount, nil
}

// DriveMember describes one member's role on a drive, as returned by GetDrive.
type DriveMember struct {
	OrganizationMemberID string
	Role                 string // e.g. owner
}

// driveMemberRaw defines both spellings of the member ID field — Dooray's
// own API doc example uses "organiationMemberId" (missing the 'z') where
// every other endpoint in this package uses "organizationMemberId". Until
// verified against a live response (see docs/tasks/20260908-dooray-drive-sdk.md),
// this accepts either so a doc typo vs. a real API typo doesn't matter.
type driveMemberRaw struct {
	OrganizationMemberID     string `json:"organizationMemberId"`
	OrganizationMemberIDTypo string `json:"organiationMemberId"`
	Role                     string `json:"role"`
}

// DriveDetail represents the detail response from GetDrive, including members.
// A private (personal) drive has no ProjectID/Name.
type DriveDetail struct {
	ProjectID string
	Name      string
	Type      string // private | project
	Members   []DriveMember
}

// GetDrive retrieves detail for one drive by ID.
func (c *Client) GetDrive(driveID string) (*DriveDetail, error) {
	body, err := c.get(c.driveBase(driveID))
	if err != nil {
		return nil, fmt.Errorf("get drive: %w", err)
	}
	var resp struct {
		Result struct {
			Project struct {
				ID string `json:"id"`
			} `json:"project"`
			Name    *string          `json:"name"`
			Type    string           `json:"type"`
			Members []driveMemberRaw `json:"members"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse drive: %w", err)
	}
	r := resp.Result
	name := ""
	if r.Name != nil {
		name = *r.Name
	}
	members := make([]DriveMember, len(r.Members))
	for i, m := range r.Members {
		id := m.OrganizationMemberID
		if id == "" {
			id = m.OrganizationMemberIDTypo
		}
		members[i] = DriveMember{OrganizationMemberID: id, Role: m.Role}
	}
	return &DriveDetail{ProjectID: r.Project.ID, Name: name, Type: r.Type, Members: members}, nil
}

// DriveChangeFile describes the file/folder a DriveChange applies to. Only
// ID/Type/Revision are populated when ChangeType is "deleted".
type DriveChangeFile struct {
	ID       string
	Type     string // folder | file
	Revision string
	Version  int
	Size     int64
	Name     string
	Path     string
	Hash     string
}

// DriveChange represents one entry from GetDriveChanges.
type DriveChange struct {
	Revision   string
	ChangeType string // updated | deleted
	File       DriveChangeFile
}

// DriveChangesOptions holds filters for GetDriveChanges. LatestRevision (and
// FileID, when the same revision spans multiple files) forms the cursor for
// polling consumers.
type DriveChangesOptions struct {
	LatestRevision string
	FileID         string
	Size           int // default 20, Dooray caps at 200
}

// GetDriveChanges returns changes to a drive's files since the given cursor
// (LatestRevision, optionally narrowed by FileID) — the drive analogue of
// polling by "updated after" used elsewhere in this SDK (see
// pkg/gitlab/pkg/github's UpdatedAfter/Since, pkg/slack's ListMessagesSince).
func (c *Client) GetDriveChanges(driveID string, opts DriveChangesOptions) ([]DriveChange, error) {
	u := c.host + "/drive/v2/drives/" + driveID + "/changes"
	var q []string
	if opts.LatestRevision != "" {
		q = append(q, "latestRevision="+opts.LatestRevision)
	}
	if opts.FileID != "" {
		q = append(q, "fileId="+opts.FileID)
	}
	if opts.Size > 0 {
		q = append(q, fmt.Sprintf("size=%d", opts.Size))
	}
	if len(q) > 0 {
		u += "?" + strings.Join(q, "&")
	}

	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get drive changes: %w", err)
	}
	var resp struct {
		Result []struct {
			Revision   string `json:"revision"`
			ChangeType string `json:"changeType"`
			File       struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Revision string `json:"revision"`
				Version  int    `json:"version"`
				Size     int64  `json:"size"`
				Name     string `json:"name"`
				Path     string `json:"path"`
				Hash     string `json:"hash"`
			} `json:"file"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse drive changes: %w", err)
	}
	changes := make([]DriveChange, len(resp.Result))
	for i, r := range resp.Result {
		changes[i] = DriveChange{
			Revision:   r.Revision,
			ChangeType: r.ChangeType,
			File: DriveChangeFile{
				ID: r.File.ID, Type: r.File.Type, Revision: r.File.Revision,
				Version: r.File.Version, Size: r.File.Size,
				Name: r.File.Name, Path: r.File.Path, Hash: r.File.Hash,
			},
		}
	}
	return changes, nil
}

// FileRef identifies the drive member who created or last updated a file.
type FileRef struct {
	OrganizationMemberID string
}

// FileAnnotations holds a file/folder's favorite metadata.
type FileAnnotations struct {
	Favorited   bool
	FavoritedAt string
}

// ParentFileRef identifies a file's parent folder. Only files (not folders)
// expose this.
type ParentFileRef struct {
	ID   string
	Path string
}

// File represents one Dooray drive file or folder entry.
type File struct {
	ID          string
	DriveID     string
	Name        string
	Version     int
	Revision    string
	CreatedAt   string
	UpdatedAt   string
	Creator     FileRef
	LastUpdater FileRef
	Type        string // folder | file
	HasFolders  *bool  // non-nil only for folders
	SubType     string // folder: root|trash|users — file: etc|doc|photo|movie|music|zip
	MimeType    string
	Size        *int64 // nil for folders
	Annotations FileAnnotations
	ParentFile  *ParentFileRef // non-nil for files
}

// driveFileRaw mirrors the shape shared by GetFileMeta/GetDriveFile/ListDriveFiles/
// UploadFile's response.
type driveFileRaw struct {
	ID        string `json:"id"`
	DriveID   string `json:"driveId"`
	Name      string `json:"name"`
	Version   int    `json:"version"`
	Revision  string `json:"revision"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Creator   struct {
		OrganizationMemberID string `json:"organizationMemberId"`
	} `json:"creator"`
	LastUpdater struct {
		OrganizationMemberID string `json:"organizationMemberId"`
	} `json:"lastUpdater"`
	Type        string `json:"type"`
	HasFolders  *bool  `json:"hasFolders"`
	SubType     string `json:"subType"`
	MimeType    string `json:"mimeType"`
	Size        *int64 `json:"size"`
	Annotations struct {
		Favorited   bool   `json:"favorited"`
		FavoritedAt string `json:"favoritedAt"`
	} `json:"annotations"`
	ParentFile *struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	} `json:"parentFile"`
}

func parseDriveFile(r driveFileRaw) File {
	f := File{
		ID: r.ID, DriveID: r.DriveID, Name: r.Name, Version: r.Version, Revision: r.Revision,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		Creator:     FileRef{OrganizationMemberID: r.Creator.OrganizationMemberID},
		LastUpdater: FileRef{OrganizationMemberID: r.LastUpdater.OrganizationMemberID},
		Type:        r.Type,
		HasFolders:  r.HasFolders,
		SubType:     r.SubType,
		MimeType:    r.MimeType,
		Size:        r.Size,
		Annotations: FileAnnotations{Favorited: r.Annotations.Favorited, FavoritedAt: r.Annotations.FavoritedAt},
	}
	if r.ParentFile != nil {
		f.ParentFile = &ParentFileRef{ID: r.ParentFile.ID, Path: r.ParentFile.Path}
	}
	return f
}

// GetFileMeta retrieves a file's metadata by file ID alone — Dooray exposes
// this as a standalone lookup that needs no drive ID (mirrors GetWikiPage).
// The returned File.DriveID can then be used for DownloadFile etc.
func (c *Client) GetFileMeta(fileID string) (*File, error) {
	u := c.host + "/drive/v1/files/" + fileID + "?media=meta"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get file meta: %w", err)
	}
	var resp struct {
		Result driveFileRaw `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse file meta: %w", err)
	}
	f := parseDriveFile(resp.Result)
	return &f, nil
}

// driveBase returns the base URL for one drive's own endpoints (not its files).
func (c *Client) driveBase(driveID string) string {
	return c.host + "/drive/v1/drives/" + driveID
}

// driveFileBase returns the base URL for a drive's file endpoints on the
// main API host.
func (c *Client) driveFileBase(driveID string) string {
	return c.driveBase(driveID) + "/files"
}

// ListDriveFilesOptions holds filters for ListDriveFiles.
type ListDriveFilesOptions struct {
	Type     string   // folder (the only value Dooray documents)
	SubTypes []string // e.g. []string{"root", "trash"}
	ParentID string
	Page     int
	Size     int
}

// ListDriveFiles lists the files/folders directly under ParentID (or the
// drive root if empty). Dooray's own doc example for this endpoint doesn't
// show a totalCount field even though Page/Size are accepted — if the field
// is actually absent, the returned total will be 0 (see
// docs/tasks/20260908-dooray-drive-sdk.md).
func (c *Client) ListDriveFiles(driveID string, opts ListDriveFilesOptions) ([]File, int, error) {
	u := c.driveFileBase(driveID)
	var q []string
	if opts.Type != "" {
		q = append(q, "type="+opts.Type)
	}
	if len(opts.SubTypes) > 0 {
		q = append(q, "subTypes="+strings.Join(opts.SubTypes, ","))
	}
	if opts.ParentID != "" {
		q = append(q, "parentId="+opts.ParentID)
	}
	if opts.Page > 0 {
		q = append(q, fmt.Sprintf("page=%d", opts.Page))
	}
	if opts.Size > 0 {
		q = append(q, fmt.Sprintf("size=%d", opts.Size))
	}
	if len(q) > 0 {
		u += "?" + strings.Join(q, "&")
	}

	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list drive files: %w", err)
	}
	var resp struct {
		TotalCount int            `json:"totalCount"`
		Result     []driveFileRaw `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse drive files: %w", err)
	}
	files := make([]File, len(resp.Result))
	for i, r := range resp.Result {
		files[i] = parseDriveFile(r)
	}
	return files, resp.TotalCount, nil
}

// GetDriveFile retrieves one file's metadata within a known drive.
func (c *Client) GetDriveFile(driveID, fileID string) (*File, error) {
	u := c.driveFileBase(driveID) + "/" + fileID + "?media=meta"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get drive file: %w", err)
	}
	var resp struct {
		Result driveFileRaw `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse drive file: %w", err)
	}
	f := parseDriveFile(resp.Result)
	return &f, nil
}

// DownloadFile downloads a file's raw content. It uses the file-api host
// (see SetFileHost) — the caller must Close() the returned ReadCloser.
//
// The URL path is prefixed with "/downloads" — confirmed against a live
// Dooray tenant (2026-09-08): calling the main API host for this endpoint
// returns a 307 whose Location is
// https://file-api.dooray.com/downloads/drive/v1/drives/{id}/files/{id}?media=raw,
// not the bare /drive/v1/... path the API doc's URL patterns otherwise
// suggest. Earlier revisions of this method omitted the prefix and got 404s.
func (c *Client) DownloadFile(driveID, fileID string) (io.ReadCloser, error) {
	u := c.fileHost + "/downloads/drive/v1/drives/" + driveID + "/files/" + fileID + "?media=raw"
	rc, err := c.getRaw(u)
	if err != nil {
		return nil, fmt.Errorf("download file: %w", err)
	}
	return rc, nil
}

// UploadFile uploads a single new file into parentID (a folder ID) within
// driveID. It uses the file-api host (see SetFileHost). Dooray accepts only
// one file per request.
//
// The URL path is prefixed with "/uploads" — same live-verified redirect
// pattern as DownloadFile's "/downloads" prefix (2026-09-08), confirmed via
// the 307 Location the main API host returns for this endpoint.
func (c *Client) UploadFile(driveID, parentID, filename string, r io.Reader) (*File, error) {
	u := c.fileHost + "/uploads/drive/v1/drives/" + driveID + "/files"
	if parentID != "" {
		u += "?parentId=" + parentID
	}
	body, err := c.sendMultipart(http.MethodPost, u, filename, r)
	if err != nil {
		return nil, fmt.Errorf("upload file: %w", err)
	}
	var resp struct {
		Result driveFileRaw `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse upload file response: %w", err)
	}
	f := parseDriveFile(resp.Result)
	return &f, nil
}

// FileVersion is the result of UpdateFileContent — Dooray's response for
// this endpoint carries only the file ID and its new version number.
type FileVersion struct {
	ID      string
	Version int
}

// UpdateFileContent uploads a new version of an existing file's content. It
// uses the file-api host (see SetFileHost).
//
// The URL is prefixed with "/uploads" and drops the "?media=raw" query —
// live-verified (2026-09-08): the main API host's 307 for this endpoint
// redirects to https://file-api.dooray.com/uploads/drive/v1/drives/{id}/files/{id}
// with no query string, unlike DownloadFile's GET which does keep media=raw.
func (c *Client) UpdateFileContent(driveID, fileID, filename string, r io.Reader) (*FileVersion, error) {
	u := c.fileHost + "/uploads/drive/v1/drives/" + driveID + "/files/" + fileID
	body, err := c.sendMultipart(http.MethodPut, u, filename, r)
	if err != nil {
		return nil, fmt.Errorf("update file content: %w", err)
	}
	var resp struct {
		Result struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse update file content response: %w", err)
	}
	return &FileVersion{ID: resp.Result.ID, Version: resp.Result.Version}, nil
}

// RenameFile changes a file or folder's name. This is the only metadata
// field Dooray's drive API allows changing after creation.
func (c *Client) RenameFile(driveID, fileID, name string) error {
	u := c.driveFileBase(driveID) + "/" + fileID + "?media=meta"
	_, err := c.sendJSON(http.MethodPut, u, map[string]string{"name": name})
	if err != nil {
		return fmt.Errorf("rename file: %w", err)
	}
	return nil
}

// CreateFolder creates a new folder under parentFolderID and returns its ID.
func (c *Client) CreateFolder(driveID, parentFolderID, name string) (string, error) {
	u := c.driveFileBase(driveID) + "/" + parentFolderID + "/create-folder"
	body, err := c.postJSON(u, map[string]string{"name": name})
	if err != nil {
		return "", fmt.Errorf("create folder: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", fmt.Errorf("parse create folder response: %w", err)
	}
	return resp.Result.ID, nil
}

// CopyFile copies a file into destFolderID, optionally in a different drive
// (destDriveID). Pass driveID again for destDriveID to copy within the same
// drive.
func (c *Client) CopyFile(driveID, fileID, destDriveID, destFolderID string) error {
	u := c.driveFileBase(driveID) + "/" + fileID + "/copy"
	payload := map[string]string{"destinationDriveId": destDriveID, "destinationFileId": destFolderID}
	_, err := c.postJSON(u, payload)
	if err != nil {
		return fmt.Errorf("copy file: %w", err)
	}
	return nil
}

// MoveFile moves a file/folder to a new parent folder within the same
// drive. Pass "trash" as destFolderID to move it to the trash bin — this is
// a reversible state change (move it back out with another MoveFile call),
// not the permanent delete this SDK deliberately excludes (see CLAUDE.md).
func (c *Client) MoveFile(driveID, fileID, destFolderID string) error {
	u := c.driveFileBase(driveID) + "/" + fileID + "/move"
	_, err := c.postJSON(u, map[string]string{"destinationFileId": destFolderID})
	if err != nil {
		return fmt.Errorf("move file: %w", err)
	}
	return nil
}

// SharedLink represents a file's shared link. List responses only populate
// ID/SharedLink/Scope — CreatedAt/ExpiredAt/Creator come from GetSharedLink.
type SharedLink struct {
	ID         string
	SharedLink string
	Scope      string // member | memberAndGuest | memberAndGuestAndExternal
	CreatedAt  string
	ExpiredAt  string
	Creator    FileRef
}

// CreateSharedLinkInput specifies a new shared link. ExpiredAt (RFC3339) is
// required — Dooray rejects a null/empty expiry.
type CreateSharedLinkInput struct {
	Scope     string
	ExpiredAt string
}

// CreateSharedLink creates a shared link for a file and returns its ID. Only
// a project admin or the file's creator may call this (Dooray-enforced).
func (c *Client) CreateSharedLink(driveID, fileID string, in CreateSharedLinkInput) (string, error) {
	u := c.driveFileBase(driveID) + "/" + fileID + "/shared-links"
	payload := map[string]string{"scope": in.Scope, "expiredAt": in.ExpiredAt}
	body, err := c.postJSON(u, payload)
	if err != nil {
		return "", fmt.Errorf("create shared link: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", fmt.Errorf("parse create shared link response: %w", err)
	}
	return resp.Result.ID, nil
}

// ListSharedLinks lists the shared links created on a file. validOnly=false
// lists expired links instead. Non-admin callers only see links they created
// themselves (Dooray-enforced).
func (c *Client) ListSharedLinks(driveID, fileID string, validOnly bool) ([]SharedLink, int, error) {
	u := fmt.Sprintf("%s/%s/shared-links?valid=%t", c.driveFileBase(driveID), fileID, validOnly)
	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list shared links: %w", err)
	}
	var resp struct {
		// Dooray's doc example quotes this field ("totalCount": "1") unlike
		// every other list endpoint in this package, which return a bare
		// number — json.Number accepts either.
		TotalCount json.Number `json:"totalCount"`
		Result     []struct {
			ID         string `json:"id"`
			SharedLink string `json:"sharedLink"`
			Scope      string `json:"scope"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse shared links: %w", err)
	}
	links := make([]SharedLink, len(resp.Result))
	for i, r := range resp.Result {
		links[i] = SharedLink{ID: r.ID, SharedLink: r.SharedLink, Scope: r.Scope}
	}
	total := 0
	if n, err := resp.TotalCount.Int64(); err == nil {
		total = int(n)
	}
	return links, total, nil
}

// GetSharedLink retrieves detail for one shared link.
func (c *Client) GetSharedLink(driveID, fileID, linkID string) (*SharedLink, error) {
	u := c.driveFileBase(driveID) + "/" + fileID + "/shared-links/" + linkID
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get shared link: %w", err)
	}
	var resp struct {
		Result struct {
			ID        string `json:"id"`
			CreatedAt string `json:"createdAt"`
			ExpiredAt string `json:"expiredAt"`
			Creator   struct {
				OrganizationMemberID string `json:"organizationMemberId"`
			} `json:"creator"`
			SharedLink string `json:"sharedLink"`
			Scope      string `json:"scope"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse shared link: %w", err)
	}
	r := resp.Result
	return &SharedLink{
		ID: r.ID, SharedLink: r.SharedLink, Scope: r.Scope,
		CreatedAt: r.CreatedAt, ExpiredAt: r.ExpiredAt,
		Creator: FileRef{OrganizationMemberID: r.Creator.OrganizationMemberID},
	}, nil
}

// UpdateSharedLinkInput specifies the fields to change on an existing shared
// link — both are required by Dooray, there is no partial update.
type UpdateSharedLinkInput struct {
	Scope     string
	ExpiredAt string
}

// UpdateSharedLink changes an existing shared link's scope and expiry.
func (c *Client) UpdateSharedLink(driveID, fileID, linkID string, in UpdateSharedLinkInput) error {
	u := c.driveFileBase(driveID) + "/" + fileID + "/shared-links/" + linkID
	payload := map[string]string{"expiredAt": in.ExpiredAt, "scope": in.Scope}
	_, err := c.sendJSON(http.MethodPut, u, payload)
	if err != nil {
		return fmt.Errorf("update shared link: %w", err)
	}
	return nil
}
