package starlark

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestLoader_Load_MultipleFiles(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "01_schema.star")
	f2 := filepath.Join(dir, "02_table.star")

	if err := os.WriteFile(f1, []byte(`schema(name = "app")`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte(`
table(
    name = "items",
    schema = schema.app,
    columns = [column(name = "id", type = bigint, nullable = False)],
    primary_key = primary_key(columns = [column.id]),
)
`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := NewLoader().Load(f1, f2)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(cfg.Schemas) != 1 || cfg.Schemas[0].Name != "app" {
		t.Errorf("expected 1 schema 'app', got %+v", cfg.Schemas)
	}
	if len(cfg.Tables) != 1 || cfg.Tables[0].Name != "items" || cfg.Tables[0].Schema != "app" {
		t.Errorf("expected 1 table 'app.items', got %+v", cfg.Tables)
	}
}

func TestLoader_Load_Errors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		_, err := NewLoader().Load("/nonexistent/path/schema.star")
		if err == nil {
			t.Fatal("expected error for missing file")
		}
	})

	t.Run("syntax error", func(t *testing.T) {
		dir := t.TempDir()
		f := filepath.Join(dir, "bad.star")
		if err := os.WriteFile(f, []byte(`table(name = `), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := NewLoader().Load(f)
		if err == nil {
			t.Fatal("expected error for syntax error")
		}
	})

	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "table missing name",
			source: `table(columns = [])`,
		},
		{
			name:   "column missing name",
			source: `column(type = text)`,
		},
		{
			name:   "enum missing values",
			source: `enum(name = "s")`,
		},
		{
			name:   "numeric missing precision",
			source: `numeric()`,
		},
		{
			name:   "varchar missing size",
			source: `varchar()`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loader := NewLoader()
			thread := &starlark.Thread{Name: "err-test"}
			_, err := starlark.ExecFile(thread, "err.star", tt.source, loader.predeclaredGlobals())
			if err == nil {
				t.Errorf("expected error for %s, got nil", tt.name)
			}
		})
	}
}

func TestLoader_BuiltinsAndNamespaces(t *testing.T) {
	const source = `
table(
    name = "types_test",
    schema = schema.public,
    columns = [
        column(name = "a", nullable = False, type = numeric(10)),
        column(name = "b", nullable = False, type = decimal(12, 4)),
        column(name = "c", nullable = False, type = varchar(64)),
        column(name = "d", nullable = False, type = char(4)),
        column(name = "e", nullable = False, type = bit(8)),
        column(name = "f", nullable = False, type = varbit(16)),
        column(name = "g", nullable = False, type = array(integer)),
    ],
    foreign_keys = [
        foreign_key(
            name = "fk_nested",
            columns = [column.a],
            ref_columns = [table.analytics.users.column.id],
            on_update = RESTRICT,
            on_delete = CASCADE,
            deferrable = True,
            initially_deferred = True,
        ),
    ],
)
`
	loader := NewLoader()
	thread := &starlark.Thread{Name: "builtins-test"}
	if _, err := starlark.ExecFile(thread, "builtins.star", source, loader.predeclaredGlobals()); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}

	tbl := loader.config.Tables[0]
	wantTypes := []string{
		"numeric(10)",
		"numeric(12,4)",
		"character varying(64)",
		"character(4)",
		"bit(8)",
		"bit varying(16)",
		"integer[]",
	}
	for i, want := range wantTypes {
		if tbl.Columns[i].Type != want {
			t.Errorf("col %d type = %q, want %q", i, tbl.Columns[i].Type, want)
		}
	}

	fk := tbl.ForeignKeys[0]
	if fk.RefColumns[0] != "table.analytics.users.column.id" {
		t.Errorf("unexpected ref column: %q", fk.RefColumns[0])
	}
	if !fk.Deferrable || !fk.InitiallyDeferred {
		t.Errorf("expected deferrable and initially_deferred to be true")
	}

	// Verify schemaNamespace metadata methods.
	ns := &schemaNamespace{}
	if ns.String() != "schema" || ns.Type() != "schema_namespace" || ns.Name() != "schema" {
		t.Errorf("unexpected schemaNamespace metadata")
	}
	if ns.Truth() != starlark.True {
		t.Errorf("expected schemaNamespace.Truth() to be True")
	}
	if _, err := ns.Hash(); err == nil || !strings.Contains(err.Error(), "unhashable") {
		t.Errorf("expected unhashable error, got %v", err)
	}
	if len(ns.AttrNames()) == 0 {
		t.Errorf("expected non-empty AttrNames")
	}
}
