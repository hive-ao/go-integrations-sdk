// @author Seok Kyun. Choi.
// @since 2026-10-09
package cloudflare

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Zone is a Cloudflare zone.
type Zone struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	Paused      bool     `json:"paused"`
	Type        string   `json:"type"`
	Plan        string   `json:"plan"`
	NameServers []string `json:"nameServers"`
	ModifiedOn  string   `json:"modifiedOn"`
}

type rawZone struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	Paused      bool     `json:"paused"`
	Type        string   `json:"type"`
	NameServers []string `json:"name_servers"`
	ModifiedOn  string   `json:"modified_on"`
	Plan        struct {
		Name string `json:"name"`
	} `json:"plan"`
}

func (r rawZone) zone() Zone {
	return Zone{ID: r.ID, Name: r.Name, Status: r.Status, Paused: r.Paused, Type: r.Type,
		Plan: r.Plan.Name, NameServers: r.NameServers, ModifiedOn: r.ModifiedOn}
}

// ZonesOptions filters ListZones.
type ZonesOptions struct {
	// Name matches the zone (domain) name exactly.
	Name string
	// Limit defaults to 50, max 500.
	Limit int
}

// ListZones lists zones (GET zones). Results are scoped to the configured account when set.
func (c *Client) ListZones(ctx context.Context, opts ZonesOptions) ([]Zone, error) {
	limit := clampLimit(opts.Limit)
	out := []Zone{}
	err := collectPages(limit, 50, func(page, size int) (int, int, error) {
		q := url.Values{"page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(size)}}
		if opts.Name != "" {
			q.Set("name", opts.Name)
		}
		if c.accountID != "" {
			q.Set("account.id", c.accountID)
		}
		zs, info, err := get[[]rawZone](ctx, c, "/zones", q)
		if err != nil {
			return 0, 0, err
		}
		for _, z := range zs {
			out = append(out, z.zone())
		}
		return len(zs), info.TotalPages, nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

var zoneIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// GetZone returns a zone by ID or domain name.
func (c *Client) GetZone(ctx context.Context, zone string) (*Zone, error) {
	zone = strings.TrimSpace(zone)
	if zoneIDPattern.MatchString(zone) {
		raw, _, err := get[rawZone](ctx, c, "/zones/"+url.PathEscape(zone), nil)
		if err != nil {
			return nil, err
		}
		z := raw.zone()
		return &z, nil
	}
	zs, err := c.ListZones(ctx, ZonesOptions{Name: strings.ToLower(zone), Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(zs) == 0 {
		return nil, fmt.Errorf("cloudflare: zone %q not found", zone)
	}
	return &zs[0], nil
}
