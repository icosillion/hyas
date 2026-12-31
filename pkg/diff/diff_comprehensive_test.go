package diff

import (
	"strings"
	"testing"

	"github.com/icosillion/hyas/pkg/starlark"
)

func TestDiff_NilConfigs(t *testing.T) {
	if changes := Diff(nil, nil); len(changes) != 0 {
		t.Errorf("expected 0 changes for nil configs, got %d", len(changes))
	}
}

func TestParseRefColumn(t *testing.T) {
	tests := []struct {
		ref        string
		wantSchema string
		wantTable  string
		wantCol    string
	}{
		{"table.users.column.id", "public", "users", "id"},
		{"table.analytics.events.column.user_id", "analytics", "events", "user_id"},
		{"users.id", "", "", "users.id"},
	}

	for _, tt := range tests {
		s, tbl, c := ParseRefColumn(tt.ref)
		if s != tt.wantSchema || tbl != tt.wantTable || c != tt.wantCol {
			t.Errorf("ParseRefColumn(%q) = (%q, %q, %q), want (%q, %q, %q)",
				tt.ref, s, tbl, c, tt.wantSchema, tt.wantTable, tt.wantCol)
		}
	}
}

func TestQuoteHelpers(t *testing.T) {
	if got := quoteIdent(""); got != "" {
		t.Errorf("quoteIdent(\"\") = %q, want empty", got)
	}
	if got := quoteIdent("users"); got != "users" {
		t.Errorf("quoteIdent(\"users\") = %q, want users", got)
	}
	if got := quoteIdent("user"); got != `"user"` {
		t.Errorf("quoteIdent(\"user\") = %q, want \"user\"", got)
	}
	if got := quoteIdent("MyTable"); got != `"MyTable"` {
		t.Errorf("quoteIdent(\"MyTable\") = %q, want \"MyTable\"", got)
	}
	if got := quoteIdent(`a"b`); got != `"a""b"` {
		t.Errorf("quoteIdent(`a\"b`) = %q, want `\"a\"\"b\"`", got)
	}
	if got := quoteList([]string{"id", "user"}); got != `id, "user"` {
		t.Errorf("quoteList = %q", got)
	}
	if got := qualify("", "users"); got != "users" {
		t.Errorf("qualify(\"\", \"users\") = %q, want users", got)
	}
	if got := qualify("public", "users"); got != "users" {
		t.Errorf("qualify(\"public\", \"users\") = %q, want users", got)
	}
	if got := qualify("analytics", "user"); got != `analytics."user"` {
		t.Errorf("qualify(\"analytics\", \"user\") = %q", got)
	}
	if got := quoteLiteral("it's"); got != "'it''s'" {
		t.Errorf("quoteLiteral(\"it's\") = %q", got)
	}
}

func TestTopoSortTables_FKDependencyOrder(t *testing.T) {
	// Child listed before parent; topoSortTables should order parent first.
	child := starlark.Table{
		Name:   "orders",
		Schema: "public",
		Columns: []starlark.Column{
			{Name: "id", Type: "uuid"},
			{Name: "user_id", Type: "uuid"},
		},
		ForeignKeys: []starlark.ForeignKey{
			{Name: "fk_user", Columns: []string{"user_id"}, RefColumns: []string{"table.users.column.id"}},
		},
	}
	parent := starlark.Table{
		Name:   "users",
		Schema: "public",
		Columns: []starlark.Column{
			{Name: "id", Type: "uuid"},
		},
	}

	sorted := topoSortTables([]starlark.Table{child, parent})
	if len(sorted) != 2 {
		t.Fatalf("expected 2 tables, got %d", len(sorted))
	}
	if sorted[0].Name != "users" || sorted[1].Name != "orders" {
		t.Errorf("expected [users, orders], got [%s, %s]", sorted[0].Name, sorted[1].Name)
	}
}

func TestDiff_RolesExtensionsSchemasTypesSequences(t *testing.T) {
	start := int64(10)
	inc := int64(2)

	current := &starlark.Config{
		Roles:      []starlark.Role{{Name: "old_role", Login: true}, {Name: "app_user", Login: false}},
		Extensions: []starlark.Extension{{Name: "uuid-ossp"}},
		Schemas:    []starlark.Schema{{Name: "legacy"}},
		Enums:      []starlark.Enum{{Name: "old_enum", Values: []string{"a"}}},
		CompositeTypes: []starlark.CompositeType{
			{Name: "old_comp", Attributes: []starlark.CompositeAttribute{{Name: "x", Type: "int"}}},
		},
		RangeTypes: []starlark.RangeType{{Name: "old_range", Subtype: "integer"}},
		Domains:    []starlark.Domain{{Name: "old_dom", Type: "text"}},
		Sequences:  []starlark.Sequence{{Name: "seq_a", Increment: &inc}},
	}

	desired := &starlark.Config{
		Roles:      []starlark.Role{{Name: "app_user", Login: true}, {Name: "readonly", Login: true}},
		Extensions: []starlark.Extension{{Name: "pgcrypto"}},
		Schemas:    []starlark.Schema{{Name: "analytics"}},
		Enums:      []starlark.Enum{{Name: "new_enum", Values: []string{"x", "y"}}},
		CompositeTypes: []starlark.CompositeType{
			{Name: "addr", Attributes: []starlark.CompositeAttribute{{Name: "city", Type: "text"}}},
		},
		RangeTypes: []starlark.RangeType{{Name: "float8range", Subtype: "double precision"}},
		Domains: []starlark.Domain{
			{
				Name:             "pos_int",
				Type:             "integer",
				Nullable:         false,
				CheckConstraints: []starlark.CheckConstraint{{Name: "pos", Expression: "VALUE > 0"}},
			},
		},
		Sequences: []starlark.Sequence{{Name: "seq_a", Start: &start}},
	}

	changes := Diff(current, desired)
	sql := RenderSQL(changes)

	expected := []string{
		"CREATE ROLE readonly",
		"ALTER ROLE app_user",
		"DROP ROLE IF EXISTS old_role;",
		"CREATE EXTENSION IF NOT EXISTS pgcrypto;",
		`DROP EXTENSION IF EXISTS "uuid-ossp" CASCADE;`,
		"CREATE SCHEMA IF NOT EXISTS analytics;",
		"DROP SCHEMA IF EXISTS legacy CASCADE;",
		"CREATE TYPE new_enum AS ENUM ('x', 'y');",
		"DROP TYPE IF EXISTS old_enum;",
		"CREATE TYPE addr AS (city text);",
		"DROP TYPE IF EXISTS old_comp;",
		"CREATE TYPE float8range AS RANGE (SUBTYPE = double precision);",
		"DROP TYPE IF EXISTS old_range;",
		"CREATE DOMAIN pos_int AS integer NOT NULL CONSTRAINT pos CHECK (VALUE > 0);",
		"DROP DOMAIN IF EXISTS old_dom;",
		"ALTER SEQUENCE seq_a",
	}
	for _, want := range expected {
		if !strings.Contains(sql, want) {
			t.Errorf("expected SQL to contain %q\nfull SQL:\n%s", want, sql)
		}
	}
}

func TestDiff_TableConstraintsColumnsAndRoutines(t *testing.T) {
	current := &starlark.Config{
		Tables: []starlark.Table{
			{
				Name:      "accounts",
				Schema:    "public",
				EnableRLS: true,
				ForceRLS:  true,
				Columns: []starlark.Column{
					{Name: "id", Type: "bigint", Nullable: false},
					{Name: "email", Type: "text", Nullable: false},
				},
				PrimaryKey: starlark.PrimaryKey{Columns: []string{"id"}},
				UniqueConstraints: []starlark.UniqueConstraint{
					{Name: "uq_old", Columns: []string{"email"}},
				},
				CheckConstraints: []starlark.CheckConstraint{
					{Name: "chk_old", Expression: "email <> ''"},
				},
				Indices: []starlark.Index{
					{Name: "idx_drop_conc", Columns: []string{"email"}, Concurrently: true},
				},
			},
		},
		Views:             []starlark.View{{Name: "v_old", Query: "SELECT 1"}},
		MaterializedViews: []starlark.MaterializedView{{Name: "mv_old", Query: "SELECT 1"}},
		Functions:         []starlark.Function{{Name: "fn_old", Returns: "void", Language: "sql", Body: "SELECT 1"}},
		Procedures:        []starlark.Procedure{{Name: "proc_old", Language: "sql", Body: "SELECT 1"}},
		Triggers:          []starlark.Trigger{{Name: "trg_old", Table: "accounts", Timing: "BEFORE", Events: []string{"INSERT"}, Function: "fn_old"}},
		Policies:          []starlark.Policy{{Name: "pol_old", Table: "accounts", Command: "SELECT", Using: "true"}},
	}

	desired := &starlark.Config{
		Tables: []starlark.Table{
			{
				Name:      "accounts",
				Schema:    "public",
				EnableRLS: false,
				ForceRLS:  false,
				Columns: []starlark.Column{
					{Name: "id", Type: "bigint", Nullable: false, Identity: "ALWAYS"},
					{Name: "email", Type: "text", Nullable: true},
					{Name: "email_lower", Type: "text", Nullable: true, Generated: "lower(email)"},
				},
				PrimaryKey: starlark.PrimaryKey{Columns: []string{"id", "email"}},
				UniqueConstraints: []starlark.UniqueConstraint{
					{Name: "uq_email", Columns: []string{"email"}, NullsNotDistinct: true},
				},
				CheckConstraints: []starlark.CheckConstraint{
					{Name: "chk_email", Expression: "char_length(email) > 2", NoInherit: true},
				},
			},
		},
		Views: []starlark.View{{Name: "v_new", Query: "SELECT id FROM accounts"}},
		MaterializedViews: []starlark.MaterializedView{
			{Name: "mv_new", Query: "SELECT count(*) FROM accounts"},
		},
		Functions: []starlark.Function{
			{
				Name:       "fn_new",
				Args:       []starlark.FunctionArg{{Name: "x", Type: "integer"}},
				Returns:    "integer",
				Language:   "sql",
				Body:       "SELECT x",
				Volatility: "IMMUTABLE",
				Parallel:   "SAFE",
			},
		},
		Procedures: []starlark.Procedure{
			{Name: "proc_new", Language: "sql", Body: "SELECT 1"},
		},
		Triggers: []starlark.Trigger{
			{Name: "trg_new", Table: "accounts", Timing: "AFTER", Events: []string{"INSERT", "UPDATE"}, ForEach: "ROW", Function: "fn_new"},
		},
		Policies: []starlark.Policy{
			{Name: "pol_new", Table: "accounts", Command: "SELECT", Roles: []string{"app_user"}, Using: "true"},
		},
		Grants: []starlark.Grant{
			{Privileges: []string{"SELECT"}, ObjectType: "TABLE", ObjectName: "accounts", To: "app_user"},
		},
		DefaultPrivileges: []starlark.DefaultPrivilege{
			{InSchema: "public", Privileges: []string{"SELECT"}, OnObjectType: "TABLES", To: "app_user"},
		},
		Comments: []starlark.Comment{
			{ObjectType: "TABLE", Target: "accounts", Text: "User accounts"},
		},
	}

	changes := Diff(current, desired)
	tx, nonTx := RenderStatements(changes)
	if len(tx) == 0 {
		t.Fatal("expected transactional statements")
	}
	if len(nonTx) != 1 || !strings.Contains(nonTx[0], "DROP INDEX CONCURRENTLY") {
		t.Errorf("expected 1 non-transactional DROP INDEX CONCURRENTLY, got %v", nonTx)
	}

	sql := RenderSQL(changes)
	expected := []string{
		"DROP VIEW IF EXISTS v_old;",
		"CREATE VIEW v_new AS",
		"DROP MATERIALIZED VIEW IF EXISTS mv_old;",
		"CREATE MATERIALIZED VIEW mv_new AS",
		"DROP FUNCTION IF EXISTS fn_old",
		"CREATE OR REPLACE FUNCTION fn_new",
		"DROP PROCEDURE IF EXISTS proc_old",
		"CREATE OR REPLACE PROCEDURE proc_new",
		"DROP TRIGGER IF EXISTS trg_old ON accounts;",
		"CREATE TRIGGER trg_new",
		"DROP POLICY IF EXISTS pol_old ON accounts;",
		"CREATE POLICY pol_new ON accounts",
		"GRANT SELECT ON TABLE accounts TO app_user;",
		"ALTER DEFAULT PRIVILEGES",
		"COMMENT ON TABLE accounts IS 'User accounts';",
	}
	for _, want := range expected {
		if !strings.Contains(sql, want) {
			t.Errorf("expected SQL to contain %q\nfull SQL:\n%s", want, sql)
		}
	}

	// Verify Change.String() returns non-empty strings for all produced changes.
	for i, c := range changes {
		if c.String() == "" {
			t.Errorf("change %d (%v) returned empty String()", i, c.Type)
		}
	}
}
