package cmd

import "testing"

func TestFlagsAndCommandsRegistered(t *testing.T) {
	if rootCmd.PersistentFlags().Lookup("no-color") == nil {
		t.Fatal("expected --no-color persistent flag on rootCmd")
	}
	if rootCmd.PersistentFlags().Lookup("dsn") == nil {
		t.Fatal("expected --dsn persistent flag on rootCmd")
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

func TestResolveDSN(t *testing.T) {
	origDSN := DSN
	defer func() { DSN = origDSN }()

	t.Run("flag overrides env", func(t *testing.T) {
		t.Setenv("HYAS_DSN", "postgres://env-host/db")
		DSN = "postgres://flag-host/db"
		if got := resolveDSN(); got != "postgres://flag-host/db" {
			t.Fatalf("resolveDSN() = %q, want %q", got, "postgres://flag-host/db")
		}
	})

	t.Run("falls back to env when flag is empty", func(t *testing.T) {
		t.Setenv("HYAS_DSN", "postgres://env-host/db")
		DSN = ""
		if got := resolveDSN(); got != "postgres://env-host/db" {
			t.Fatalf("resolveDSN() = %q, want %q", got, "postgres://env-host/db")
		}
	})

	t.Run("returns empty when neither is set", func(t *testing.T) {
		t.Setenv("HYAS_DSN", "")
		DSN = ""
		if got := resolveDSN(); got != "" {
			t.Fatalf("resolveDSN() = %q, want empty", got)
		}
	})
}
