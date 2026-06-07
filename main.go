package main

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/muandane/2pdf/internal/blueprint"
	"github.com/spf13/cobra"
)

// Set at link time via -ldflags (see Makefile build-prod).
var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

func main() {
	cmd := newRootCommand()
	if err := fang.Execute(
		context.Background(),
		cmd,
		fang.WithVersion(version+" ("+commit+", "+buildDate+")"),
	); err != nil {
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "2pdf [file...]",
		Short: "Convert Markdown or HTML files to PDF",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			bp := blueprint.New()
			for _, path := range args {
				if err := bp.ConvertFile(path); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
