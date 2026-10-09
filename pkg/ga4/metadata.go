// @author Seok Kyun. Choi.
// @since 2026-10-09
package ga4

import (
	"context"
	"fmt"
	"strings"
)

// Field kinds accepted by MetadataOptions.Kind.
const (
	KindDimension = "dimension"
	KindMetric    = "metric"
)

// MetadataOptions filters GetMetadata.
type MetadataOptions struct {
	// Query keeps fields whose API name, UI name or description contains it
	// (case-insensitive).
	Query string
	// Kind restricts to KindDimension or KindMetric; empty means both.
	Kind string
}

// FieldMetadata describes a dimension or metric. When GetMetadata is called
// without any filter only APIName is filled, to keep the response small.
type FieldMetadata struct {
	APIName     string `json:"apiName"`
	UIName      string `json:"uiName,omitempty"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty"`
	Custom      bool   `json:"custom,omitempty"`
	Type        string `json:"type,omitempty"`
}

// Metadata is the dimension/metric catalog of a property.
type Metadata struct {
	Dimensions []FieldMetadata `json:"dimensions"`
	Metrics    []FieldMetadata `json:"metrics"`
}

// GetMetadata returns the dimensions and metrics usable in reports.
func (c *Client) GetMetadata(ctx context.Context, property string, opts MetadataOptions) (*Metadata, error) {
	name, err := NormalizeProperty(property)
	if err != nil {
		return nil, err
	}
	if opts.Kind != "" && opts.Kind != KindDimension && opts.Kind != KindMetric {
		return nil, fmt.Errorf("ga4: kind must be %q or %q", KindDimension, KindMetric)
	}
	m, err := c.data.Properties.GetMetadata(name + "/metadata").Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	q := strings.ToLower(strings.TrimSpace(opts.Query))
	namesOnly := q == "" && opts.Kind == ""
	match := func(f FieldMetadata) bool {
		return q == "" || strings.Contains(strings.ToLower(f.APIName+"\n"+f.UIName+"\n"+f.Description), q)
	}
	out := &Metadata{Dimensions: []FieldMetadata{}, Metrics: []FieldMetadata{}}
	if opts.Kind != KindMetric {
		for _, d := range m.Dimensions {
			f := FieldMetadata{APIName: d.ApiName, UIName: d.UiName, Description: d.Description, Category: d.Category, Custom: d.CustomDefinition}
			if !match(f) {
				continue
			}
			if namesOnly {
				f = FieldMetadata{APIName: d.ApiName}
			}
			out.Dimensions = append(out.Dimensions, f)
		}
	}
	if opts.Kind != KindDimension {
		for _, d := range m.Metrics {
			f := FieldMetadata{APIName: d.ApiName, UIName: d.UiName, Description: d.Description, Category: d.Category, Custom: d.CustomDefinition, Type: d.Type}
			if !match(f) {
				continue
			}
			if namesOnly {
				f = FieldMetadata{APIName: d.ApiName}
			}
			out.Metrics = append(out.Metrics, f)
		}
	}
	return out, nil
}
