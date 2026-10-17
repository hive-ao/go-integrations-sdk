// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import "encoding/xml"

type jacocoLine struct {
	Nr int `xml:"nr,attr"`
	MI int `xml:"mi,attr"`
	CI int `xml:"ci,attr"`
	MB int `xml:"mb,attr"`
	CB int `xml:"cb,attr"`
}

type jacocoPackage struct {
	Name        string `xml:"name,attr"`
	Sourcefiles []struct {
		Name  string       `xml:"name,attr"`
		Lines []jacocoLine `xml:"line"`
	} `xml:"sourcefile"`
}

type jacocoGroup struct {
	Packages []jacocoPackage `xml:"package"`
	Groups   []jacocoGroup   `xml:"group"`
}

type jacocoReport struct {
	XMLName xml.Name `xml:"report"`
	jacocoGroup
}

// parseJaCoCo reads a JaCoCo XML report. Paths are "<package>/<sourcefile>"
// (for example "com/foo/Bar.java"); Relocate or suffix matching maps them to
// the source root. A line counts as executed when ci (covered instructions) > 0.
func parseJaCoCo(data []byte) (*Report, error) {
	var rep jacocoReport
	if err := decodeXML(data, &rep); err != nil {
		return nil, err
	}
	out := newReport(FormatJaCoCo)
	var walk func(g jacocoGroup)
	walk = func(g jacocoGroup) {
		for _, p := range g.Packages {
			for _, sf := range p.Sourcefiles {
				file := sf.Name
				if p.Name != "" {
					file = p.Name + "/" + sf.Name
				}
				for _, l := range sf.Lines {
					out.add(file, l.Nr, Line{Hits: l.CI, TotalBranches: l.MB + l.CB, MissedBranches: l.MB})
				}
			}
		}
		for _, sub := range g.Groups {
			walk(sub)
		}
	}
	walk(rep.jacocoGroup)
	return out, nil
}
