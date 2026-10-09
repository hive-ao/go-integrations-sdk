// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
)

// ParseOptions tunes Parse.
type ParseOptions struct {
	// Format forces a format. Empty detects it from the content.
	Format Format
	// Root is the absolute repository root; absolute paths in the report
	// (lcov, Cobertura sources) under it become relative.
	Root string
	// ModulePath is the Go module path (from go.mod). Go coverprofile files
	// are named "<module>/<dir>/<file>.go"; the prefix is replaced by ModuleDir.
	ModulePath string
	// ModuleDir is the directory of go.mod relative to the repository root
	// ("" or "." when go.mod is at the root).
	ModuleDir string
}

// ErrUnknownFormat is returned when the report content matches no supported format.
var ErrUnknownFormat = errors.New("coverage: unrecognized report format (want jacoco, cobertura, lcov or go)")

// Detect identifies the format of a report from its content.
func Detect(data []byte) (Format, error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	switch {
	case bytes.HasPrefix(trimmed, []byte("mode:")):
		return FormatGo, nil
	case bytes.HasPrefix(trimmed, []byte("<")):
		dec := xml.NewDecoder(bytes.NewReader(trimmed))
		for {
			tok, err := dec.Token()
			if err != nil {
				return "", ErrUnknownFormat
			}
			if se, ok := tok.(xml.StartElement); ok {
				switch se.Name.Local {
				case "report":
					return FormatJaCoCo, nil
				case "coverage":
					return FormatCobertura, nil
				}
				return "", ErrUnknownFormat
			}
		}
	case bytes.HasPrefix(trimmed, []byte("TN:")), bytes.HasPrefix(trimmed, []byte("SF:")):
		return FormatLcov, nil
	}
	return "", ErrUnknownFormat
}

// Parse parses a coverage report in any supported format.
func Parse(data []byte, opts ParseOptions) (*Report, error) {
	f := opts.Format
	if f == "" {
		var err error
		if f, err = Detect(data); err != nil {
			return nil, err
		}
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	switch f {
	case FormatJaCoCo:
		return parseJaCoCo(data)
	case FormatCobertura:
		return parseCobertura(data, opts)
	case FormatLcov:
		return parseLcov(data, opts)
	case FormatGo:
		return parseGo(data, opts)
	}
	return nil, fmt.Errorf("coverage: unknown format %q", f)
}

// decodeXML decodes data into v, tolerating DOCTYPE declarations that
// reference external DTDs (JaCoCo emits one) without fetching them.
func decodeXML(data []byte, v any) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("coverage: parse xml: %w", err)
	}
	return nil
}

// normalizePath converts a report path to a clean slash path relative to the root when possible.
func normalizePath(p, root string) string {
	p = strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
	if root != "" {
		root = strings.TrimRight(strings.ReplaceAll(root, "\\", "/"), "/")
		if rest, ok := strings.CutPrefix(p, root+"/"); ok {
			p = rest
		}
	}
	p = strings.TrimPrefix(p, "./")
	if !strings.HasPrefix(p, "/") && !(len(p) > 1 && p[1] == ':') {
		p = path.Clean(p)
	}
	return p
}
