package starlark

import (
	"strings"
	"testing"
)

func TestNormalizeType(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"int4", "integer"},
		{"INT", "integer"},
		{" int8 ", "bigint"},
		{"int2", "smallint"},
		{"bool", "boolean"},
		{"float4", "real"},
		{"float8", "double precision"},
		{"timestamptz", "timestamp with time zone"},
		{"timetz", "time with time zone"},
		{"varchar", "character varying"},
		{"bpchar", "character"},
		{"_int4", "integer[]"},
		{"_text", "text[]"},
		{"_varchar", "character varying[]"},
		{"jsonb", "jsonb"},
		{"numeric(10,2)", "numeric(10,2)"},
	}

	for _, tt := range tests {
		if got := NormalizeType(tt.in); got != tt.want {
			t.Errorf("NormalizeType(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestFormatStarlarkType(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"uuid", "uuid"},
		{"integer", "integer"},
		{"jsonb", "jsonb"},
		{"double precision", "double_precision"},
		{"timestamp with time zone", "timestamptz"},
		{"time with time zone", "timetz"},
		{"character varying(255)", "varchar(255)"},
		{"character(10)", "char(10)"},
		{"numeric(10,2)", `"numeric(10,2)"`},
	}

	for _, tt := range tests {
		if got := formatStarlarkType(tt.in); got != tt.want {
			t.Errorf("formatStarlarkType(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestFormatAction(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"NO ACTION", "NO_ACTION"},
		{"SET NULL", "SET_NULL"},
		{"SET DEFAULT", "SET_DEFAULT"},
		{"CASCADE", "CASCADE"},
		{"RESTRICT", "RESTRICT"},
	}

	for _, tt := range tests {
		if got := formatAction(tt.in); got != tt.want {
			t.Errorf("formatAction(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestDefaultSchema(t *testing.T) {
	if got := defaultSchema(""); got != "public" {
		t.Errorf("defaultSchema(\"\") = %q, want public", got)
	}
	if got := defaultSchema("analytics"); got != "analytics" {
		t.Errorf("defaultSchema(\"analytics\") = %q, want analytics", got)
	}
}

func TestTable_ToStarlark_OptionsAndDefaults(t *testing.T) {
	tbl := Table{
		Name:      "audit_logs",
		Schema:    "",
		Unlogged:  true,
		EnableRLS: true,
		ForceRLS:  true,
		Columns: []Column{
			{Name: "id", Type: "uuid", Nullable: false, Default: "SQL:gen_random_uuid()"},
			{Name: "kind", Type: "character varying(50)", Nullable: false, Default: "info"},
		},
		PrimaryKey: PrimaryKey{Columns: []string{"id"}},
	}

	out := tbl.ToStarlark()
	expected := []string{
		`name = "audit_logs",`,
		`schema = schema.public,`,
		`unlogged = True,`,
		`enable_rls = True,`,
		`force_rls = True,`,
		`default = sql("gen_random_uuid()"),`,
		`default = "info",`,
		`type = varchar(50),`,
		`column.id,`,
	}
	for _, want := range expected {
		if !strings.Contains(out, want) {
			t.Errorf("expected ToStarlark() to contain %q, got:\n%s", want, out)
		}
	}
}

func TestConfig_ToStarlark_AllTopLevelTypes(t *testing.T) {
	cfg := Config{
		Extensions: []Extension{{Name: "pgcrypto"}},
		Schemas:    []Schema{{Name: "public"}, {Name: "analytics"}},
		Enums:      []Enum{{Name: "status", Schema: "analytics", Values: []string{"open", "closed"}}},
		Sequences:  []Sequence{{Name: "seq_id", Schema: ""}},
		Views:      []View{{Name: "v_open", Schema: "analytics", Query: "SELECT 1"}},
		MaterializedViews: []MaterializedView{
			{Name: "mv_open", Schema: "", Query: "SELECT 1"},
		},
		Functions: []Function{
			{Name: "fn_one", Schema: "", Returns: "integer", Language: "sql", Body: "SELECT 1"},
		},
		Triggers: []Trigger{
			{Name: "trg_one", Schema: "analytics", Table: "events", Timing: "BEFORE", Events: []string{"INSERT", "UPDATE"}, Function: "fn_one"},
		},
		Policies: []Policy{
			{Name: "pol_one", Schema: "analytics", Table: "events", Command: "SELECT", Using: "true"},
		},
	}

	out := cfg.ToStarlark()
	expected := []string{
		`extension(name = "pgcrypto")`,
		`schema(name = "analytics")`,
		`enum(`,
		`values = ["open", "closed"]`,
		`sequence(`,
		`view(`,
		`materialized_view(`,
		`function(`,
		`trigger(`,
		`events = ["INSERT", "UPDATE"]`,
		`policy(`,
	}
	for _, want := range expected {
		if !strings.Contains(out, want) {
			t.Errorf("expected Config.ToStarlark() to contain %q, got:\n%s", want, out)
		}
	}
	if strings.Contains(out, `schema(name = "public")`) {
		t.Errorf("expected public schema to be omitted from Config.ToStarlark(), got:\n%s", out)
	}
}
