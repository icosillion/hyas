package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/icosillion/hyas/pkg/database"
	"github.com/spf13/cobra"
)

var outputDir string

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate starlark configuration from an existing database",
	Long:  `Connect to a database defined in HYAS_DSN and generate a Starlark configuration file representing its current schema.`,
	Run: func(cmd *cobra.Command, args []string) {
		ctx := cmd.Context()

		// 1. Connect to database and get current state
		db, err := database.NewDatabase(ctx)
		if err != nil {
			log.Fatalf("failed to connect to database: %v", err)
		}
		defer db.Close()

		current, err := db.GetCurrentSchema(ctx)
		if err != nil {
			log.Fatalf("failed to fetch current schema: %v", err)
		}

		targetDir := outputDir
		if targetDir == "" {
			// If --dir is not set, we might want to default to MigrationsDir
			// But traditionally it printed to stdout.
			// Let's stick to stdout if outputDir is empty, but maybe make it easy to use MigrationsDir
		}

		if targetDir != "" {
			// Write each table to a separate file
			if err := os.MkdirAll(targetDir, 0755); err != nil {
				log.Fatalf("failed to create output directory: %v", err)
			}

			// Write non-table objects to schema.star if any exist
			nonTables := *current
			nonTables.Tables = nil
			if nonTableCode := nonTables.ToStarlark(); nonTableCode != "" {
				schemaFile := filepath.Join(targetDir, "schema.star")
				if _, err := os.Stat(schemaFile); os.IsNotExist(err) {
					if err := os.WriteFile(schemaFile, []byte(nonTableCode), 0644); err != nil {
						log.Fatalf("failed to write file %s: %v", schemaFile, err)
					}
					fmt.Printf("Generated %s\n", schemaFile)
				}
			}

			for _, t := range current.Tables {
				filename := filepath.Join(targetDir, t.Name+".star")

				// Ensure the parent directory exists (in case table name has a slash)
				if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
					log.Fatalf("failed to create directory for %s: %v", filename, err)
				}

				// Check if the file already exists
				if _, err := os.Stat(filename); err == nil {
					// fmt.Printf("Skipped %s (already exists)\n", filename)
					continue
				} else if !os.IsNotExist(err) {
					log.Fatalf("failed to check file %s: %v", filename, err)
				}

				code := t.ToStarlark()
				if err := os.WriteFile(filename, []byte(code), 0644); err != nil {
					log.Fatalf("failed to write file %s: %v", filename, err)
				}
				fmt.Printf("Generated %s\n", filename)
			}
		} else {
			// 2. Serialize current schema to Starlark
			starlarkCode := current.ToStarlark()

			// 3. Print the result
			fmt.Println(starlarkCode)
		}
	},
}

func init() {
	generateCmd.Flags().StringVarP(&outputDir, "dir", "d", "", "Directory to write the generated Starlark files to")
	rootCmd.AddCommand(generateCmd)
}
