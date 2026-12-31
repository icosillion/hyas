package cmd

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/icosillion/hyas/pkg/database"
	"github.com/icosillion/hyas/pkg/diff"
	"github.com/icosillion/hyas/pkg/starlark"
	"github.com/spf13/cobra"
)

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply the changes",
	Long:  `Apply the changes to the target environment.`,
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

		// 4. Print diff and execute
		fmt.Printf("Detected %d changes. Applying...\n\n", len(changes))
		for _, c := range changes {
			fmt.Printf("- %s\n", c)
		}

		txStmts, nonTxStmts := diff.RenderStatements(changes)
		if err := db.ExecStatements(ctx, txStmts, nonTxStmts); err != nil {
			log.Fatalf("failed to apply changes: %v", err)
		}

		fmt.Println("\nSuccessfully applied changes.")
	},
}

func init() {
	rootCmd.AddCommand(applyCmd)
}
