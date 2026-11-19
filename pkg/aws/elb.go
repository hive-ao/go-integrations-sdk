// @author Seok Kyun. Choi.
// @since 2026-11-19
package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	elbtypes "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
)

// ELBLoadBalancer is an Application/Network/Gateway load balancer (ELBv2).
type ELBLoadBalancer struct {
	ARN            string   `json:"arn"`
	Name           string   `json:"name"`
	DNSName        string   `json:"dnsName"`
	Type           string   `json:"type"`   // application, network, gateway
	Scheme         string   `json:"scheme"` // internet-facing, internal
	State          string   `json:"state"`  // active, provisioning, failed, …
	VPCID          string   `json:"vpcId,omitempty"`
	SecurityGroups []string `json:"securityGroups,omitempty"`
}

// ELBListener is a listener. DefaultCertificateARN is the default certificate
// (empty for non-TLS listeners); DefaultAction is one line per default action.
type ELBListener struct {
	ARN                   string   `json:"arn"`
	LoadBalancerARN       string   `json:"loadBalancerArn"`
	Port                  int32    `json:"port"`
	Protocol              string   `json:"protocol"`
	SSLPolicy             string   `json:"sslPolicy,omitempty"`
	DefaultCertificateARN string   `json:"defaultCertificateArn,omitempty"`
	DefaultActions        []string `json:"defaultActions,omitempty"`
}

// ELBListenerCertificate is one certificate attached to a listener.
type ELBListenerCertificate struct {
	ARN     string `json:"arn"`
	Default bool   `json:"default"`
}

// ELBRule is one listener rule. Priority is "default" for the default rule.
// Conditions and Actions are one summary line each.
type ELBRule struct {
	ARN        string   `json:"arn"`
	Priority   string   `json:"priority"`
	IsDefault  bool     `json:"isDefault"`
	Conditions []string `json:"conditions,omitempty"`
	Actions    []string `json:"actions,omitempty"`
}

// ELBAccountLimit is one ELBv2 account limit (name and maximum as returned).
type ELBAccountLimit struct {
	Name string `json:"name"`
	Max  string `json:"max"`
}

func actionSummary(a elbtypes.Action) string {
	s := string(a.Type)
	switch {
	case a.TargetGroupArn != nil:
		s += " " + str(a.TargetGroupArn)
	case a.RedirectConfig != nil:
		s += fmt.Sprintf(" %s://%s:%s%s", str(a.RedirectConfig.Protocol), str(a.RedirectConfig.Host), str(a.RedirectConfig.Port), str(a.RedirectConfig.Path))
	case a.FixedResponseConfig != nil:
		s += " " + str(a.FixedResponseConfig.StatusCode)
	case a.ForwardConfig != nil:
		var tgs []string
		for _, t := range a.ForwardConfig.TargetGroups {
			tgs = append(tgs, str(t.TargetGroupArn))
		}
		s += " " + strings.Join(tgs, ",")
	}
	return s
}

func actionSummaries(as []elbtypes.Action) []string {
	var out []string
	for _, a := range as {
		out = append(out, actionSummary(a))
	}
	return out
}

func conditionSummary(c elbtypes.RuleCondition) string {
	vals := c.Values
	switch {
	case c.HostHeaderConfig != nil:
		vals = c.HostHeaderConfig.Values
	case c.PathPatternConfig != nil:
		vals = c.PathPatternConfig.Values
	}
	return str(c.Field) + "=" + strings.Join(vals, ",")
}

// ListELBLoadBalancers lists load balancers (ELBv2 DescribeLoadBalancers).
// Limit defaults to 100, max 400.
func (c *Client) ListELBLoadBalancers(ctx context.Context, limit int) ([]ELBLoadBalancer, error) {
	limit = clampLimit(limit, 100, 400)
	in := &elasticloadbalancingv2.DescribeLoadBalancersInput{}
	out := []ELBLoadBalancer{}
	for len(out) < limit {
		resp, err := c.elb.DescribeLoadBalancers(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("elbv2 DescribeLoadBalancers: %w", err)
		}
		for _, l := range resp.LoadBalancers {
			lb := ELBLoadBalancer{
				ARN: str(l.LoadBalancerArn), Name: str(l.LoadBalancerName), DNSName: str(l.DNSName),
				Type: string(l.Type), Scheme: string(l.Scheme), VPCID: str(l.VpcId), SecurityGroups: l.SecurityGroups,
			}
			if l.State != nil {
				lb.State = string(l.State.Code)
			}
			out = append(out, lb)
		}
		if resp.NextMarker == nil || *resp.NextMarker == "" {
			break
		}
		in.Marker = resp.NextMarker
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ListELBListeners lists the listeners of one load balancer (ELBv2
// DescribeListeners).
func (c *Client) ListELBListeners(ctx context.Context, loadBalancerARN string) ([]ELBListener, error) {
	in := &elasticloadbalancingv2.DescribeListenersInput{LoadBalancerArn: &loadBalancerARN}
	out := []ELBListener{}
	for {
		resp, err := c.elb.DescribeListeners(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("elbv2 DescribeListeners: %w", err)
		}
		for _, l := range resp.Listeners {
			li := ELBListener{
				ARN: str(l.ListenerArn), LoadBalancerARN: str(l.LoadBalancerArn), Protocol: string(l.Protocol),
				SSLPolicy: str(l.SslPolicy), DefaultActions: actionSummaries(l.DefaultActions),
			}
			if l.Port != nil {
				li.Port = *l.Port
			}
			for _, cert := range l.Certificates {
				if cert.IsDefault == nil || *cert.IsDefault {
					li.DefaultCertificateARN = str(cert.CertificateArn)
					break
				}
			}
			if li.DefaultCertificateARN == "" && len(l.Certificates) > 0 {
				li.DefaultCertificateARN = str(l.Certificates[0].CertificateArn)
			}
			out = append(out, li)
		}
		if resp.NextMarker == nil || *resp.NextMarker == "" {
			break
		}
		in.Marker = resp.NextMarker
	}
	return out, nil
}

// ListELBListenerCertificates lists every certificate of one listener, the
// default one included (ELBv2 DescribeListenerCertificates).
func (c *Client) ListELBListenerCertificates(ctx context.Context, listenerARN string) ([]ELBListenerCertificate, error) {
	in := &elasticloadbalancingv2.DescribeListenerCertificatesInput{ListenerArn: &listenerARN}
	out := []ELBListenerCertificate{}
	for {
		resp, err := c.elb.DescribeListenerCertificates(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("elbv2 DescribeListenerCertificates: %w", err)
		}
		for _, cert := range resp.Certificates {
			out = append(out, ELBListenerCertificate{ARN: str(cert.CertificateArn), Default: cert.IsDefault != nil && *cert.IsDefault})
		}
		if resp.NextMarker == nil || *resp.NextMarker == "" {
			break
		}
		in.Marker = resp.NextMarker
	}
	return out, nil
}

// ListELBRules lists the rules of one listener, default rule included (ELBv2
// DescribeRules). len of the result is the rule count.
func (c *Client) ListELBRules(ctx context.Context, listenerARN string) ([]ELBRule, error) {
	in := &elasticloadbalancingv2.DescribeRulesInput{ListenerArn: &listenerARN}
	out := []ELBRule{}
	for {
		resp, err := c.elb.DescribeRules(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("elbv2 DescribeRules: %w", err)
		}
		for _, r := range resp.Rules {
			rule := ELBRule{
				ARN: str(r.RuleArn), Priority: str(r.Priority), IsDefault: r.IsDefault != nil && *r.IsDefault,
				Actions: actionSummaries(r.Actions),
			}
			for _, cond := range r.Conditions {
				rule.Conditions = append(rule.Conditions, conditionSummary(cond))
			}
			out = append(out, rule)
		}
		if resp.NextMarker == nil || *resp.NextMarker == "" {
			break
		}
		in.Marker = resp.NextMarker
	}
	return out, nil
}

// GetELBAccountLimits lists the ELBv2 account limits for the region
// (ELBv2 DescribeAccountLimits).
func (c *Client) GetELBAccountLimits(ctx context.Context) ([]ELBAccountLimit, error) {
	in := &elasticloadbalancingv2.DescribeAccountLimitsInput{}
	out := []ELBAccountLimit{}
	for {
		resp, err := c.elb.DescribeAccountLimits(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("elbv2 DescribeAccountLimits: %w", err)
		}
		for _, l := range resp.Limits {
			out = append(out, ELBAccountLimit{Name: str(l.Name), Max: str(l.Max)})
		}
		if resp.NextMarker == nil || *resp.NextMarker == "" {
			break
		}
		in.Marker = resp.NextMarker
	}
	return out, nil
}
