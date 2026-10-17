// @author Seok Kyun. Choi.
// @since 2026-10-09
package ga4

import "context"

// PropertySummary is a property listed under an account.
type PropertySummary struct {
	Property     string `json:"property"`
	DisplayName  string `json:"displayName"`
	PropertyType string `json:"propertyType,omitempty"`
	Parent       string `json:"parent,omitempty"`
}

// AccountSummary is an account with its properties.
type AccountSummary struct {
	Account     string            `json:"account"`
	DisplayName string            `json:"displayName"`
	Properties  []PropertySummary `json:"properties"`
}

// Property describes one GA4 property.
type Property struct {
	Name         string `json:"name"`
	DisplayName  string `json:"displayName"`
	Account      string `json:"account,omitempty"`
	TimeZone     string `json:"timeZone"`
	CurrencyCode string `json:"currencyCode"`
	CreateTime   string `json:"createTime,omitempty"`
	PropertyType string `json:"propertyType,omitempty"`
	ServiceLevel string `json:"serviceLevel,omitempty"`
}

// AccountSummaries lists every account and property the credentials can see,
// following all pages.
func (c *Client) AccountSummaries(ctx context.Context) ([]AccountSummary, error) {
	var out []AccountSummary
	token := ""
	for {
		call := c.admin.AccountSummaries.List().PageSize(200).Context(ctx)
		if token != "" {
			call = call.PageToken(token)
		}
		resp, err := call.Do()
		if err != nil {
			return nil, wrapErr(err)
		}
		for _, a := range resp.AccountSummaries {
			s := AccountSummary{Account: a.Account, DisplayName: a.DisplayName, Properties: []PropertySummary{}}
			for _, p := range a.PropertySummaries {
				s.Properties = append(s.Properties, PropertySummary{
					Property: p.Property, DisplayName: p.DisplayName, PropertyType: p.PropertyType, Parent: p.Parent,
				})
			}
			out = append(out, s)
		}
		if resp.NextPageToken == "" {
			return out, nil
		}
		token = resp.NextPageToken
	}
}

// GetProperty returns time zone, currency and creation time of a property.
func (c *Client) GetProperty(ctx context.Context, property string) (*Property, error) {
	name, err := NormalizeProperty(property)
	if err != nil {
		return nil, err
	}
	p, err := c.admin.Properties.Get(name).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	return &Property{
		Name: p.Name, DisplayName: p.DisplayName, Account: p.Account, TimeZone: p.TimeZone,
		CurrencyCode: p.CurrencyCode, CreateTime: p.CreateTime, PropertyType: p.PropertyType, ServiceLevel: p.ServiceLevel,
	}, nil
}
