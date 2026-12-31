package cmd

import "testing"

func TestFlagsAndCommandsRegistered(t *testing.T) {
	if rootCmd.PersistentFlags().Lookup("no-color") == nil {
		t.Fatal("expected --no-color persistent flag on rootCmd")
	}
	if rootCmd.Version == "" {
		t.Fatal("expected Version to be set on rootCmd")
	}
	if planCmd.Flags().Lookup("detailed-exitcode") == nil {
		t.Fatal("expected --detailed-exitcode flag on planCmd")
	}
	if applyCmd.Flags().Lookup("yes") == nil {
		t.Fatal("expected --yes flag on applyCmd")
	}
	if applyCmd.Flags().Lookup("auto-approve") == nil {
		t.Fatal("expected --auto-approve flag on applyCmd")
	}
	if generateCmd.Flags().Lookup("force") == nil {
		t.Fatal("expected --force flag on generateCmd")
	}
	if generateCmd.Flags().Lookup("overwrite") == nil {
		t.Fatal("expected --overwrite flag on generateCmd")
	}

	foundVersion := false
	for _, c := range rootCmd.Commands() {
		if c.Name() == "version" {
			foundVersion = true
			break
		}
	}
	if !foundVersion {
		t.Fatal("expected version subcommand on rootCmd")
	}
}
