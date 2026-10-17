// @author Seok Kyun. Choi.
// @since 2026-10-09
package youtube

import (
	"context"
	"strings"
	"time"
)

// ReportOptions describes a YouTube Analytics reports.query request. Metric,
// dimension, filter and sort names are the API's own (views,
// estimatedMinutesWatched, averageViewDuration, subscribersGained, likes,
// insightTrafficSourceType, country, deviceType, day, video …).
type ReportOptions struct {
	// Metrics is required (e.g. views, estimatedMinutesWatched).
	Metrics    []string
	Dimensions []string
	// Start and End are YYYY-MM-DD. Defaults: the last 28 days ending today.
	Start string
	End   string
	// Video restricts the report to one video (filter video==ID).
	Video string
	// Filters is the API filters string (e.g. "country==KR"); joined with Video by ";".
	Filters string
	// Sort is a comma-separated list, "-" prefix for descending (e.g. "-views").
	Sort string
	// Limit defaults to 100, max 1000.
	Limit int
}

// ReportColumn describes a result column.
type ReportColumn struct {
	Name string `json:"name"`
	Type string `json:"type"` // DIMENSION or METRIC
}

// Report is a reports.query result.
type Report struct {
	Columns  []ReportColumn `json:"columns"`
	Rows     [][]any        `json:"rows"`
	RowCount int            `json:"rowCount"`
	// Truncated reports that the Limit was reached and more rows may exist.
	Truncated bool `json:"truncated"`
}

// RunReport queries YouTube Analytics for the authorized user's channel
// (youtubeAnalytics reports.query; separate quota from the Data API).
func (c *Client) RunReport(ctx context.Context, opts ReportOptions) (*Report, error) {
	if len(opts.Metrics) == 0 {
		return nil, &APIError{StatusCode: 400, Reason: "invalid_argument", Message: "at least one metric is required"}
	}
	limit := clampLimit(opts.Limit, 100, 1000)
	end, start := opts.End, opts.Start
	today := time.Now().UTC()
	if end == "" {
		end = today.Format("2006-01-02")
	}
	if start == "" {
		start = today.AddDate(0, 0, -28).Format("2006-01-02")
	}
	filters := []string{}
	if opts.Video != "" {
		filters = append(filters, "video=="+opts.Video)
	}
	if opts.Filters != "" {
		filters = append(filters, opts.Filters)
	}
	call := c.analytics.Reports.Query().Ids("channel==MINE").StartDate(start).EndDate(end).
		Metrics(strings.Join(opts.Metrics, ",")).MaxResults(int64(limit)).Context(ctx)
	if len(opts.Dimensions) > 0 {
		call = call.Dimensions(strings.Join(opts.Dimensions, ","))
	}
	if len(filters) > 0 {
		call = call.Filters(strings.Join(filters, ";"))
	}
	if opts.Sort != "" {
		call = call.Sort(opts.Sort)
	}
	resp, err := call.Do()
	if err != nil {
		return nil, wrapErr(err)
	}
	rep := &Report{Columns: []ReportColumn{}, Rows: resp.Rows, RowCount: len(resp.Rows)}
	if rep.Rows == nil {
		rep.Rows = [][]any{}
	}
	for _, h := range resp.ColumnHeaders {
		rep.Columns = append(rep.Columns, ReportColumn{Name: h.Name, Type: h.ColumnType})
	}
	rep.Truncated = rep.RowCount >= limit
	return rep, nil
}
