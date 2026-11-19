// @author Seok Kyun. Choi.
// @since 2026-11-19
package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/route53"
	r53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
)

// Route53HostedZone is a hosted zone. ID has the "/hostedzone/" prefix removed.
// NameServers is set only by GetRoute53HostedZone, and only for public zones
// that have a delegation set.
type Route53HostedZone struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Private     bool     `json:"private"`
	RecordCount int64    `json:"recordCount"`
	Comment     string   `json:"comment,omitempty"`
	NameServers []string `json:"nameServers,omitempty"`
}

// Route53Record is one record set. Values holds the record values in the order
// Route 53 returned them; an alias record has no Values and sets Alias to its
// target DNS name. TTL is nil for alias records.
type Route53Record struct {
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	TTL           *int64   `json:"ttl,omitempty"`
	Values        []string `json:"values,omitempty"`
	Alias         string   `json:"alias,omitempty"`
	SetIdentifier string   `json:"setIdentifier,omitempty"`
}

func trimZoneID(id string) string { return strings.TrimPrefix(id, "/hostedzone/") }

func toRoute53HostedZone(z r53types.HostedZone) Route53HostedZone {
	out := Route53HostedZone{ID: trimZoneID(str(z.Id)), Name: str(z.Name)}
	if z.ResourceRecordSetCount != nil {
		out.RecordCount = *z.ResourceRecordSetCount
	}
	if z.Config != nil {
		out.Private, out.Comment = z.Config.PrivateZone, str(z.Config.Comment)
	}
	return out
}

// ListRoute53HostedZones lists hosted zones (Route 53 ListHostedZones).
// Limit defaults to 100, max 1000.
func (c *Client) ListRoute53HostedZones(ctx context.Context, limit int) ([]Route53HostedZone, error) {
	limit = clampLimit(limit, 100, 1000)
	in := &route53.ListHostedZonesInput{}
	out := []Route53HostedZone{}
	for len(out) < limit {
		resp, err := c.route53.ListHostedZones(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("route53 ListHostedZones: %w", err)
		}
		for _, z := range resp.HostedZones {
			out = append(out, toRoute53HostedZone(z))
		}
		if !resp.IsTruncated || resp.NextMarker == nil || *resp.NextMarker == "" {
			break
		}
		in.Marker = resp.NextMarker
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// GetRoute53HostedZone returns one hosted zone with its name servers
// (Route 53 GetHostedZone). zoneID may carry the "/hostedzone/" prefix.
func (c *Client) GetRoute53HostedZone(ctx context.Context, zoneID string) (Route53HostedZone, error) {
	id := trimZoneID(zoneID)
	resp, err := c.route53.GetHostedZone(ctx, &route53.GetHostedZoneInput{Id: &id})
	if err != nil {
		return Route53HostedZone{}, fmt.Errorf("route53 GetHostedZone: %w", err)
	}
	if resp.HostedZone == nil {
		return Route53HostedZone{}, fmt.Errorf("route53 GetHostedZone: empty response for %s", id)
	}
	z := toRoute53HostedZone(*resp.HostedZone)
	if resp.DelegationSet != nil {
		z.NameServers = resp.DelegationSet.NameServers
	}
	return z, nil
}

// ListRoute53Records lists the record sets of a zone in Route 53 order
// (Route 53 ListResourceRecordSets). recordType and name are optional exact
// filters; name may omit the trailing dot. Limit defaults to 100, max 1000.
func (c *Client) ListRoute53Records(ctx context.Context, zoneID, recordType, name string, limit int) ([]Route53Record, error) {
	limit = clampLimit(limit, 100, 1000)
	id := trimZoneID(zoneID)
	want := strings.ToLower(strings.TrimSuffix(name, ".")) + "."
	in := &route53.ListResourceRecordSetsInput{HostedZoneId: &id}
	if name != "" {
		in.StartRecordName = &want
		if recordType != "" {
			in.StartRecordType = r53types.RRType(recordType)
		}
	}
	out := []Route53Record{}
	for len(out) < limit {
		resp, err := c.route53.ListResourceRecordSets(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("route53 ListResourceRecordSets: %w", err)
		}
		pastName := false
		for _, r := range resp.ResourceRecordSets {
			// Route 53 escapes some characters as octal (e.g. "\052" for "*"); compare as returned, lower-cased.
			if name != "" && strings.ToLower(str(r.Name)) != want {
				pastName = true
				break
			}
			if recordType != "" && string(r.Type) != recordType {
				continue
			}
			rec := Route53Record{Name: str(r.Name), Type: string(r.Type), TTL: r.TTL, SetIdentifier: str(r.SetIdentifier)}
			for _, v := range r.ResourceRecords {
				rec.Values = append(rec.Values, str(v.Value))
			}
			if r.AliasTarget != nil {
				rec.Alias = str(r.AliasTarget.DNSName)
			}
			out = append(out, rec)
		}
		if pastName || !resp.IsTruncated || resp.NextRecordName == nil {
			break
		}
		in.StartRecordName, in.StartRecordType, in.StartRecordIdentifier = resp.NextRecordName, resp.NextRecordType, resp.NextRecordIdentifier
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
