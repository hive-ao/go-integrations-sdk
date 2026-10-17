// @author Seok Kyun. Choi.
// @since 2026-10-09
package cloudflare

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/cloudflare/cloudflare-go/v4/option"
)

// ErrDNSRecordExists is returned by CreateDNSRecord when a record with the
// same type and name already exists; nothing is created.
var ErrDNSRecordExists = errors.New("cloudflare: a DNS record with the same type and name already exists")

// DNSRecord is a DNS record.
type DNSRecord struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Name       string `json:"name"`
	Content    string `json:"content"`
	TTL        int    `json:"ttl"` // 1 means automatic
	Proxied    bool   `json:"proxied"`
	Comment    string `json:"comment,omitempty"`
	ModifiedOn string `json:"modifiedOn"`
}

type rawRecord struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Name       string `json:"name"`
	Content    string `json:"content"`
	TTL        int    `json:"ttl"`
	Proxied    bool   `json:"proxied"`
	Comment    string `json:"comment"`
	ModifiedOn string `json:"modified_on"`
}

func (r rawRecord) record() DNSRecord {
	return DNSRecord{ID: r.ID, Type: r.Type, Name: r.Name, Content: r.Content, TTL: r.TTL,
		Proxied: r.Proxied, Comment: r.Comment, ModifiedOn: r.ModifiedOn}
}

// DNSRecordsOptions filters ListDNSRecords.
type DNSRecordsOptions struct {
	// Type is a record type such as A, AAAA, CNAME, TXT.
	Type string
	// Name is a full record name or a label relative to the zone ("www", "@").
	Name string
	// Limit defaults to 50, max 500.
	Limit int
}

// qualifyName makes a record name absolute: "@" and "" mean the zone apex,
// a name not ending in the zone name gets it appended.
func qualifyName(name, zone string) string {
	name = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), "."))
	zone = strings.ToLower(zone)
	switch {
	case name == "" || name == "@" || name == zone:
		return zone
	case strings.HasSuffix(name, "."+zone):
		return name
	}
	return name + "." + zone
}

// ListDNSRecords lists the DNS records of a zone (ID or domain name).
func (c *Client) ListDNSRecords(ctx context.Context, zone string, opts DNSRecordsOptions) ([]DNSRecord, error) {
	z, err := c.GetZone(ctx, zone)
	if err != nil {
		return nil, err
	}
	return c.listRecords(ctx, z, opts)
}

func (c *Client) listRecords(ctx context.Context, z *Zone, opts DNSRecordsOptions) ([]DNSRecord, error) {
	limit := clampLimit(opts.Limit)
	out := []DNSRecord{}
	err := collectPages(limit, 500, func(page, size int) (int, int, error) {
		q := url.Values{"page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(size)}}
		if opts.Type != "" {
			q.Set("type", strings.ToUpper(opts.Type))
		}
		if opts.Name != "" {
			q.Set("name", qualifyName(opts.Name, z.Name))
		}
		rs, info, err := get[[]rawRecord](ctx, c, "/zones/"+url.PathEscape(z.ID)+"/dns_records", q)
		if err != nil {
			return 0, 0, err
		}
		for _, r := range rs {
			out = append(out, r.record())
		}
		return len(rs), info.TotalPages, nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// CreateDNSRecordInput is the record to add.
type CreateDNSRecordInput struct {
	Type    string
	Name    string
	Content string
	// TTL in seconds; 0 or 1 means automatic.
	TTL int
	// Proxied routes the record through Cloudflare (A, AAAA, CNAME only).
	Proxied bool
	Comment string
}

// CreateDNSRecord adds a DNS record. It never modifies an existing record:
// when a record with the same type and name exists it returns
// ErrDNSRecordExists without creating anything.
func (c *Client) CreateDNSRecord(ctx context.Context, zone string, in CreateDNSRecordInput) (*DNSRecord, error) {
	if in.Type == "" || in.Name == "" || in.Content == "" {
		return nil, errors.New("cloudflare: type, name and content are required")
	}
	z, err := c.GetZone(ctx, zone)
	if err != nil {
		return nil, err
	}
	typ := strings.ToUpper(in.Type)
	name := qualifyName(in.Name, z.Name)
	existing, err := c.listRecords(ctx, z, DNSRecordsOptions{Type: typ, Name: name, Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, fmt.Errorf("%w: %s %s (id %s)", ErrDNSRecordExists, typ, name, existing[0].ID)
	}
	ttl := in.TTL
	if ttl <= 0 {
		ttl = 1
	}
	body := map[string]any{"type": typ, "name": name, "content": in.Content, "ttl": ttl, "proxied": in.Proxied}
	if in.Comment != "" {
		body["comment"] = in.Comment
	}
	var env envelope[rawRecord]
	if err := c.api.Post(ctx, "/zones/"+url.PathEscape(z.ID)+"/dns_records", body, &env, option.WithMaxRetries(0)); err != nil {
		return nil, wrapErr(err)
	}
	r := env.Result.record()
	return &r, nil
}
