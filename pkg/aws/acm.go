// @author Seok Kyun. Choi.
// @since 2026-11-19
package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/acm"
	acmtypes "github.com/aws/aws-sdk-go-v2/service/acm/types"
)

// ACMCertificate is an ACM certificate. Status is ISSUED, PENDING_VALIDATION,
// EXPIRED, … . SANs and InUseBy are set only by DescribeACMCertificate;
// InUseBy lists the ARNs of the resources using the certificate.
type ACMCertificate struct {
	ARN          string     `json:"arn"`
	Domain       string     `json:"domain"`
	Status       string     `json:"status"`
	Type         string     `json:"type,omitempty"` // AMAZON_ISSUED, IMPORTED, PRIVATE
	KeyAlgorithm string     `json:"keyAlgorithm,omitempty"`
	NotBefore    *time.Time `json:"notBefore,omitempty"`
	NotAfter     *time.Time `json:"notAfter,omitempty"`
	SANs         []string   `json:"sans,omitempty"`
	InUseBy      []string   `json:"inUseBy,omitempty"`
}

// ListACMCertificates lists certificates (ACM ListCertificates). statuses
// filters by status (e.g. "ISSUED"); empty requests every status explicitly,
// because ACM alone would list only some. Limit defaults to 100, max 1000.
func (c *Client) ListACMCertificates(ctx context.Context, statuses []string, limit int) ([]ACMCertificate, error) {
	limit = clampLimit(limit, 100, 1000)
	in := &acm.ListCertificatesInput{}
	for _, s := range statuses {
		in.CertificateStatuses = append(in.CertificateStatuses, acmtypes.CertificateStatus(s))
	}
	if len(statuses) == 0 {
		in.CertificateStatuses = acmtypes.CertificateStatus("").Values()
	}
	out := []ACMCertificate{}
	for len(out) < limit {
		resp, err := c.acm.ListCertificates(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("acm ListCertificates: %w", err)
		}
		for _, s := range resp.CertificateSummaryList {
			out = append(out, ACMCertificate{
				ARN: str(s.CertificateArn), Domain: str(s.DomainName), Status: string(s.Status), Type: string(s.Type),
				KeyAlgorithm: string(s.KeyAlgorithm), NotBefore: s.NotBefore, NotAfter: s.NotAfter,
			})
		}
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		in.NextToken = resp.NextToken
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// DescribeACMCertificate returns one certificate with its SANs and users
// (ACM DescribeCertificate).
func (c *Client) DescribeACMCertificate(ctx context.Context, arn string) (ACMCertificate, error) {
	resp, err := c.acm.DescribeCertificate(ctx, &acm.DescribeCertificateInput{CertificateArn: &arn})
	if err != nil {
		return ACMCertificate{}, fmt.Errorf("acm DescribeCertificate: %w", err)
	}
	d := resp.Certificate
	if d == nil {
		return ACMCertificate{}, fmt.Errorf("acm DescribeCertificate: empty response for %s", arn)
	}
	return ACMCertificate{
		ARN: str(d.CertificateArn), Domain: str(d.DomainName), Status: string(d.Status), Type: string(d.Type),
		KeyAlgorithm: string(d.KeyAlgorithm), NotBefore: d.NotBefore, NotAfter: d.NotAfter,
		SANs: d.SubjectAlternativeNames, InUseBy: d.InUseBy,
	}, nil
}
