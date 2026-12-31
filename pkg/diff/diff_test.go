package diff

import (
	"testing"

	"github.com/icosillion/hyas/pkg/starlark"
)

func TestDiff(t *testing.T) {
	tests := []struct {
		name     string
		current  *starlark.Config
		desired  *starlark.Config
		expected []ChangeType
	}{
		{
			name:     "no changes",
			current:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}}}},
			desired:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}}}},
			expected: []ChangeType{},
		},
		{
			name:     "create table",
			current:  &starlark.Config{Tables: []starlark.Table{}},
			desired:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}}}},
			expected: []ChangeType{CreateTable},
		},
		{
			name:     "drop table",
			current:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}}}},
			desired:  &starlark.Config{Tables: []starlark.Table{}},
			expected: []ChangeType{DropTable},
		},
		{
			name:     "add column",
			current:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}}}},
			desired:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}, {Name: "email", Type: "varchar(255)"}}}}},
			expected: []ChangeType{AddColumn},
		},
		{
			name:     "drop column",
			current:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}, {Name: "email", Type: "varchar(255)"}}}}},
			desired:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}}}},
			expected: []ChangeType{DropColumn},
		},
		{
			name:     "alter column type",
			current:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}}}},
			desired:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "text"}}}}},
			expected: []ChangeType{AlterColumn},
		},
		{
			name:     "add index",
			current:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}}}},
			desired:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid"}}, Indices: []starlark.Index{{Name: "users_id_idx", Columns: []string{"id"}}}}}},
			expected: []ChangeType{AddIndex},
		},
		{
			name:     "alter column default",
			current:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid", Default: ""}}}}},
			desired:  &starlark.Config{Tables: []starlark.Table{{Name: "users", Columns: []starlark.Column{{Name: "id", Type: "uuid", Default: "SQL:gen_random_uuid()"}}}}},
			expected: []ChangeType{AlterColumn},
		},
		{
			name:    "create table with index",
			current: &starlark.Config{Tables: []starlark.Table{}},
			desired: &starlark.Config{Tables: []starlark.Table{
				{
					Name:    "users",
					Columns: []starlark.Column{{Name: "id", Type: "uuid"}},
					Indices: []starlark.Index{{Name: "users_id_idx", Columns: []string{"id"}}},
				},
			}},
			expected: []ChangeType{CreateTable, AddIndex},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changes := Diff(tt.current, tt.desired)
			if len(changes) != len(tt.expected) {
				t.Fatalf("expected %d changes, got %d", len(tt.expected), len(changes))
			}
			for i, change := range changes {
				if change.Type != tt.expected[i] {
					t.Errorf("expected change type %v, got %v", tt.expected[i], change.Type)
				}
			}
		})
	}
}

func TestRenderSQL(t *testing.T) {
	changes := []Change{
		{
			Type:      CreateTable,
			TableName: "users",
			Table: &starlark.Table{
				Name: "users",
				Columns: []starlark.Column{
					{Name: "id", Type: "uuid", Nullable: false, Default: "SQL:uuid_generate_v7()"},
					{Name: "name", Type: "character varying(255)", Nullable: true},
				},
				PrimaryKey: starlark.PrimaryKey{Columns: []string{"id"}},
			},
		},
	}

	sql := RenderSQL(changes)
	expected := "CREATE TABLE users (\n  id uuid NOT NULL DEFAULT uuid_generate_v7(),\n  name character varying(255) NULL,\n  PRIMARY KEY (id)\n);\n\n"
	if sql != expected {
		t.Errorf("expected SQL:\n%s\ngot:\n%s", expected, sql)
	}
}

func TestRenderSQL_AlterColumnDefault(t *testing.T) {
	changes := []Change{
		{
			Type:      AlterColumn,
			TableName: "users",
			Column: &starlark.Column{
				Name:     "id",
				Type:     "uuid",
				Nullable: false,
				Default:  "SQL:gen_random_uuid()",
			},
		},
	}

	sql := RenderSQL(changes)
	expected := "ALTER TABLE users ALTER COLUMN id TYPE uuid;\nALTER TABLE users ALTER COLUMN id SET NOT NULL;\nALTER TABLE users ALTER COLUMN id SET DEFAULT gen_random_uuid();\n\n"
	if sql != expected {
		t.Errorf("expected SQL:\n%s\ngot:\n%s", expected, sql)
	}
}

func TestDiff_ComprehensiveFeatures(t *testing.T) {
	current := &starlark.Config{
		Enums: []starlark.Enum{
			{Name: "status", Schema: "public", Values: []string{"pending"}},
		},
		Tables: []starlark.Table{
			{
				Name:   "orders",
				Schema: "public",
				Columns: []starlark.Column{
					{Name: "id", Type: "uuid", Nullable: false},
					{Name: "old_note", Type: "text", Nullable: true},
				},
				PrimaryKey: starlark.PrimaryKey{Columns: []string{"id"}},
				Indices: []starlark.Index{
					{Name: "idx_old", Columns: []string{"old_note"}},
				},
			},
		},
	}

	desired := &starlark.Config{
		Extensions: []starlark.Extension{{Name: "pgcrypto"}},
		Schemas:    []starlark.Schema{{Name: "analytics"}},
		Enums:      []starlark.Enum{{Name: "status", Schema: "public", Values: []string{"pending", "active"}}},
		Views:      []starlark.View{{Name: "active_orders", Schema: "analytics", Query: "SELECT id FROM orders", OrReplace: true}},
		Tables: []starlark.Table{
			{
				Name:   "users",
				Schema: "public",
				Columns: []starlark.Column{
					{Name: "id", Type: "uuid", Nullable: false},
				},
				PrimaryKey: starlark.PrimaryKey{Columns: []string{"id"}},
			},
			{
				Name:   "orders",
				Schema: "public",
				Columns: []starlark.Column{
					{Name: "id", Type: "uuid", Nullable: false},
					{Name: "note", RenamedFrom: "old_note", Type: "text", Nullable: true},
					{Name: "user_id", Type: "uuid", Nullable: false},
				},
				PrimaryKey: starlark.PrimaryKey{Columns: []string{"id"}},
				ForeignKeys: []starlark.ForeignKey{
					{
						Name:       "fk_orders_user",
						Columns:    []string{"user_id"},
						RefColumns: []string{"table.users.column.id"},
						OnUpdate:   "NO ACTION",
						OnDelete:   "CASCADE",
					},
				},
				CheckConstraints: []starlark.CheckConstraint{
					{Name: "chk_note", Expression: "note <> ''"},
				},
				Indices: []starlark.Index{
					{Name: "idx_orders_user", Columns: []string{"user_id"}, Concurrently: true},
				},
				EnableRLS: true,
			},
		},
	}

	changes := Diff(current, desired)
	tx, nonTx := RenderStatements(changes)

	if len(tx) == 0 {
		t.Fatal("expected transactional statements")
	}
	if len(nonTx) != 1 {
		t.Fatalf("expected 1 non-transactional statement (CONCURRENTLY index), got %d: %v", len(nonTx), nonTx)
	}

	fullSQL := RenderSQL(changes)
	expectedSubstrings := []string{
		"CREATE EXTENSION IF NOT EXISTS pgcrypto;",
		"CREATE SCHEMA IF NOT EXISTS analytics;",
		"ALTER TYPE status ADD VALUE IF NOT EXISTS 'active';",
		"CREATE TABLE users",
		"ALTER TABLE orders RENAME COLUMN old_note TO note;",
		"ALTER TABLE orders ADD CONSTRAINT chk_note CHECK (note <> '');",
		"ALTER TABLE orders ENABLE ROW LEVEL SECURITY;",
		"ALTER TABLE orders ADD CONSTRAINT fk_orders_user FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE NO ACTION ON DELETE CASCADE;",
		"DROP INDEX IF EXISTS idx_old;",
		"CREATE INDEX CONCURRENTLY idx_orders_user ON orders (user_id);",
		"CREATE OR REPLACE VIEW analytics.active_orders AS",
	}
	for _, sub := range expectedSubstrings {
		if !contains(fullSQL, sub) {
			t.Errorf("expected SQL to contain %q\nfull SQL:\n%s", sub, fullSQL)
		}
	}
}

func contains(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) && (s == substr || indexString(s, substr) >= 0))
}

func indexString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
