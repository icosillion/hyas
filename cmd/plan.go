package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/icosillion/hyas/pkg/database"
	"github.com/icosillion/hyas/pkg/diff"
	"github.com/icosillion/hyas/pkg/starlark"
	"github.com/spf13/cobra"
)

var planCmd = &cobra.Command{
	Use:   "plan",
	Short: "Plan the execution",
	Long:  `Plan the execution and show what changes would be applied.`,
	Run: func(cmd *cobra.Command, args []string) {
		ctx := cmd.Context()

		// 1. Load desired state from Starlark
		loader := starlark.NewLoader()
		pattern := filepath.Join(MigrationsDir, "*.star")
		matches, err := filepath.Glob(pattern)
		if err != nil {
			log.Fatalf("failed to find migrations: %v", err)
		}
		if len(matches) == 0 {
			fmt.Printf("No migration files found in %s/\n", MigrationsDir)
			return
		}

		desired, err := loader.Load(matches...)
		if err != nil {
			log.Fatalf("failed to load desired state: %v", err)
		}

		// 2. Connect to database and get current state
		db, err := database.NewDatabase(ctx)
		if err != nil {
			log.Fatalf("failed to connect to database: %v", err)
		}
		defer db.Close()

		stat, _ := os.Stdout.Stat()
		isTerminal := (stat.Mode() & os.ModeCharDevice) != 0

		if os.Getenv("HYAS_DSN") == "" && isTerminal {
			fmt.Println("Warning: HYAS_DSN is not set. Comparing against an empty database state.")
			fmt.Println()
		}

		current, err := db.GetCurrentSchema(ctx)
		if err != nil {
			log.Fatalf("failed to fetch current schema: %v", err)
		}

		// 3. Generate diff
		changes := diff.Diff(current, desired)

		if len(changes) == 0 {
			fmt.Println("No changes detected. Database is up to date.")
			return
		}

		// 4. Print diff
		if isTerminal {
			fmt.Printf("Detected %d changes:\n\n", len(changes))
			for _, c := range changes {
				fmt.Printf("- %s\n", c)
			}

			fmt.Println("\nGenerated SQL:")
			fmt.Println("---")
		}

		fmt.Print(diff.RenderSQL(changes))

		if isTerminal {
			fmt.Println("---")
		}
	},
}

func init() {
	rootCmd.AddCommand(planCmd)
}
