package blueprint

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/FurqanSoftware/goldmark-katex"
	"github.com/carlos7ags/folio/document"
	foliohtml "github.com/carlos7ags/folio/html"
	"github.com/carlos7ags/folio/layout"
	"github.com/muandane/2pdf/internal/format"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

//go:embed assets/default.css
var defaultCSS string

//go:embed assets/katex.min.css
var katexCSS string

type Blueprint struct {
	md goldmark.Markdown
}

func New() *Blueprint {
	return &Blueprint{
		md: goldmark.New(
			goldmark.WithExtensions(
				extension.GFM,
				&katex.Extender{},
			),
		),
	}
}

func (b *Blueprint) ConvertFile(path string) error {
	input, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	ext := filepath.Ext(path)
	pdf, err := b.Convert(input, ext)
	if err != nil {
		return err
	}

	out := format.OutputPDFPath(path)
	if err := os.WriteFile(out, pdf, 0o644); err != nil {
		return fmt.Errorf("write pdf: %w", err)
	}
	return nil
}

func (b *Blueprint) Convert(input []byte, ext string) ([]byte, error) {
	kind, err := format.Detect("file" + ext)
	if err != nil {
		return nil, err
	}

	var htmlDoc string
	switch kind {
	case format.KindMarkdown:
		htmlDoc, err = b.markdownToHTML(input)
	case format.KindHTML:
		htmlDoc, err = b.prepareHTML(input)
	default:
		return nil, fmt.Errorf("unsupported format")
	}
	if err != nil {
		return nil, err
	}

	return htmlToPDF(htmlDoc)
}

func (b *Blueprint) markdownToHTML(input []byte) (string, error) {
	var body bytes.Buffer
	if err := b.md.Convert(input, &body); err != nil {
		return "", fmt.Errorf("convert markdown: %w", err)
	}
	return wrapHTML(body.String()), nil
}

func (b *Blueprint) prepareHTML(input []byte) (string, error) {
	content := string(input)
	if strings.Contains(strings.ToLower(content), "<html") {
		return content, nil
	}
	return wrapHTML(content), nil
}

func wrapHTML(body string) string {
	return fmt.Sprintf(
		"<!DOCTYPE html><html><head><meta charset=\"utf-8\"><style>%s</style><style>%s</style></head><body>%s</body></html>",
		defaultCSS,
		katexCSS,
		body,
	)
}

func htmlToPDF(htmlDoc string) ([]byte, error) {
	result, err := foliohtml.ConvertFull(htmlDoc, nil)
	if err != nil {
		return nil, fmt.Errorf("convert html: %w", err)
	}

	doc := document.NewDocument(document.PageSizeA4)
	if pc := result.PageConfig; pc != nil && pc.HasMargins {
		doc.SetMargins(layout.Margins{
			Top:    pc.MarginTop,
			Right:  pc.MarginRight,
			Bottom: pc.MarginBottom,
			Left:   pc.MarginLeft,
		})
	}
	if result.MarginBoxes != nil {
		doc.SetMarginBoxes(result.MarginBoxes)
	}
	for _, e := range result.Elements {
		doc.Add(e)
	}

	var buf bytes.Buffer
	if _, err := doc.WriteTo(&buf); err != nil {
		return nil, fmt.Errorf("write pdf: %w", err)
	}
	return buf.Bytes(), nil
}
