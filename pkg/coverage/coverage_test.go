// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"os"
	"reflect"
	"testing"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDetect(t *testing.T) {
	for name, want := range map[string]Format{
		"jacoco.xml": FormatJaCoCo, "cobertura.xml": FormatCobertura, "lcov.info": FormatLcov, "cover.out": FormatGo,
	} {
		got, err := Detect(read(t, name))
		if err != nil || got != want {
			t.Errorf("Detect(%s) = %q, %v; want %q", name, got, err, want)
		}
	}
	for _, bad := range []string{"", "hello", "<html></html>", "<unclosed"} {
		if _, err := Detect([]byte(bad)); err == nil {
			t.Errorf("Detect(%q) accepted", bad)
		}
	}
	if _, err := Parse([]byte("x"), ParseOptions{Format: "bogus"}); err == nil {
		t.Error("unknown forced format accepted")
	}
}

func TestParseJaCoCo(t *testing.T) {
	r, err := Parse(read(t, "jacoco.xml"), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	g := r.Files["com/example/app/Greeter.java"]
	if g == nil || len(g.Lines) != 4 {
		t.Fatalf("files %v", r.Files)
	}
	if !g.Lines[5].Covered() || !g.Lines[6].Covered() || g.Lines[7].Covered() || g.Lines[9].Covered() {
		t.Errorf("lines %+v", g.Lines)
	}
	if l := g.Lines[6]; l.TotalBranches != 2 || l.MissedBranches != 1 {
		t.Errorf("branch %+v", l)
	}
	if r.Files["com/example/util/Strings.java"] == nil {
		t.Error("second package missing")
	}
}

func TestParseCobertura(t *testing.T) {
	r, err := Parse(read(t, "cobertura.xml"), ParseOptions{Root: "/work/repo"})
	if err != nil {
		t.Fatal(err)
	}
	f := r.Files["svc/app/main.py"]
	if f == nil {
		t.Fatalf("files %v", keys(r))
	}
	if len(f.Lines) != 3 || !f.Lines[2].Covered() || f.Lines[3].Covered() {
		t.Errorf("lines %+v", f.Lines)
	}
	if l := f.Lines[3]; l.TotalBranches != 2 || l.MissedBranches != 1 {
		t.Errorf("branch %+v", l)
	}
}

func TestParseLcov(t *testing.T) {
	r, err := Parse(read(t, "lcov.info"), ParseOptions{Root: "/work/repo"})
	if err != nil {
		t.Fatal(err)
	}
	f := r.Files["src/util.ts"]
	if f == nil || len(f.Lines) != 3 || !f.Lines[1].Covered() || f.Lines[3].Covered() {
		t.Fatalf("util %+v", f)
	}
	if l := f.Lines[3]; l.TotalBranches != 2 || l.MissedBranches != 2 {
		t.Errorf("branch %+v", l)
	}
	if l := f.Lines[2]; l.TotalBranches != 1 || l.MissedBranches != 0 {
		t.Errorf("branch %+v", l)
	}
	if r.Files["src/other.ts"] == nil {
		t.Errorf("files %v", keys(r))
	}
}

func TestParseGo(t *testing.T) {
	r, err := Parse(read(t, "cover.out"), ParseOptions{ModulePath: "github.com/acme/repo/svc", ModuleDir: "svc"})
	if err != nil {
		t.Fatal(err)
	}
	f := r.Files["svc/pkg/calc/calc.go"]
	if f == nil {
		t.Fatalf("files %v", keys(r))
	}
	// line 11 is shared by an uncovered and a covered block; 13 by a covered and an uncovered one.
	for n, want := range map[int]bool{5: true, 6: true, 7: true, 9: false, 10: false, 11: true, 12: true, 13: true, 14: false, 15: false} {
		if f.Lines[n].Covered() != want {
			t.Errorf("line %d covered = %v, want %v", n, !want, want)
		}
	}
	if _, err := Parse([]byte("mode: set\ngarbage"), ParseOptions{}); err == nil {
		t.Error("bad profile accepted")
	}
	r2, _ := Parse(read(t, "cover.out"), ParseOptions{})
	if r2.Files["github.com/acme/repo/svc/pkg/calc/calc.go"] == nil {
		t.Errorf("without module path the name stays: %v", keys(r2))
	}
}

func keys(r *Report) []string {
	var out []string
	for k := range r.Files {
		out = append(out, k)
	}
	return out
}

func TestSummary(t *testing.T) {
	r, _ := Parse(read(t, "jacoco.xml"), ParseOptions{})
	s := r.Summary()
	if s.Executable != 5 || s.Covered != 3 || s.Percent != 60 {
		t.Errorf("total %+v", s)
	}
	if s.Files[0].Path != "com/example/app/Greeter.java" || s.Files[0].Percent != 50 || s.Files[1].Percent != 100 {
		t.Errorf("order %+v", s.Files)
	}
	if empty := newReport("").Summary(); empty.Percent != 100 || len(empty.Files) != 0 {
		t.Errorf("empty %+v", empty)
	}
}

func TestMerge(t *testing.T) {
	a := newReport(FormatLcov)
	a.add("x.go", 1, Line{Hits: 0, TotalBranches: 2, MissedBranches: 2})
	b := newReport(FormatLcov)
	b.add("x.go", 1, Line{Hits: 3, TotalBranches: 2, MissedBranches: 1})
	b.add("y.go", 2, Line{Hits: 1})
	m := Merge(a, nil, b)
	if l := m.Files["x.go"].Lines[1]; l.Hits != 3 || l.MissedBranches != 1 || l.TotalBranches != 2 {
		t.Errorf("merged %+v", l)
	}
	if m.Format != FormatLcov || len(m.Files) != 2 {
		t.Errorf("merge %+v", m)
	}
}

func TestParseDiff(t *testing.T) {
	got := ParseDiff(string(read(t, "change.diff")))
	want := ChangedLines{
		"svc/pkg/calc/calc.go": {9, 10, 11, 16, 17},
		"README.md":            {1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRanges(t *testing.T) {
	if got := FormatRanges([]int{40, 12, 13, 14, 15, 13}); got != "12-15, 40" {
		t.Errorf("got %q", got)
	}
	if got := FormatRanges(nil); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestUncoveredChangesGo(t *testing.T) {
	r, _ := Parse(read(t, "cover.out"), ParseOptions{ModulePath: "github.com/acme/repo/svc", ModuleDir: "svc"})
	res := r.UncoveredChanges(ParseDiff(string(read(t, "change.diff"))))
	// changed 9,10,11,16,17: 9 and 10 uncovered; 11 covered; 16,17 not in report (non-executable).
	if res.ChangedExecutable != 3 || res.Uncovered != 2 || len(res.Files) != 1 {
		t.Fatalf("res %+v", res)
	}
	if f := res.Files[0]; f.Path != "svc/pkg/calc/calc.go" || f.Ranges != "9-10" {
		t.Errorf("file %+v", f)
	}
	if res.Coverage < 33.3 || res.Coverage > 33.4 {
		t.Errorf("coverage %v", res.Coverage)
	}
	if !reflect.DeepEqual(res.UnmatchedFiles, []string{"README.md"}) {
		t.Errorf("unmatched %v", res.UnmatchedFiles)
	}
}

func TestUncoveredChangesSuffixMatchJaCoCo(t *testing.T) {
	r, _ := Parse(read(t, "jacoco.xml"), ParseOptions{})
	res := r.UncoveredChanges(ChangedLines{
		"svc/src/main/java/com/example/app/Greeter.java":   {6, 7, 9, 100},
		"svc/src/main/java/com/example/other/Greeter.java": {7},
	})
	if res.Uncovered != 2 || res.ChangedExecutable != 3 || res.Files[0].Ranges != "7, 9" {
		t.Errorf("res %+v", res)
	}
	if len(res.UnmatchedFiles) != 1 {
		t.Errorf("unmatched %v", res.UnmatchedFiles)
	}
}

func TestBestMatchAmbiguous(t *testing.T) {
	if _, ok := bestMatch("A.java", []string{"x/A.java", "y/A.java"}); ok {
		t.Error("ambiguous suffix matched")
	}
	if got, ok := bestMatch("x/A.java", []string{"x/A.java", "y/x/A.java"}); !ok || got != "x/A.java" {
		t.Errorf("got %q %v", got, ok)
	}
	if _, ok := bestMatch("A.java", []string{"BA.java"}); ok {
		t.Error("non-boundary suffix matched")
	}
}

func TestRelocate(t *testing.T) {
	r, _ := Parse(read(t, "jacoco.xml"), ParseOptions{})
	out := r.Relocate([]string{"svc/src/main/java/com/example/app/Greeter.java", "README.md"})
	if out.Files["svc/src/main/java/com/example/app/Greeter.java"] == nil || out.Files["com/example/util/Strings.java"] == nil {
		t.Errorf("files %v", keys(out))
	}
}
