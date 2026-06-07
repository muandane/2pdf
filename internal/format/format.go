package format

import (
	"fmt"
	"path/filepath"
	"strings"
)

type Kind int

const (
	KindMarkdown Kind = iota
	KindHTML
)

func Detect(path string) (Kind, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return KindMarkdown, nil
	case ".html", ".htm":
		return KindHTML, nil
	default:
		return 0, fmt.Errorf("unsupported extension %q", filepath.Ext(path))
	}
}

func OutputPDFPath(path string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + ".pdf"
}
