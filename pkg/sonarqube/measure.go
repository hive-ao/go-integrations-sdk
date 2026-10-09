// @author Seok Kyun. Choi.
// @since 2026-10-09
package sonarqube

import (
	"context"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// DefaultMetrics are the metrics GetMeasures requests when none are given.
var DefaultMetrics = []string{
	"coverage", "new_coverage", "new_lines_to_cover", "new_uncovered_lines",
	"bugs", "vulnerabilities", "code_smells", "duplicated_lines_density",
}

// Measure is a metric value. For new-code metrics the value comes from the
// period (period.value, or periods[0].value on older servers).
type Measure struct {
	Metric string `json:"metric"`
	Value  string `json:"value"`
}

type rawMeasure struct {
	Metric  string                   `json:"metric"`
	Value   string                   `json:"value"`
	Period  *struct{ Value string }  `json:"period"`
	Periods []struct{ Value string } `json:"periods"`
}

func (m rawMeasure) normalize() Measure {
	v := m.Value
	if v == "" && m.Period != nil {
		v = m.Period.Value
	}
	if v == "" && len(m.Periods) > 0 {
		v = m.Periods[0].Value
	}
	return Measure{Metric: m.Metric, Value: v}
}

// ComponentMeasures is a component with its measures.
type ComponentMeasures struct {
	Key      string    `json:"key"`
	Name     string    `json:"name"`
	Measures []Measure `json:"measures"`
}

// GetMeasures returns metric values of a project (GET api/measures/component).
// metrics empty means DefaultMetrics.
func (c *Client) GetMeasures(ctx context.Context, project string, scope Scope, metrics []string) (*ComponentMeasures, error) {
	if len(metrics) == 0 {
		metrics = DefaultMetrics
	}
	q := url.Values{"component": {project}, "metricKeys": {strings.Join(metrics, ",")}}
	scope.apply(q)
	var resp struct {
		Component struct {
			Key      string       `json:"key"`
			Name     string       `json:"name"`
			Measures []rawMeasure `json:"measures"`
		} `json:"component"`
	}
	if err := c.get(ctx, "/api/measures/component", q, &resp); err != nil {
		return nil, err
	}
	out := &ComponentMeasures{Key: resp.Component.Key, Name: resp.Component.Name, Measures: []Measure{}}
	for _, m := range resp.Component.Measures {
		out.Measures = append(out.Measures, m.normalize())
	}
	return out, nil
}

// CoverageFile is a file's coverage figures.
type CoverageFile struct {
	Key            string  `json:"key"`
	Path           string  `json:"path"`
	UncoveredLines int     `json:"uncoveredLines"`
	LinesToCover   int     `json:"linesToCover"`
	Coverage       float64 `json:"coverage"`
}

// CoverageFilesOptions selects ListCoverageFiles.
type CoverageFilesOptions struct {
	Project string
	Scope
	// NewCode ranks by new-code metrics (new_uncovered_lines …).
	NewCode bool
	// Limit defaults to 20, max 500.
	Limit int
}

// ListCoverageFiles returns files with uncovered lines, most uncovered first
// (GET api/measures/component_tree, qualifiers=FIL). Files with no
// uncovered lines are left out.
func (c *Client) ListCoverageFiles(ctx context.Context, opts CoverageFilesOptions) ([]CoverageFile, error) {
	limit := clampLimit(opts.Limit, 20, 500)
	pre := ""
	if opts.NewCode {
		pre = "new_"
	}
	uncovered, toCover, cov := pre+"uncovered_lines", pre+"lines_to_cover", pre+"coverage"
	var out []CoverageFile
	err := collectPages(limit, 500, func(page, size int) (int, int, error) {
		q := url.Values{
			"component":        {opts.Project},
			"metricKeys":       {strings.Join([]string{uncovered, toCover, cov}, ",")},
			"qualifiers":       {"FIL"},
			"strategy":         {"leaves"},
			"s":                {"metric"},
			"metricSort":       {uncovered},
			"metricSortFilter": {"withMeasuresOnly"},
			"asc":              {"false"},
			"p":                {strconv.Itoa(page)},
			"ps":               {strconv.Itoa(size)},
		}
		opts.Scope.apply(q)
		var resp struct {
			Paging     paging `json:"paging"`
			Components []struct {
				Key      string       `json:"key"`
				Path     string       `json:"path"`
				Measures []rawMeasure `json:"measures"`
			} `json:"components"`
		}
		if err := c.get(ctx, "/api/measures/component_tree", q, &resp); err != nil {
			return 0, 0, err
		}
		for _, comp := range resp.Components {
			f := CoverageFile{Key: comp.Key, Path: comp.Path}
			for _, rm := range comp.Measures {
				m := rm.normalize()
				switch m.Metric {
				case uncovered:
					f.UncoveredLines, _ = strconv.Atoi(m.Value)
				case toCover:
					f.LinesToCover, _ = strconv.Atoi(m.Value)
				case cov:
					f.Coverage, _ = strconv.ParseFloat(m.Value, 64)
				}
			}
			if f.UncoveredLines > 0 {
				out = append(out, f)
			}
		}
		return len(resp.Components), resp.Paging.Total, nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UncoveredLines > out[j].UncoveredLines })
	if len(out) > limit {
		out = out[:limit]
	}
	if out == nil {
		out = []CoverageFile{}
	}
	return out, nil
}
