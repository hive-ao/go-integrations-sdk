// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"encoding/xml"
	"regexp"
	"strconv"
	"strings"
)

var condCoverage = regexp.MustCompile(`\((\d+)/(\d+)\)`)

type coberturaReport struct {
	XMLName xml.Name `xml:"coverage"`
	Sources []string `xml:"sources>source"`
	Classes []struct {
		Filename string `xml:"filename,attr"`
		Lines    []struct {
			Number    int    `xml:"number,attr"`
			Hits      int    `xml:"hits,attr"`
			Branch    string `xml:"branch,attr"`
			Condition string `xml:"condition-coverage,attr"`
		} `xml:"lines>line"`
	} `xml:"packages>package>classes>class"`
}

// parseCobertura reads a Cobertura XML report. Only class-level <lines> are
// read (method-level lines duplicate them). When the report names exactly one
// source directory it is prepended to class filenames, made relative to opts.Root.
func parseCobertura(data []byte, opts ParseOptions) (*Report, error) {
	var rep coberturaReport
	if err := decodeXML(data, &rep); err != nil {
		return nil, err
	}
	prefix := ""
	if len(rep.Sources) == 1 {
		src := normalizePath(rep.Sources[0], opts.Root)
		if src != "." && !strings.HasPrefix(src, "/") && !(len(src) > 1 && src[1] == ':') {
			prefix = src + "/"
		}
	}
	out := newReport(FormatCobertura)
	for _, c := range rep.Classes {
		file := normalizePath(prefix+c.Filename, opts.Root)
		for _, l := range c.Lines {
			line := Line{Hits: l.Hits}
			if m := condCoverage.FindStringSubmatch(l.Condition); m != nil {
				covered, _ := strconv.Atoi(m[1])
				total, _ := strconv.Atoi(m[2])
				line.TotalBranches, line.MissedBranches = total, total-covered
			}
			out.add(file, l.Number, line)
		}
	}
	return out, nil
}
