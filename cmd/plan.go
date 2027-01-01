package cmd

import (
	"fmt"

	"github.com/icosillion/hyas/pkg/diff"
	"github.com/icosillion/hyas/pkg/ui"
	"github.com/spf13/cobra"
)

var detailedExitCode bool

var planCmd = &cobra.Command{
	Use:   "plan",
	Short: "Plan the execution",
	Long:  `Plan the execution and show what changes would be applied.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		p := Printer()

		// 1. Load desired state from Starlark
		desired, count, err := loadDesiredState(p, MigrationsDir)
		if err != nil {
			return err
		}
		if count == 0 {
			p.Warning("No migration files found in %s/", MigrationsDir)
			return nil
		}

		// 2. Connect to database and get current state
		dsn := resolveDSN()
		if dsn == "" && p.Interactive {
			p.Warning("Neither --dsn nor HYAS_DSN is set. Comparing against an empty database state.")
			fmt.Fprintln(p.Out)
		}

		db, current, err := fetchCurrentSchema(ctx, p, dsn)
		if err != nil {
			return err
		}
		defer db.Close()

		// 3. Generate diff
		changes := diff.Diff(current, desired)

		if len(changes) == 0 {
			p.Success("No changes detected. Database is up to date.")
			return nil
		}

		// 4. Print diff
		if p.Interactive {
			fmt.Fprintf(p.Out, "%s%s\n\n", p.Emoji("🔍", ""), p.Style(fmt.Sprintf("Detected %d change(s):", len(changes)), ui.Bold))
			printChanges(p, changes)
			printSummary(p, changes)

			fmt.Fprintf(p.Out, "\n%s\n", p.Style("Generated SQL:", ui.Bold))
			fmt.Fprintln(p.Out, p.Style("---", ui.Dim))
		}

		sqlOut := diff.RenderSQL(changes)
		fmt.Fprint(p.Out, ui.HighlightSQL(sqlOut, p.Color))

		if p.Interactive {
			fmt.Fprintln(p.Out, p.Style("---", ui.Dim))
		}

		if detailedExitCode {
			return &ExitError{Code: 2}
		}
		return nil
	},
}

func init() {
	planCmd.Flags().BoolVar(&detailedExitCode, "detailed-exitcode", false, "Return exit code 2 when changes are detected (0 = no changes, 1 = error, 2 = changes)")
	rootCmd.AddCommand(planCmd)
}
