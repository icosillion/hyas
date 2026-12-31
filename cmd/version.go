package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the hyas version",
	Long:  `Print the version number of hyas.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintf(Printer().Out, "hyas %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
