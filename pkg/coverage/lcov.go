// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"bufio"
	"bytes"
	"strconv"
	"strings"
)

// parseLcov reads an lcov tracefile (SF, DA, BRDA records).
func parseLcov(data []byte, opts ParseOptions) (*Report, error) {
	out := newReport(FormatLcov)
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	file := ""
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, "SF:"):
			file = normalizePath(line[3:], opts.Root)
		case line == "end_of_record":
			file = ""
		case file == "":
		case strings.HasPrefix(line, "DA:"):
			f := strings.Split(line[3:], ",")
			if len(f) < 2 {
				continue
			}
			n, err1 := strconv.Atoi(f[0])
			hits, err2 := strconv.ParseFloat(f[1], 64)
			if err1 != nil || err2 != nil {
				continue
			}
			out.add(file, n, Line{Hits: int(hits)})
		case strings.HasPrefix(line, "BRDA:"):
			f := strings.Split(line[5:], ",")
			if len(f) < 4 {
				continue
			}
			n, err := strconv.Atoi(f[0])
			if err != nil {
				continue
			}
			l := Line{TotalBranches: 1}
			if f[3] == "-" || f[3] == "0" {
				l.MissedBranches = 1
			}
			// BRDA lines are branch-only; fold into the DA line without touching hits.
			fc := out.Files[file]
			if fc == nil {
				fc = &FileCoverage{Path: file, Lines: map[int]Line{}}
				out.Files[file] = fc
			}
			cur := fc.Lines[n]
			cur.TotalBranches += l.TotalBranches
			cur.MissedBranches += l.MissedBranches
			fc.Lines[n] = cur
		}
	}
	return out, sc.Err()
}
