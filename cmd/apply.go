package cmd

import (
	"fmt"
	"os"

	"github.com/icosillion/hyas/pkg/diff"
	"github.com/icosillion/hyas/pkg/ui"
	"github.com/spf13/cobra"
)

var (
	applyYes         bool
	applyAutoApprove bool
)

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply the changes",
	Long:  `Apply the changes to the target environment.`,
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
		db, current, err := fetchCurrentSchema(ctx, p, resolveDSN())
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

		// 4. Print diff and summary
		fmt.Fprintf(p.Out, "%s%s\n\n", p.Emoji("🚀", ""), p.Style(fmt.Sprintf("Detected %d change(s):", len(changes)), ui.Bold))
		printChanges(p, changes)
		printSummary(p, changes)

		summary := diff.Summarize(changes)
		if summary.Drop > 0 {
			fmt.Fprintln(p.Out)
			p.Warning("This plan includes %d destructive change(s) that may cause data loss!", summary.Drop)
		}

		// 5. Confirm unless --yes or --auto-approve is set
		if !applyYes && !applyAutoApprove {
			if !ui.IsTTY(os.Stdin) {
				return fmt.Errorf("refusing to apply changes in non-interactive mode without --yes or --auto-approve")
			}

			fmt.Fprintln(p.Out)
			var prompt string
			requireYesWord := summary.Drop > 0
			if requireYesWord {
				prompt = p.Style("Type 'yes' to confirm applying destructive changes: ", ui.Red, ui.Bold)
			} else {
				prompt = p.Style("Apply these changes? [y/N]: ", ui.Bold)
			}

			confirmed, err := ui.PromptConfirm(os.Stdin, p.Out, prompt, requireYesWord)
			if err != nil {
				return fmt.Errorf("failed to read confirmation: %w", err)
			}
			if !confirmed {
				p.Info("Apply cancelled.")
				return nil
			}
		}

		// 6. Execute statements
		txStmts, nonTxStmts := diff.RenderStatements(changes)
		spin := ui.NewSpinner(p)
		spin.Start(fmt.Sprintf("Applying %d change(s)...", len(changes)))
		err = db.ExecStatements(ctx, txStmts, nonTxStmts)
		spin.Stop()
		if err != nil {
			return fmt.Errorf("failed to apply changes: %w", err)
		}

		fmt.Fprintln(p.Out)
		p.Success("Successfully applied %d change(s).", len(changes))
		return nil
	},
}

func init() {
	applyCmd.Flags().BoolVarP(&applyYes, "yes", "y", false, "Skip interactive confirmation prompt")
	applyCmd.Flags().BoolVar(&applyAutoApprove, "auto-approve", false, "Skip interactive confirmation prompt")
	rootCmd.AddCommand(applyCmd)
}
