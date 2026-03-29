package cmd

import (
	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{
		Use:   "hyas",
		Short: "hyas is a CLI tool",
		Long:  `hyas is a CLI tool built with Cobra.`,
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	MigrationsDir string
)

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&MigrationsDir, "migrations-dir", "m", "migrations", "Directory containing Starlark migration files")
}
