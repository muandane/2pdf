package format_test

import (
	"testing"

	"github.com/muandane/2pdf/internal/format"
)

func TestDetectFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		want    format.Kind
		wantErr bool
	}{
		{name: "markdown md", path: "doc.md", want: format.KindMarkdown},
		{name: "markdown full extension", path: "doc.markdown", want: format.KindMarkdown},
		{name: "html", path: "page.html", want: format.KindHTML},
		{name: "htm", path: "page.htm", want: format.KindHTML},
		{name: "unsupported", path: "file.xyz", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := format.Detect(tt.path)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Detect() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("Detect() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOutputPDFPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "markdown", path: "doc.md", want: "doc.pdf"},
		{name: "nested", path: "notes/chapter.html", want: "notes/chapter.pdf"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := format.OutputPDFPath(tt.path); got != tt.want {
				t.Fatalf("OutputPDFPath() = %q, want %q", got, tt.want)
			}
		})
	}
}
