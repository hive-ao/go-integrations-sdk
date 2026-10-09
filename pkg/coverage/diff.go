// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"bufio"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ChangedLines maps a repository-relative file to the added or modified
// line numbers (new-file numbering).
type ChangedLines map[string][]int

var hunkHeader = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// ParseDiff reads `git diff --unified=0` text and returns the added or
// modified lines of each file. Deleted files and pure deletions contribute nothing.
// To cover committed and uncommitted work together with consistent line
// numbers, diff the merge base against the working tree
// (`git diff --unified=0 $(git merge-base <base> HEAD)`).
func ParseDiff(diff string) ChangedLines {
	out := ChangedLines{}
	sc := bufio.NewScanner(strings.NewReader(diff))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	file := ""
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "+++ "):
			p := strings.TrimSpace(line[4:])
			p = strings.Trim(p, "\"")
			if p == "/dev/null" {
				file = ""
				continue
			}
			file = strings.TrimPrefix(p, "b/")
		case strings.HasPrefix(line, "@@") && file != "":
			m := hunkHeader.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			start, _ := strconv.Atoi(m[1])
			count := 1
			if m[2] != "" {
				count, _ = strconv.Atoi(m[2])
			}
			for i := 0; i < count; i++ {
				out[file] = append(out[file], start+i)
			}
		}
	}
	return out
}

// LineRange is an inclusive run of line numbers.
type LineRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Ranges folds sorted-or-not line numbers into inclusive runs.
func Ranges(lines []int) []LineRange {
	ls := append([]int(nil), lines...)
	sort.Ints(ls)
	var out []LineRange
	for _, n := range ls {
		if k := len(out); k > 0 && n <= out[k-1].End+1 {
			if n > out[k-1].End {
				out[k-1].End = n
			}
			continue
		}
		out = append(out, LineRange{n, n})
	}
	return out
}

// FormatRanges renders lines as "12-15, 40".
func FormatRanges(lines []int) string {
	parts := []string{}
	for _, r := range Ranges(lines) {
		if r.Start == r.End {
			parts = append(parts, strconv.Itoa(r.Start))
		} else {
			parts = append(parts, strconv.Itoa(r.Start)+"-"+strconv.Itoa(r.End))
		}
	}
	return strings.Join(parts, ", ")
}

// FileChange is the uncovered part of one changed file.
type FileChange struct {
	Path string `json:"path"`
	// ChangedExecutable counts changed lines that can execute (present in the report).
	ChangedExecutable int `json:"changedExecutable"`
	// UncoveredLines are changed executable lines no test ran.
	UncoveredLines []int  `json:"uncoveredLines"`
	Ranges         string `json:"ranges"`
}

// ChangesResult is the intersection of changed lines and uncovered lines.
type ChangesResult struct {
	// Files lists only files with uncovered changed lines, most uncovered first.
	Files             []FileChange `json:"files"`
	ChangedExecutable int          `json:"changedExecutable"`
	Uncovered         int          `json:"uncovered"`
	// Coverage is the percentage of changed executable lines that ran (100 when there are none).
	Coverage float64 `json:"coverage"`
	// UnmatchedFiles are changed files with no entry in the report (not built into
	// the report, not source, or never loaded by any test).
	UnmatchedFiles []string `json:"unmatchedFiles"`
}

// UncoveredChanges returns the changed lines that are executable but were
// not executed. Changed files are matched to report files by path suffix, so
// JaCoCo package paths and module-relative paths resolve without a source root.
func (r *Report) UncoveredChanges(changed ChangedLines) *ChangesResult {
	res := &ChangesResult{Files: []FileChange{}, UnmatchedFiles: []string{}}
	reportPaths := make([]string, 0, len(r.Files))
	for p := range r.Files {
		reportPaths = append(reportPaths, p)
	}
	paths := make([]string, 0, len(changed))
	for p := range changed {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		rp, ok := bestMatch(p, reportPaths)
		if !ok {
			res.UnmatchedFiles = append(res.UnmatchedFiles, p)
			continue
		}
		fc := r.Files[rp]
		fch := FileChange{Path: p}
		seen := map[int]bool{}
		for _, n := range changed[p] {
			if seen[n] {
				continue
			}
			seen[n] = true
			l, exec := fc.Lines[n]
			if !exec {
				continue
			}
			fch.ChangedExecutable++
			if !l.Covered() {
				fch.UncoveredLines = append(fch.UncoveredLines, n)
			}
		}
		res.ChangedExecutable += fch.ChangedExecutable
		res.Uncovered += len(fch.UncoveredLines)
		if len(fch.UncoveredLines) > 0 {
			sort.Ints(fch.UncoveredLines)
			fch.Ranges = FormatRanges(fch.UncoveredLines)
			res.Files = append(res.Files, fch)
		}
	}
	sort.SliceStable(res.Files, func(i, j int) bool { return len(res.Files[i].UncoveredLines) > len(res.Files[j].UncoveredLines) })
	res.Coverage = percent(res.ChangedExecutable-res.Uncovered, res.ChangedExecutable)
	return res
}
