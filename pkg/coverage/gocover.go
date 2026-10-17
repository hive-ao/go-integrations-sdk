// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"bufio"
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// goBlock matches "name.go:12.5,15.2 3 1" (start.col,end.col numStmt count).
var goBlock = regexp.MustCompile(`^(.+):(\d+)\.\d+,(\d+)\.\d+ \d+ (\d+)$`)

// parseGo reads a Go coverprofile. Every line of a block gets the block's
// count; a line shared by several blocks is executed when any of them ran,
// and file names are rewritten from "<module>/<dir>/<file>" to repo paths.
func parseGo(data []byte, opts ParseOptions) (*Report, error) {
	out := newReport(FormatGo)
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		m := goBlock.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("coverage: bad go coverprofile line %q", line)
		}
		start, _ := strconv.Atoi(m[2])
		end, _ := strconv.Atoi(m[3])
		count, _ := strconv.Atoi(m[4])
		file := goPath(m[1], opts)
		for n := start; n <= end; n++ {
			out.add(file, n, Line{Hits: count})
		}
	}
	return out, sc.Err()
}

// goPath maps an import-path style file name to a repository path.
func goPath(name string, opts ParseOptions) string {
	if opts.ModulePath != "" {
		if rest, ok := strings.CutPrefix(name, opts.ModulePath+"/"); ok {
			dir := strings.Trim(strings.ReplaceAll(opts.ModuleDir, "\\", "/"), "/")
			if dir != "" && dir != "." {
				rest = path.Join(dir, rest)
			}
			return rest
		}
	}
	return normalizePath(name, opts.Root)
}
