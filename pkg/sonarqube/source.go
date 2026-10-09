// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"context"
	"net/url"
	"strconv"
)

// UncoveredLine is a line a test never executed.
type UncoveredLine struct {
	Line int `json:"line"`
	// IsNew reports whether the line is in the new code period.
	IsNew bool `json:"isNew"`
}

// LinesOptions selects UncoveredLines.
type LinesOptions struct {
	Scope
	// From and To bound the line range (1-based, inclusive). Zero means unbounded.
	From int
	To   int
}

// UncoveredLines returns the executable lines with zero hits in a file
// (GET api/sources/lines, lineHits == 0). Source text is not returned.
func (c *Client) UncoveredLines(ctx context.Context, fileKey string, opts LinesOptions) ([]UncoveredLine, error) {
	q := url.Values{"key": {fileKey}}
	opts.Scope.apply(q)
	if opts.From > 0 {
		q.Set("from", strconv.Itoa(opts.From))
	}
	if opts.To > 0 {
		q.Set("to", strconv.Itoa(opts.To))
	}
	var resp struct {
		Sources []struct {
			Line     int  `json:"line"`
			LineHits *int `json:"lineHits"`
			IsNew    bool `json:"isNew"`
		} `json:"sources"`
	}
	if err := c.get(ctx, "/api/sources/lines", q, &resp); err != nil {
		return nil, err
	}
	out := []UncoveredLine{}
	for _, s := range resp.Sources {
		if s.LineHits != nil && *s.LineHits == 0 {
			out = append(out, UncoveredLine{Line: s.Line, IsNew: s.IsNew})
		}
	}
	return out, nil
}
