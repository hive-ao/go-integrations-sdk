// @author Seok Kyun. Choi.
// @since 2026-10-09
package ga4

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/api/analyticsdata/v1beta"
)

const (
	// DefaultLimit is the row limit used when a report does not set one.
	DefaultLimit = 100
	// MaxLimit is the largest row limit a report may request.
	MaxLimit = 1000
	// DefaultMinutes is the realtime window used when none is given.
	DefaultMinutes = 30
)

// Filter ops for Filter.Op.
const (
	OpEquals     = "equals"
	OpContains   = "contains"
	OpBeginsWith = "begins_with"
)

// Filter is a simple dimension filter; several filters are ANDed.
type Filter struct {
	Dimension string
	Op        string
	Value     string
}

// OrderBy sorts a report by a requested metric or dimension.
type OrderBy struct {
	Field string
	Desc  bool
}

// ReportOptions is the input of RunReport.
type ReportOptions struct {
	Metrics    []string
	Dimensions []string
	// StartDate and EndDate use GA syntax ("today", "7daysAgo", "2026-10-01").
	// Defaults: "7daysAgo" and "today".
	StartDate string
	EndDate   string
	Filters   []Filter
	OrderBy   []OrderBy
	// Limit defaults to DefaultLimit and is clamped to MaxLimit.
	Limit int64
}

// Report is a report result. Each row maps dimension and metric names to values.
type Report struct {
	Rows []map[string]string `json:"rows"`
	// RowCount is the total number of matching rows, regardless of Limit.
	RowCount  int64 `json:"row_count"`
	Truncated bool  `json:"truncated"`
	// CurrencyCode and TimeZone come from the property (empty for realtime).
	CurrencyCode string `json:"currencyCode,omitempty"`
	TimeZone     string `json:"timeZone,omitempty"`
}

// RealtimeOptions is the input of RunRealtimeReport.
type RealtimeOptions struct {
	Metrics    []string
	Dimensions []string
	// Minutes is the look-back window (1..); default DefaultMinutes.
	Minutes int64
	Limit   int64
}

// CompatibilityItem is one dimension or metric and whether it can be combined.
type CompatibilityItem struct {
	APIName string `json:"apiName"`
	// Compatibility is "COMPATIBLE" or "INCOMPATIBLE".
	Compatibility string `json:"compatibility"`
}

// Compatibility is the result of CheckCompatibility.
type Compatibility struct {
	Dimensions []CompatibilityItem `json:"dimensions"`
	Metrics    []CompatibilityItem `json:"metrics"`
}

func clampLimit(l int64) int64 {
	switch {
	case l <= 0:
		return DefaultLimit
	case l > MaxLimit:
		return MaxLimit
	}
	return l
}

func names[T any](list []string, mk func(string) T) []T {
	out := make([]T, 0, len(list))
	for _, n := range list {
		out = append(out, mk(n))
	}
	return out
}

func toMetrics(list []string) []*analyticsdata.Metric {
	return names(list, func(n string) *analyticsdata.Metric { return &analyticsdata.Metric{Name: n} })
}

func toDimensions(list []string) []*analyticsdata.Dimension {
	return names(list, func(n string) *analyticsdata.Dimension { return &analyticsdata.Dimension{Name: n} })
}

func toFilter(filters []Filter) (*analyticsdata.FilterExpression, error) {
	var exprs []*analyticsdata.FilterExpression
	for _, f := range filters {
		if f.Dimension == "" {
			return nil, errors.New("ga4: filter dimension is required")
		}
		var mt string
		switch f.Op {
		case OpEquals:
			mt = "EXACT"
		case OpContains:
			mt = "CONTAINS"
		case OpBeginsWith:
			mt = "BEGINS_WITH"
		default:
			return nil, fmt.Errorf("ga4: unknown filter op %q", f.Op)
		}
		exprs = append(exprs, &analyticsdata.FilterExpression{Filter: &analyticsdata.Filter{
			FieldName:    f.Dimension,
			StringFilter: &analyticsdata.StringFilter{MatchType: mt, Value: f.Value},
		}})
	}
	switch len(exprs) {
	case 0:
		return nil, nil
	case 1:
		return exprs[0], nil
	}
	return &analyticsdata.FilterExpression{AndGroup: &analyticsdata.FilterExpressionList{Expressions: exprs}}, nil
}

func toOrderBys(ob []OrderBy, metrics, dims []string) ([]*analyticsdata.OrderBy, error) {
	var out []*analyticsdata.OrderBy
	for _, o := range ob {
		switch {
		case contains(metrics, o.Field):
			out = append(out, &analyticsdata.OrderBy{Desc: o.Desc, Metric: &analyticsdata.MetricOrderBy{MetricName: o.Field}})
		case contains(dims, o.Field):
			out = append(out, &analyticsdata.OrderBy{Desc: o.Desc, Dimension: &analyticsdata.DimensionOrderBy{DimensionName: o.Field}})
		default:
			return nil, fmt.Errorf("ga4: order-by field %q is not a requested metric or dimension", o.Field)
		}
	}
	return out, nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func toRows(dh []*analyticsdata.DimensionHeader, mh []*analyticsdata.MetricHeader, rows []*analyticsdata.Row) []map[string]string {
	out := make([]map[string]string, 0, len(rows))
	for _, r := range rows {
		m := make(map[string]string, len(dh)+len(mh))
		for i, v := range r.DimensionValues {
			if i < len(dh) {
				m[dh[i].Name] = v.Value
			}
		}
		for i, v := range r.MetricValues {
			if i < len(mh) {
				m[mh[i].Name] = v.Value
			}
		}
		out = append(out, m)
	}
	return out
}

// RunReport runs a core report (properties.runReport).
func (c *Client) RunReport(ctx context.Context, property string, opts ReportOptions) (*Report, error) {
	name, err := NormalizeProperty(property)
	if err != nil {
		return nil, err
	}
	if len(opts.Metrics) == 0 {
		return nil, errors.New("ga4: at least one metric is required")
	}
	start, end := opts.StartDate, opts.EndDate
	if start == "" {
		start = "7daysAgo"
	}
	if end == "" {
		end = "today"
	}
	filter, err := toFilter(opts.Filters)
	if err != nil {
		return nil, err
	}
	order, err := toOrderBys(opts.OrderBy, opts.Metrics, opts.Dimensions)
	if err != nil {
		return nil, err
	}
	limit := clampLimit(opts.Limit)
	req := &analyticsdata.RunReportRequest{
		Metrics:         toMetrics(opts.Metrics),
		Dimensions:      toDimensions(opts.Dimensions),
		DateRanges:      []*analyticsdata.DateRange{{StartDate: start, EndDate: end}},
		DimensionFilter: filter,
		OrderBys:        order,
		Limit:           limit,
	}
	resp, err := c.data.Properties.RunReport(name, req).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	rows := toRows(resp.DimensionHeaders, resp.MetricHeaders, resp.Rows)
	r := &Report{Rows: rows, RowCount: resp.RowCount, Truncated: int64(len(rows)) < resp.RowCount}
	if resp.Metadata != nil {
		r.CurrencyCode, r.TimeZone = resp.Metadata.CurrencyCode, resp.Metadata.TimeZone
	}
	return r, nil
}

// RunRealtimeReport runs a realtime report (properties.runRealtimeReport).
func (c *Client) RunRealtimeReport(ctx context.Context, property string, opts RealtimeOptions) (*Report, error) {
	name, err := NormalizeProperty(property)
	if err != nil {
		return nil, err
	}
	if len(opts.Metrics) == 0 {
		return nil, errors.New("ga4: at least one metric is required")
	}
	minutes := opts.Minutes
	if minutes <= 0 {
		minutes = DefaultMinutes
	}
	req := &analyticsdata.RunRealtimeReportRequest{
		Metrics:      toMetrics(opts.Metrics),
		Dimensions:   toDimensions(opts.Dimensions),
		MinuteRanges: []*analyticsdata.MinuteRange{{StartMinutesAgo: minutes - 1, EndMinutesAgo: 0}},
		Limit:        clampLimit(opts.Limit),
	}
	resp, err := c.data.Properties.RunRealtimeReport(name, req).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	rows := toRows(resp.DimensionHeaders, resp.MetricHeaders, resp.Rows)
	return &Report{Rows: rows, RowCount: resp.RowCount, Truncated: int64(len(rows)) < resp.RowCount}, nil
}

// CheckCompatibility tells which of the given dimensions and metrics can be
// combined in one report (properties.checkCompatibility).
func (c *Client) CheckCompatibility(ctx context.Context, property string, metrics, dimensions []string) (*Compatibility, error) {
	name, err := NormalizeProperty(property)
	if err != nil {
		return nil, err
	}
	resp, err := c.data.Properties.CheckCompatibility(name, &analyticsdata.CheckCompatibilityRequest{
		Metrics:    toMetrics(metrics),
		Dimensions: toDimensions(dimensions),
	}).Context(ctx).Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	out := &Compatibility{Dimensions: []CompatibilityItem{}, Metrics: []CompatibilityItem{}}
	for _, d := range resp.DimensionCompatibilities {
		if d.DimensionMetadata != nil {
			out.Dimensions = append(out.Dimensions, CompatibilityItem{APIName: d.DimensionMetadata.ApiName, Compatibility: d.Compatibility})
		}
	}
	for _, m := range resp.MetricCompatibilities {
		if m.MetricMetadata != nil {
			out.Metrics = append(out.Metrics, CompatibilityItem{APIName: m.MetricMetadata.ApiName, Compatibility: m.Compatibility})
		}
	}
	return out, nil
}
