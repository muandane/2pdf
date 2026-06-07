package blueprint_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"
	"github.com/muandane/2pdf/internal/blueprint"
)

func extractPDFText(t *testing.T, pdf []byte) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "out.pdf")
	if err := os.WriteFile(path, pdf, 0o644); err != nil {
		t.Fatalf("write pdf: %v", err)
	}

	r, err := reader.Load(path)
	if err != nil {
		t.Fatalf("load pdf: %v", err)
	}
	page, err := r.Page(0)
	if err != nil {
		t.Fatalf("page 0: %v", err)
	}
	text, err := page.ExtractText()
	if err != nil {
		t.Fatalf("extract text: %v", err)
	}
	return text
}

func TestConvertHeadings(t *testing.T) {
	t.Parallel()

	bp := blueprint.New()
	pdf, err := bp.Convert([]byte("# H1\n## H2\n### H3\n"), ".md")
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	text := extractPDFText(t, pdf)
	for _, want := range []string{"H1", "H2", "H3"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF text %q missing %q", text, want)
		}
	}
}

func TestConvertUnorderedList(t *testing.T) {
	t.Parallel()

	bp := blueprint.New()
	pdf, err := bp.Convert([]byte("- a\n- b\n- c\n"), ".md")
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	text := extractPDFText(t, pdf)
	for _, want := range []string{"a", "b", "c"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF text %q missing %q", text, want)
		}
	}
}

func TestConvertOrderedList(t *testing.T) {
	t.Parallel()

	bp := blueprint.New()
	pdf, err := bp.Convert([]byte("1. first\n2. second\n"), ".md")
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	text := extractPDFText(t, pdf)
	for _, want := range []string{"first", "second"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF text %q missing %q", text, want)
		}
	}
}

func TestConvertGFMTable(t *testing.T) {
	t.Parallel()

	bp := blueprint.New()
	src := "| Col | Val |\n| --- | --- |\n| x | 1 |\n"
	pdf, err := bp.Convert([]byte(src), ".md")
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	text := extractPDFText(t, pdf)
	for _, want := range []string{"COL", "VAL", "x", "1"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF text %q missing %q", text, want)
		}
	}
}

func TestConvertInlineKaTeX(t *testing.T) {
	t.Parallel()

	bp := blueprint.New()
	pdf, err := bp.Convert([]byte("Energy $E=mc^2$ formula\n"), ".md")
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if len(pdf) == 0 {
		t.Fatal("Convert() returned empty PDF")
	}
	text := extractPDFText(t, pdf)
	if !strings.Contains(text, "Energy") {
		t.Fatalf("PDF text %q missing Energy", text)
	}
}

func TestConvertBlockKaTeX(t *testing.T) {
	t.Parallel()

	bp := blueprint.New()
	pdf, err := bp.Convert([]byte("$$\n\\pi r^2\n$$\n"), ".md")
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if len(pdf) == 0 {
		t.Fatal("Convert() returned empty PDF")
	}
}

func TestConvertHTMLFragment(t *testing.T) {
	t.Parallel()

	bp := blueprint.New()
	pdf, err := bp.Convert([]byte("<h1>Title</h1><p>Body</p>"), ".html")
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	text := extractPDFText(t, pdf)
	for _, want := range []string{"Title", "Body"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PDF text %q missing %q", text, want)
		}
	}
}

func TestConvertFileWritesSiblingPDF(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	src := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(src, []byte("# Hello\n"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	bp := blueprint.New()
	if err := bp.ConvertFile(src); err != nil {
		t.Fatalf("ConvertFile() error = %v", err)
	}

	out := filepath.Join(dir, "doc.pdf")
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("expected output pdf: %v", err)
	}
}
