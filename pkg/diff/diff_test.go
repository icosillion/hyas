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
