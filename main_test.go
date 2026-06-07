package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCLIRequiresFileArgument(t *testing.T) {
	t.Parallel()

	cmd := exec.Command("go", "run", ".")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected error, got output: %s", out)
	}
}

func TestCLIConvertsMarkdownFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	src := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(src, []byte("# Hello\n\nWorld\n"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	cmd := exec.Command("go", "run", ".", src)
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run cli: %v\n%s", err, out)
	}

	outPDF := filepath.Join(dir, "doc.pdf")
	if _, err := os.Stat(outPDF); err != nil {
		t.Fatalf("expected output pdf: %v", err)
	}
}
