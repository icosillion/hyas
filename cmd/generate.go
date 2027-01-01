package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/icosillion/hyas/pkg/ui"
	"github.com/spf13/cobra"
)

var (
	outputDir      string
	forceOverwrite bool
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate starlark configuration from an existing database",
	Long:  `Connect to a database defined by --dsn or HYAS_DSN and generate a Starlark configuration file representing its current schema.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		p := Printer()

		// 1. Connect to database and get current state
		db, current, err := fetchCurrentSchema(ctx, p, resolveDSN())
		if err != nil {
			return err
		}
		defer db.Close()

		if outputDir == "" {
			fmt.Fprintln(p.Out, current.ToStarlark())
			return nil
		}

		// Write each table to a separate file
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}

		var created, overwritten, skipped int

		writeSchemaFile := func(filename, content string) error {
			if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
				return fmt.Errorf("failed to create directory for %s: %w", filename, err)
			}

			_, statErr := os.Stat(filename)
			exists := statErr == nil
			if statErr != nil && !os.IsNotExist(statErr) {
				return fmt.Errorf("failed to check file %s: %w", filename, statErr)
			}

			if exists && !forceOverwrite {
				skipped++
				fmt.Fprintf(p.Out, "%s%s\n", p.Emoji("⏭️ ", ""), p.Style(fmt.Sprintf("Skipped %s (already exists)", filename), ui.Dim))
				return nil
			}

			if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
				return fmt.Errorf("failed to write file %s: %w", filename, err)
			}

			if exists {
				overwritten++
				fmt.Fprintf(p.Out, "%s%s\n", p.Emoji("♻️ ", ""), p.Style(fmt.Sprintf("Overwrote %s", filename), ui.Yellow))
			} else {
				created++
				fmt.Fprintf(p.Out, "%s%s\n", p.Emoji("✅", ""), p.Style(fmt.Sprintf("Generated %s", filename), ui.Green))
			}
			return nil
		}

		// Write non-table objects to schema.star if any exist
		nonTables := *current
		nonTables.Tables = nil
		if nonTableCode := nonTables.ToStarlark(); nonTableCode != "" {
			if err := writeSchemaFile(filepath.Join(outputDir, "schema.star"), nonTableCode); err != nil {
				return err
			}
		}

		for _, t := range current.Tables {
			filename := filepath.Join(outputDir, t.Name+".star")
			if err := writeSchemaFile(filename, t.ToStarlark()); err != nil {
				return err
			}
		}

		fmt.Fprintf(p.Out, "\n%sDone: %d generated, %d overwritten, %d skipped\n",
			p.Emoji("📦", ""), created, overwritten, skipped)
		return nil
	},
}

func init() {
	generateCmd.Flags().StringVarP(&outputDir, "dir", "d", "", "Directory to write the generated Starlark files to")
	generateCmd.Flags().BoolVarP(&forceOverwrite, "force", "f", false, "Overwrite existing Starlark files")
	generateCmd.Flags().BoolVar(&forceOverwrite, "overwrite", false, "Overwrite existing Starlark files")
	rootCmd.AddCommand(generateCmd)
}
