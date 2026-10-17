// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"sort"
	"strings"
)

// Format is a coverage report format.
type Format string

const (
	FormatJaCoCo    Format = "jacoco"
	FormatCobertura Format = "cobertura"
	FormatLcov      Format = "lcov"
	FormatGo        Format = "go"
)

// Line is the coverage of one executable line. Lines that cannot execute
// (comments, declarations) are absent from the report and from FileCoverage.
type Line struct {
	// Hits is the execution count (instruction count for JaCoCo). Zero means not executed.
	Hits int `json:"hits"`
	// TotalBranches and MissedBranches are set when the report carries branch data.
	TotalBranches  int `json:"totalBranches,omitempty"`
	MissedBranches int `json:"missedBranches,omitempty"`
}

// Covered reports whether the line was executed.
func (l Line) Covered() bool { return l.Hits > 0 }

// FileCoverage is the line coverage of one source file.
type FileCoverage struct {
	Path  string       `json:"path"`
	Lines map[int]Line `json:"-"`
}

// Report is a parsed coverage report. File paths are slash-separated and, as
// far as the report allows, relative to the repository root.
type Report struct {
	Format Format
	Files  map[string]*FileCoverage
}

func newReport(f Format) *Report { return &Report{Format: f, Files: map[string]*FileCoverage{}} }

// add records a line of a file, summing hits and branch data of repeated lines.
func (r *Report) add(path string, line int, l Line) {
	fc := r.Files[path]
	if fc == nil {
		fc = &FileCoverage{Path: path, Lines: map[int]Line{}}
		r.Files[path] = fc
	}
	if old, ok := fc.Lines[line]; ok {
		l = mergeLine(old, l)
	}
	fc.Lines[line] = l
}

// mergeLine sums hits and keeps the best branch coverage of two observations of one line.
func mergeLine(a, b Line) Line {
	out := Line{Hits: a.Hits + b.Hits}
	switch {
	case a.TotalBranches == 0:
		out.TotalBranches, out.MissedBranches = b.TotalBranches, b.MissedBranches
	case b.TotalBranches == 0:
		out.TotalBranches, out.MissedBranches = a.TotalBranches, a.MissedBranches
	default:
		out.TotalBranches = max(a.TotalBranches, b.TotalBranches)
		out.MissedBranches = min(a.MissedBranches, b.MissedBranches)
	}
	return out
}

// Merge combines reports (for example one per module) into one. Format is
// taken from the first report.
func Merge(reports ...*Report) *Report {
	out := newReport("")
	for i, r := range reports {
		if r == nil {
			continue
		}
		if i == 0 || out.Format == "" {
			out.Format = r.Format
		}
		for path, fc := range r.Files {
			for n, l := range fc.Lines {
				out.add(path, n, l)
			}
		}
	}
	return out
}

// FileSummary is the line coverage of one file.
type FileSummary struct {
	Path       string  `json:"path"`
	Executable int     `json:"executable"`
	Covered    int     `json:"covered"`
	Percent    float64 `json:"percent"`
}

// Summary is overall and per-file line coverage.
type Summary struct {
	Executable int     `json:"executable"`
	Covered    int     `json:"covered"`
	Percent    float64 `json:"percent"`
	// Files are ordered lowest coverage first, then by most uncovered lines.
	Files []FileSummary `json:"files"`
}

func percent(covered, total int) float64 {
	if total == 0 {
		return 100
	}
	return float64(covered) * 100 / float64(total)
}

// Summary computes line coverage totals and per-file figures.
func (r *Report) Summary() *Summary {
	s := &Summary{Files: []FileSummary{}}
	for path, fc := range r.Files {
		fs := FileSummary{Path: path, Executable: len(fc.Lines)}
		for _, l := range fc.Lines {
			if l.Covered() {
				fs.Covered++
			}
		}
		fs.Percent = percent(fs.Covered, fs.Executable)
		s.Executable += fs.Executable
		s.Covered += fs.Covered
		s.Files = append(s.Files, fs)
	}
	s.Percent = percent(s.Covered, s.Executable)
	sort.Slice(s.Files, func(i, j int) bool {
		a, b := s.Files[i], s.Files[j]
		if a.Percent != b.Percent {
			return a.Percent < b.Percent
		}
		if ua, ub := a.Executable-a.Covered, b.Executable-b.Covered; ua != ub {
			return ua > ub
		}
		return a.Path < b.Path
	})
	return s
}

// pathMatches reports whether a and b name the same file where one is a
// path-boundary suffix of the other ("com/foo/A.java" vs "svc/src/main/java/com/foo/A.java").
// It returns the length of the shorter path as the match strength; an exact match is strongest.
func pathMatches(a, b string) (int, bool) {
	if a == b {
		return 1 << 30, true // an exact match always beats a suffix match
	}
	if strings.HasSuffix(b, "/"+a) {
		return len(a), true
	}
	if strings.HasSuffix(a, "/"+b) {
		return len(b), true
	}
	return 0, false
}

// bestMatch returns the candidate that matches path with the longest shared
// suffix. ok is false when none matches or the best strength is shared by
// several different candidates.
func bestMatch(path string, candidates []string) (string, bool) {
	best, strength, ties := "", 0, 0
	for _, c := range candidates {
		n, ok := pathMatches(path, c)
		switch {
		case !ok:
		case n > strength:
			best, strength, ties = c, n, 1
		case n == strength:
			ties++
		}
	}
	return best, ties == 1
}

// Relocate renames report files to the matching entry of repoFiles (for
// example the output of `git ls-files`), so that JaCoCo's package-relative
// paths or module-relative paths become repository-relative. Ambiguous or
// unmatched files keep their path.
func (r *Report) Relocate(repoFiles []string) *Report {
	out := newReport(r.Format)
	for path, fc := range r.Files {
		target := path
		if m, ok := bestMatch(path, repoFiles); ok {
			target = m
		}
		for n, l := range fc.Lines {
			out.add(target, n, l)
		}
	}
	return out
}
