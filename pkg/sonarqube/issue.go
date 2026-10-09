// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// Impact is a clean-code impact of an issue or rule (SonarQube 10.x+).
type Impact struct {
	SoftwareQuality string `json:"softwareQuality"`
	Severity        string `json:"severity"`
}

// TextRange is the line span of an issue.
type TextRange struct {
	StartLine int `json:"startLine"`
	EndLine   int `json:"endLine"`
}

// Issue is a normalized SonarQube issue. Severity is the highest
// impacts[].severity (HIGH/MEDIUM/LOW …) when the server reports impacts,
// otherwise the legacy severity (BLOCKER/CRITICAL/MAJOR/MINOR/INFO).
type Issue struct {
	Key       string    `json:"key"`
	Rule      string    `json:"rule"`
	Severity  string    `json:"severity"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	Component string    `json:"component"`
	Line      int       `json:"line,omitempty"`
	TextRange TextRange `json:"textRange"`
	Effort    string    `json:"effort,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	Impacts   []Impact  `json:"impacts,omitempty"`
	Created   string    `json:"creationDate,omitempty"`
}

// IssueList is a page-limited issue search result.
type IssueList struct {
	Issues []Issue `json:"issues"`
	// Total is the server-side match count.
	Total     int  `json:"total"`
	Truncated bool `json:"truncated"`
}

// IssuesOptions filters ListIssues. Unresolved issues only.
type IssuesOptions struct {
	Project string
	Scope
	// NewCode restricts to the new code period.
	NewCode bool
	// Severities accepts impact severities (LOW, MEDIUM, HIGH) and legacy
	// severities (INFO, MINOR, MAJOR, CRITICAL, BLOCKER); each is sent to the
	// matching API parameter (impactSeverities / severities).
	Severities []string
	// Types: BUG, VULNERABILITY, CODE_SMELL.
	Types []string
	// File restricts to one file path within the project.
	File string
	// Limit defaults to 50, max 500.
	Limit int
}

var legacySeverities = map[string]bool{"INFO": true, "MINOR": true, "MAJOR": true, "CRITICAL": true, "BLOCKER": true}

var severityRank = map[string]int{
	"INFO": 1, "LOW": 2, "MINOR": 2, "MEDIUM": 3, "MAJOR": 3, "HIGH": 4, "CRITICAL": 4, "BLOCKER": 5,
}

// normalizeSeverity prefers the highest impact severity over the legacy one.
func normalizeSeverity(legacy string, impacts []Impact) string {
	best, rank := "", 0
	for _, im := range impacts {
		if r := severityRank[strings.ToUpper(im.Severity)]; r > rank {
			best, rank = strings.ToUpper(im.Severity), r
		}
	}
	if best != "" {
		return best
	}
	return legacy
}

// ListIssues searches unresolved issues (GET api/issues/search), up to
// Limit items, paging as needed. On Cloud the organization is added.
func (c *Client) ListIssues(ctx context.Context, opts IssuesOptions) (*IssueList, error) {
	limit := clampLimit(opts.Limit, 50, 500)
	out := &IssueList{Issues: []Issue{}}
	err := collectPages(limit, 500, func(page, size int) (int, int, error) {
		q := url.Values{
			"componentKeys": {opts.Project},
			"resolved":      {"false"},
			"p":             {strconv.Itoa(page)},
			"ps":            {strconv.Itoa(size)},
		}
		opts.Scope.apply(q)
		c.withOrg(q)
		if opts.NewCode {
			q.Set("inNewCodePeriod", "true")
		}
		var legacy, impact []string
		for _, s := range opts.Severities {
			s = strings.ToUpper(strings.TrimSpace(s))
			switch {
			case s == "":
			case legacySeverities[s]:
				legacy = append(legacy, s)
			default:
				impact = append(impact, s)
			}
		}
		if len(legacy) > 0 {
			q.Set("severities", strings.Join(legacy, ","))
		}
		if len(impact) > 0 {
			q.Set("impactSeverities", strings.Join(impact, ","))
		}
		if len(opts.Types) > 0 {
			q.Set("types", strings.ToUpper(strings.Join(opts.Types, ",")))
		}
		if opts.File != "" {
			q.Set("files", opts.File)
		}
		var resp struct {
			Paging paging `json:"paging"`
			Issues []struct {
				Issue
				LegacySeverity string `json:"severity"`
			} `json:"issues"`
		}
		if err := c.get(ctx, "/api/issues/search", q, &resp); err != nil {
			return 0, 0, err
		}
		out.Total = resp.Paging.Total
		for _, raw := range resp.Issues {
			is := raw.Issue
			is.Severity = normalizeSeverity(raw.LegacySeverity, is.Impacts)
			if is.Line == 0 {
				is.Line = is.TextRange.StartLine
			}
			out.Issues = append(out.Issues, is)
		}
		return len(resp.Issues), resp.Paging.Total, nil
	})
	if err != nil {
		return nil, err
	}
	if len(out.Issues) > limit {
		out.Issues = out.Issues[:limit]
	}
	out.Truncated = out.Total > len(out.Issues)
	return out, nil
}
