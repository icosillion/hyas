package starlark

import (
	"os"
	"path/filepath"
	"testing"

	"go.starlark.net/starlark"
)

func TestLoader_Load(t *testing.T) {
	// Find the audit_logs.star file
	// Assuming the test runs from pkg/starlark, we need to go up to the root
	path := filepath.Join("..", "..", "migrations", "audit_logs.star")
	if _, err := os.Stat(path); err != nil {
		t.Skipf("Skipping test, could not find %s: %v", path, err)
	}

	loader := NewLoader()
	config, err := loader.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(config.Tables) != 1 {
		t.Errorf("Expected 1 table, got %d", len(config.Tables))
	}

	table := config.Tables[0]
	if table.Name != "audit_logs" {
		t.Errorf("Expected table name audit_logs, got %s", table.Name)
	}

	if len(table.Columns) != 6 {
		t.Errorf("Expected 6 columns, got %d", len(table.Columns))
	}

	// Verify one column
	idCol := table.Columns[0]
	if idCol.Name != "id" || idCol.Type != "uuid" || idCol.Nullable != false {
		t.Errorf("Unexpected id column: %+v", idCol)
	}

	t.Run("load organisation_configs", func(t *testing.T) {
		path := filepath.Join("..", "..", "migrations", "organisation_configs.star")
		loader := NewLoader()
		config, err := loader.Load(path)
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}

		if len(config.Tables) != 1 {
			t.Fatalf("Expected 1 table, got %d", len(config.Tables))
		}
		table := config.Tables[0]
		if table.Name != "organisation_configs" {
			t.Errorf("Expected organisation_configs, got %s", table.Name)
		}

		// Check default value for id
		if table.Columns[0].Default != "SQL:uuid_generate_v7()" {
			t.Errorf("Expected SQL:uuid_generate_v7(), got %s", table.Columns[0].Default)
		}

		// Check text type
		if table.Columns[3].Type != "text" {
			t.Errorf("Expected text, got %s", table.Columns[3].Type)
		}
	})

	// Verify primary key
	if len(table.PrimaryKey.Columns) != 1 || table.PrimaryKey.Columns[0] != "id" {
		t.Errorf("Unexpected primary key: %+v", table.PrimaryKey)
	}

	// Verify foreign key
	if len(table.ForeignKeys) != 1 {
		t.Errorf("Expected 1 foreign key, got %d", len(table.ForeignKeys))
	}
	fk := table.ForeignKeys[0]
	if fk.Name != "fk_d62f28589e6b1585" {
		t.Errorf("Unexpected foreign key name: %s", fk.Name)
	}
	if len(fk.Columns) != 1 || fk.Columns[0] != "organisation_id" {
		t.Errorf("Unexpected foreign key columns: %v", fk.Columns)
	}
	// Note: table.organisations.column.id resolves to "table.organisations.column.id" in my mock
	if len(fk.RefColumns) != 1 || fk.RefColumns[0] != "table.organisations.column.id" {
		t.Errorf("Unexpected foreign key ref columns: %v", fk.RefColumns)
	}

	// Test Index parsing manually since audit_logs.star doesn't have it yet
	t.Run("index parsing", func(t *testing.T) {
		const source = `
table(
    name = "test_table",
    schema = schema.public,
    columns = [column(name="id", type=uuid, nullable=False)],
    indices = [
        index(name="test_idx", columns=["id"], unique=True)
    ]
)
`
		loader := NewLoader()
		thread := &starlark.Thread{Name: "test"}
		globals, err := starlark.ExecFile(thread, "test.star", source, loader.predeclaredGlobals())
		if err != nil {
			t.Fatalf("ExecFile failed: %v", err)
		}
		_ = globals

		if len(loader.config.Tables) != 1 {
			t.Fatalf("Expected 1 table, got %d", len(loader.config.Tables))
		}
		table := loader.config.Tables[0]
		if len(table.Indices) != 1 {
			t.Fatalf("Expected 1 index, got %d", len(table.Indices))
		}
		idx := table.Indices[0]
		if idx.Name != "test_idx" || len(idx.Columns) != 1 || idx.Columns[0] != "id" || !idx.Unique {
			t.Errorf("Unexpected index: %+v", idx)
		}
	})
	// Test Dynamic column access
	t.Run("dynamic column access", func(t *testing.T) {
		const source = `
table(
    name = "user_roles",
    schema = schema.public,
    columns = [
        column(name="id", type=uuid, nullable=False),
        column(name="user_id", type=uuid, nullable=False),
    ],
    primary_key = primary_key(
        columns = [column.id],
    ),
    foreign_keys = [
        foreign_key(
            name = "fk_user_id",
            columns = [column.user_id],
            ref_columns = [table.users.column.id],
            on_update = NO_ACTION,
            on_delete = NO_ACTION,
        ),
    ],
)
`
		loader := NewLoader()
		thread := &starlark.Thread{Name: "test"}
		_, err := starlark.ExecFile(thread, "test.star", source, loader.predeclaredGlobals())
		if err != nil {
			t.Fatalf("ExecFile failed: %v", err)
		}

		if len(loader.config.Tables) != 1 {
			t.Fatalf("Expected 1 table, got %d", len(loader.config.Tables))
		}
		table := loader.config.Tables[0]
		if len(table.ForeignKeys) != 1 {
			t.Fatalf("Expected 1 foreign key, got %d", len(table.ForeignKeys))
		}
		fk := table.ForeignKeys[0]
		if fk.Columns[0] != "user_id" {
			t.Errorf("Expected user_id, got %s", fk.Columns[0])
		}
	})

	t.Run("SET_NULL action", func(t *testing.T) {
		const source = `
table(
    name = "user_roles",
    schema = schema.public,
    columns = [
        column(name="id", type=uuid, nullable=False),
        column(name="user_id", type=uuid, nullable=True),
    ],
    primary_key = primary_key(
        columns = [column.id],
    ),
    foreign_keys = [
        foreign_key(
            name = "fk_user_id",
            columns = [column.user_id],
            ref_columns = [table.users.column.id],
            on_update = SET_NULL,
            on_delete = SET_NULL,
        ),
    ],
)
`
		loader := NewLoader()
		thread := &starlark.Thread{Name: "test"}
		_, err := starlark.ExecFile(thread, "test.star", source, loader.predeclaredGlobals())
		if err != nil {
			t.Fatalf("ExecFile failed: %v", err)
		}

		if len(loader.config.Tables) != 1 {
			t.Fatalf("Expected 1 table, got %d", len(loader.config.Tables))
		}
		table := loader.config.Tables[0]
		if len(table.ForeignKeys) != 1 {
			t.Fatalf("Expected 1 foreign key, got %d", len(table.ForeignKeys))
		}
		fk := table.ForeignKeys[0]
		if fk.OnUpdate != "SET NULL" {
			t.Errorf("Expected OnUpdate SET NULL, got %s", fk.OnUpdate)
		}
		if fk.OnDelete != "SET NULL" {
			t.Errorf("Expected OnDelete SET NULL, got %s", fk.OnDelete)
		}
	})

	t.Run("RESTRICT and SET_DEFAULT actions", func(t *testing.T) {
		const source = `
table(
    name = "user_roles",
    schema = schema.public,
    columns = [
        column(name="id", type=uuid, nullable=False),
        column(name="user_id", type=uuid, nullable=False),
    ],
    primary_key = primary_key(
        columns = [column.id],
    ),
    foreign_keys = [
        foreign_key(
            name = "fk_user_id",
            columns = [column.user_id],
            ref_columns = [table.users.column.id],
            on_update = RESTRICT,
            on_delete = SET_DEFAULT,
        ),
    ],
)
`
		loader := NewLoader()
		thread := &starlark.Thread{Name: "test"}
		_, err := starlark.ExecFile(thread, "test.star", source, loader.predeclaredGlobals())
		if err != nil {
			t.Fatalf("ExecFile failed: %v", err)
		}

		if len(loader.config.Tables) != 1 {
			t.Fatalf("Expected 1 table, got %d", len(loader.config.Tables))
		}
		table := loader.config.Tables[0]
		if len(table.ForeignKeys) != 1 {
			t.Fatalf("Expected 1 foreign key, got %d", len(table.ForeignKeys))
		}
		fk := table.ForeignKeys[0]
		if fk.OnUpdate != "RESTRICT" {
			t.Errorf("Expected OnUpdate RESTRICT, got %s", fk.OnUpdate)
		}
		if fk.OnDelete != "SET DEFAULT" {
			t.Errorf("Expected OnDelete SET DEFAULT, got %s", fk.OnDelete)
		}
	})
}

func TestTable_ToStarlark(t *testing.T) {
	table := Table{
		Name:   "users",
		Schema: "public",
		Columns: []Column{
			{Name: "id", Type: "uuid", Nullable: false},
			{Name: "name", Type: "character varying(255)", Nullable: true},
		},
		PrimaryKey: PrimaryKey{Columns: []string{"id"}},
	}

	code := table.ToStarlark()
	expected := `table(
    name = "users",
    schema = schema.public,
    columns = [
        column(
            name = "id",
            nullable = False,
            type = uuid,
        ),
        column(
            name = "name",
            nullable = True,
            type = varchar(255),
        ),
    ],
    primary_key = primary_key(
        columns = [
            column.id,
        ],
    ),
)
`
	if code != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, code)
	}
}

func TestConfig_ToStarlark(t *testing.T) {
	config := &Config{
		Tables: []Table{
			{
				Name:   "users",
				Schema: "public",
				Columns: []Column{
					{Name: "id", Type: "uuid", Nullable: false},
					{Name: "email", Type: "character varying(255)", Nullable: true},
					{Name: "created_at", Type: "timestamp", Nullable: false},
				},
				PrimaryKey: PrimaryKey{Columns: []string{"id"}},
				ForeignKeys: []ForeignKey{
					{
						Name:       "users_org_fk",
						Columns:    []string{"id"},
						RefColumns: []string{"table.organisations.column.id"},
						OnUpdate:   "NO ACTION",
						OnDelete:   "CASCADE",
					},
					{
						Name:       "users_manager_fk",
						Columns:    []string{"id"},
						RefColumns: []string{"table.users.column.id"},
						OnUpdate:   "SET NULL",
						OnDelete:   "SET NULL",
					},
					{
						Name:       "users_role_fk",
						Columns:    []string{"id"},
						RefColumns: []string{"table.roles.column.id"},
						OnUpdate:   "RESTRICT",
						OnDelete:   "SET DEFAULT",
					},
				},
				Indices: []Index{
					{Name: "users_email_idx", Columns: []string{"email"}, Unique: true},
				},
			},
		},
	}

	starlarkCode := config.ToStarlark()
	t.Logf("Generated Starlark:\n%s", starlarkCode)

	// Try to parse it back
	loader := NewLoader()
	thread := &starlark.Thread{Name: "test"}
	_, err := starlark.ExecFile(thread, "generated.star", starlarkCode, loader.predeclaredGlobals())
	if err != nil {
		t.Fatalf("Failed to parse generated Starlark: %v", err)
	}

	if len(loader.config.Tables) != 1 {
		t.Fatalf("Expected 1 table, got %d", len(loader.config.Tables))
	}

	table := loader.config.Tables[0]
	if table.Name != "users" {
		t.Errorf("Expected table users, got %s", table.Name)
	}
	if len(table.ForeignKeys) != 3 {
		t.Fatalf("Expected 3 foreign keys, got %d", len(table.ForeignKeys))
	}
	if table.ForeignKeys[0].OnUpdate != "NO ACTION" {
		t.Errorf("Expected OnUpdate NO ACTION, got %s", table.ForeignKeys[0].OnUpdate)
	}
	if table.ForeignKeys[0].OnDelete != "CASCADE" {
		t.Errorf("Expected OnDelete CASCADE, got %s", table.ForeignKeys[0].OnDelete)
	}
	if table.ForeignKeys[1].OnUpdate != "SET NULL" {
		t.Errorf("Expected OnUpdate SET NULL, got %s", table.ForeignKeys[1].OnUpdate)
	}
	if table.ForeignKeys[1].OnDelete != "SET NULL" {
		t.Errorf("Expected OnDelete SET NULL, got %s", table.ForeignKeys[1].OnDelete)
	}
	if table.ForeignKeys[2].OnUpdate != "RESTRICT" {
		t.Errorf("Expected OnUpdate RESTRICT, got %s", table.ForeignKeys[2].OnUpdate)
	}
	if table.ForeignKeys[2].OnDelete != "SET DEFAULT" {
		t.Errorf("Expected OnDelete SET DEFAULT, got %s", table.ForeignKeys[2].OnDelete)
	}
	if len(table.Columns) != 3 {
		t.Errorf("Expected 3 columns, got %d", len(table.Columns))
	}
	if table.Columns[1].Type != "character varying(255)" {
		t.Errorf("Expected character varying(255), got %s", table.Columns[1].Type)
	}
	if len(table.Indices) != 1 || table.Indices[0].Name != "users_email_idx" || !table.Indices[0].Unique {
		t.Errorf("Index not parsed correctly: %+v", table.Indices)
	}
}

func TestTable_ToStarlark_WithSlash(t *testing.T) {
	table := Table{
		Name:   "myschema/users",
		Schema: "public",
		Columns: []Column{
			{Name: "id", Type: "uuid", Nullable: false},
		},
	}

	targetDir := "test_gen_slash"
	defer os.RemoveAll(targetDir)

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(targetDir, table.Name+".star")
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		t.Fatalf("failed to create directory for %s: %v", filename, err)
	}

	code := table.ToStarlark()
	if err := os.WriteFile(filename, []byte(code), 0644); err != nil {
		t.Fatalf("failed to write file %s: %v", filename, err)
	}

	if _, err := os.Stat(filepath.Join(targetDir, "myschema", "users.star")); err != nil {
		t.Errorf("Expected file myschema/users.star to exist, got error: %v", err)
	}
}

func TestLoader_AllNewPostgresFeatures(t *testing.T) {
	const source = `
extension(name = "pgcrypto")
schema(name = "analytics")
enum(name = "status", schema = schema.analytics, values = ["pending", "active"])
composite_type(
    name = "address",
    schema = schema.public,
    attributes = [
        composite_attribute(name = "street", type = text),
        composite_attribute(name = "zip", type = char(10)),
    ],
)
range_type(name = "float8range", subtype = double_precision)
domain(
    name = "pos_int",
    type = integer,
    nullable = False,
    check_constraints = [check(name = "pos", expression = "VALUE > 0")],
)
sequence(name = "invoice_seq", increment = 1, start = 100, cache = 10)

table(
    name = "events",
    schema = schema.analytics,
    unlogged = True,
    enable_rls = True,
    force_rls = True,
    partition_by = partition_by(strategy = "RANGE", columns = ["created_at"]),
    columns = [
        column(name = "id", nullable = False, type = bigint, identity = "ALWAYS"),
        column(name = "created_at", nullable = False, type = timestamptz),
        column(name = "payload", nullable = True, type = jsonb),
        column(name = "tags", nullable = True, type = array(text)),
        column(name = "amount", nullable = False, type = numeric(10, 2), default = sql("0")),
        column(name = "amount_cents", nullable = False, type = bigint, generated = "amount * 100"),
    ],
    primary_key = primary_key(columns = [column.id, column.created_at]),
    unique_constraints = [unique(name = "uq_events_id", columns = ["id"], nulls_not_distinct = True)],
    check_constraints = [check(name = "chk_amount", expression = "amount >= 0")],
    indices = [
        index(name = "idx_events_payload", columns = ["payload"], method = "gin", concurrently = True),
        index(name = "idx_events_active", columns = ["created_at"], include = ["id"], where = "payload IS NOT NULL"),
    ],
)

view(name = "recent_events", schema = schema.analytics, query = "SELECT * FROM analytics.events")
materialized_view(name = "event_counts", schema = schema.analytics, query = "SELECT count(*) FROM analytics.events")
function(
    name = "touch_updated_at",
    returns = "trigger",
    language = "plpgsql",
    body = "BEGIN NEW.updated_at = now(); RETURN NEW; END;",
)
procedure(
    name = "cleanup_events",
    args = [arg(name = "days", type = integer)],
    language = "sql",
    body = "DELETE FROM analytics.events;",
)
trigger(
    name = "trg_touch",
    schema = schema.analytics,
    table = "events",
    timing = "BEFORE",
    events = ["UPDATE"],
    function = "touch_updated_at",
)
policy(
    name = "events_read",
    schema = schema.analytics,
    table = "events",
    command = "SELECT",
    roles = ["app_user"],
    using = "true",
)
role(name = "app_user", login = True)
grant(privileges = ["SELECT"], object_type = "TABLE", object_name = "events", schema = schema.analytics, to = "app_user")
default_privilege(in_schema = schema.analytics, privileges = ["SELECT"], on_object_type = "TABLES", to = "app_user")
comment(object_type = "TABLE", target = "analytics.events", text = "Analytics events")
`
	loader := NewLoader()
	thread := &starlark.Thread{Name: "test-all"}
	if _, err := starlark.ExecFile(thread, "all.star", source, loader.predeclaredGlobals()); err != nil {
		t.Fatalf("ExecFile failed: %v", err)
	}

	cfg := loader.config
	if len(cfg.Extensions) != 1 || cfg.Extensions[0].Name != "pgcrypto" {
		t.Errorf("unexpected extensions: %+v", cfg.Extensions)
	}
	if len(cfg.Schemas) != 1 || cfg.Schemas[0].Name != "analytics" {
		t.Errorf("unexpected schemas: %+v", cfg.Schemas)
	}
	if len(cfg.Enums) != 1 || len(cfg.Enums[0].Values) != 2 {
		t.Errorf("unexpected enums: %+v", cfg.Enums)
	}
	if len(cfg.CompositeTypes) != 1 || len(cfg.CompositeTypes[0].Attributes) != 2 {
		t.Errorf("unexpected composite types: %+v", cfg.CompositeTypes)
	}
	if len(cfg.RangeTypes) != 1 || cfg.RangeTypes[0].Subtype != "double precision" {
		t.Errorf("unexpected range types: %+v", cfg.RangeTypes)
	}
	if len(cfg.Domains) != 1 || len(cfg.Domains[0].CheckConstraints) != 1 {
		t.Errorf("unexpected domains: %+v", cfg.Domains)
	}
	if len(cfg.Sequences) != 1 || *cfg.Sequences[0].Start != 100 {
		t.Errorf("unexpected sequences: %+v", cfg.Sequences)
	}
	if len(cfg.Tables) != 1 || cfg.Tables[0].Schema != "analytics" || !cfg.Tables[0].Unlogged || !cfg.Tables[0].EnableRLS {
		t.Errorf("unexpected tables: %+v", cfg.Tables)
	}
	if len(cfg.Views) != 1 || len(cfg.MaterializedViews) != 1 || len(cfg.Functions) != 1 || len(cfg.Procedures) != 1 {
		t.Errorf("unexpected views/routines counts")
	}
	if len(cfg.Triggers) != 1 || len(cfg.Policies) != 1 || len(cfg.Roles) != 1 || len(cfg.Grants) != 1 || len(cfg.DefaultPrivileges) != 1 || len(cfg.Comments) != 1 {
		t.Errorf("unexpected triggers/policies/roles/grants/comments counts")
	}
}
