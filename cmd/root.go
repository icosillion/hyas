package cmd

import (
	"github.com/icosillion/hyas/pkg/ui"
	"github.com/spf13/cobra"
)

// Version is set at build time via -ldflags "-X github.com/icosillion/hyas/cmd.Version=...".
var Version = "dev"

var (
	MigrationsDir string
	NoColor       bool
	DSN           string

	rootCmd = &cobra.Command{
		Use:           "hyas",
		Short:         "Declarative PostgreSQL schema migrations with Starlark",
		Long:          `hyas is a declarative PostgreSQL schema migration tool powered by Starlark.`,
		Version:       Version,
		SilenceErrors: true,
		SilenceUsage:  true,
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}
)

// Execute runs the root Cobra command.
func Execute() error {
	return rootCmd.Execute()
}

// Printer returns a UI printer configured with the current CLI flags.
func Printer() *ui.Printer {
	return ui.NewPrinter(NoColor)
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&MigrationsDir, "migrations-dir", "m", ".", "Directory containing Starlark migration files")
	rootCmd.PersistentFlags().BoolVar(&NoColor, "no-color", false, "Disable colored output")
	rootCmd.PersistentFlags().StringVar(&DSN, "dsn", "", "PostgreSQL connection string (overrides HYAS_DSN)")
}
