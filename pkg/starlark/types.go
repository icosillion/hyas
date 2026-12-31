package starlark

import (
	"fmt"
	"strings"
)

// Extension represents a PostgreSQL extension.
type Extension struct {
	Name    string
	Schema  string
	Version string
	Cascade bool
}

// Schema represents a PostgreSQL namespace.
type Schema struct {
	Name  string
	Owner string
}

// Enum represents a PostgreSQL ENUM type.
type Enum struct {
	Name   string
	Schema string
	Values []string
}

// CompositeAttribute represents a field in a composite type.
type CompositeAttribute struct {
	Name      string
	Type      string
	Collation string
}

// CompositeType represents a PostgreSQL composite type.
type CompositeType struct {
	Name       string
	Schema     string
	Attributes []CompositeAttribute
}

// RangeType represents a PostgreSQL range type.
type RangeType struct {
	Name               string
	Schema             string
	Subtype            string
	SubtypeOpClass     string
	Collation          string
	Canonical          string
	SubtypeDiff        string
	MultirangeTypeName string
}

// Domain represents a PostgreSQL domain.
type Domain struct {
	Name             string
	Schema           string
	Type             string
	Nullable         bool
	Default          string
	Collation        string
	CheckConstraints []CheckConstraint
}

// Sequence represents a PostgreSQL sequence.
type Sequence struct {
	Name      string
	Schema    string
	DataType  string
	Increment *int64
	MinValue  *int64
	MaxValue  *int64
	Start     *int64
	Cache     *int64
	Cycle     bool
	OwnedBy   string
}

// PartitionSpec represents declarative partitioning on a parent table.
type PartitionSpec struct {
	Strategy string // RANGE, LIST, HASH
	Columns  []string
}

// PartitionOfSpec represents a child partition attached to a parent table.
type PartitionOfSpec struct {
	Parent    string
	ForValues string
	Default   bool
}

// Table represents a table definition from Starlark.
type Table struct {
	Name                 string
	Schema               string
	RenamedFrom          string
	Unlogged             bool
	Inherits             []string
	PartitionBy          *PartitionSpec
	PartitionOf          *PartitionOfSpec
	Columns              []Column
	PrimaryKey           PrimaryKey
	ForeignKeys          []ForeignKey
	UniqueConstraints    []UniqueConstraint
	CheckConstraints     []CheckConstraint
	ExclusionConstraints []ExclusionConstraint
	Indices              []Index
	EnableRLS            bool
	ForceRLS             bool
	StorageParams        []string
	Tablespace           string
	Owner                string
}

// Column represents a column definition.
type Column struct {
	Name             string
	RenamedFrom      string
	Nullable         bool
	Type             string
	Default          string
	Using            string
	Identity         string // ALWAYS, BY DEFAULT
	IdentityOptions  string
	Generated        string
	GeneratedStorage string // STORED, VIRTUAL
	Collation        string
	Storage          string // PLAIN, EXTERNAL, EXTENDED, MAIN, DEFAULT
	Compression      string // pglz, lz4
}

// PrimaryKey represents a primary key definition.
type PrimaryKey struct {
	Name              string
	Columns           []string
	Deferrable        bool
	InitiallyDeferred bool
}

// ForeignKey represents a foreign key definition.
type ForeignKey struct {
	Name              string
	Columns           []string
	RefColumns        []string
	OnUpdate          string
	OnDelete          string
	Match             string
	Deferrable        bool
	InitiallyDeferred bool
	NotValid          bool
}

// UniqueConstraint represents a table-level UNIQUE constraint.
type UniqueConstraint struct {
	Name              string
	Columns           []string
	NullsNotDistinct  bool
	Deferrable        bool
	InitiallyDeferred bool
}

// CheckConstraint represents a CHECK constraint.
type CheckConstraint struct {
	Name       string
	Expression string
	NoInherit  bool
	NotValid   bool
}

// ExclusionConstraint represents an EXCLUDE constraint.
type ExclusionConstraint struct {
	Name              string
	Method            string
	Elements          []string
	Where             string
	Deferrable        bool
	InitiallyDeferred bool
}

// Index represents an index definition.
type Index struct {
	Name             string
	Columns          []string
	Unique           bool
	Method           string
	Where            string
	Include          []string
	Concurrently     bool
	NullsNotDistinct bool
	Tablespace       string
	With             []string
}

// View represents a PostgreSQL view.
type View struct {
	Name            string
	Schema          string
	Query           string
	OrReplace       bool
	WithCheckOption string
	SecurityInvoker bool
	Owner           string
}

// MaterializedView represents a PostgreSQL materialized view.
type MaterializedView struct {
	Name          string
	Schema        string
	Query         string
	WithData      bool
	Tablespace    string
	StorageParams []string
	Indices       []Index
	Owner         string
}

// FunctionArg represents a parameter of a function or procedure.
type FunctionArg struct {
	Name    string
	Type    string
	Mode    string // IN, OUT, INOUT, VARIADIC
	Default string
}

// Function represents a PostgreSQL function.
type Function struct {
	Name            string
	Schema          string
	Args            []FunctionArg
	Returns         string
	Language        string
	Body            string
	Volatility      string // IMMUTABLE, STABLE, VOLATILE
	SecurityDefiner bool
	Strict          bool
	Parallel        string // UNSAFE, RESTRICTED, SAFE
	Owner           string
}

// Procedure represents a PostgreSQL stored procedure.
type Procedure struct {
	Name            string
	Schema          string
	Args            []FunctionArg
	Language        string
	Body            string
	SecurityDefiner bool
	Owner           string
}

// Trigger represents a PostgreSQL trigger.
type Trigger struct {
	Name          string
	Schema        string
	Table         string
	Timing        string   // BEFORE, AFTER, INSTEAD OF
	Events        []string // INSERT, UPDATE, DELETE, TRUNCATE
	UpdateColumns []string
	ForEach       string // ROW, STATEMENT
	When          string
	Function      string
}

// Policy represents a Row-Level Security policy.
type Policy struct {
	Name       string
	Schema     string
	Table      string
	Permissive bool
	Command    string // ALL, SELECT, INSERT, UPDATE, DELETE
	Roles      []string
	Using      string
	WithCheck  string
}

// Role represents a PostgreSQL role.
type Role struct {
	Name            string
	Login           bool
	Superuser       bool
	CreateDB        bool
	CreateRole      bool
	Inherit         bool
	Replication     bool
	BypassRLS       bool
	ConnectionLimit *int
	InRoles         []string
}

// Grant represents a GRANT privilege statement.
type Grant struct {
	Privileges      []string
	ObjectType      string
	ObjectName      string
	Schema          string
	To              string
	WithGrantOption bool
}

// DefaultPrivilege represents ALTER DEFAULT PRIVILEGES.
type DefaultPrivilege struct {
	ForRole         string
	InSchema        string
	Privileges      []string
	OnObjectType    string
	To              string
	WithGrantOption bool
}

// Comment represents a COMMENT ON statement.
type Comment struct {
	ObjectType string
	Target     string
	Text       string
}

// Config is the result of loading Starlark files.
type Config struct {
	Extensions        []Extension
	Schemas           []Schema
	Enums             []Enum
	CompositeTypes    []CompositeType
	RangeTypes        []RangeType
	Domains           []Domain
	Sequences         []Sequence
	Tables            []Table
	Views             []View
	MaterializedViews []MaterializedView
	Functions         []Function
	Procedures        []Procedure
	Triggers          []Trigger
	Policies          []Policy
	Roles             []Role
	Grants            []Grant
	DefaultPrivileges []DefaultPrivilege
	Comments          []Comment
}

// NormalizeType normalizes common PostgreSQL udt_name / type aliases to canonical forms.
func NormalizeType(t string) string {
	t = strings.TrimSpace(t)
	switch strings.ToLower(t) {
	case "int4", "int":
		return "integer"
	case "int8":
		return "bigint"
	case "int2":
		return "smallint"
	case "bool":
		return "boolean"
	case "float4":
		return "real"
	case "float8":
		return "double precision"
	case "timestamptz":
		return "timestamp with time zone"
	case "timetz":
		return "time with time zone"
	case "varchar":
		return "character varying"
	case "bpchar":
		return "character"
	default:
		if strings.HasPrefix(t, "_") {
			return NormalizeType(strings.TrimPrefix(t, "_")) + "[]"
		}
		return t
	}
}

func formatStarlarkType(typeStr string) string {
	switch typeStr {
	case "uuid", "timestamp", "text", "integer", "bigint", "smallint", "boolean",
		"json", "jsonb", "date", "time", "interval", "bytea", "inet", "cidr",
		"macaddr", "tsvector", "tsquery", "real", "serial", "bigserial", "smallserial":
		return typeStr
	case "double precision":
		return "double_precision"
	case "timestamp with time zone":
		return "timestamptz"
	case "time with time zone":
		return "timetz"
	default:
		if strings.HasPrefix(typeStr, "character varying(") && strings.HasSuffix(typeStr, ")") {
			nStr := strings.TrimSuffix(strings.TrimPrefix(typeStr, "character varying("), ")")
			return fmt.Sprintf("varchar(%s)", nStr)
		}
		if strings.HasPrefix(typeStr, "character(") && strings.HasSuffix(typeStr, ")") {
			nStr := strings.TrimSuffix(strings.TrimPrefix(typeStr, "character("), ")")
			return fmt.Sprintf("char(%s)", nStr)
		}
		return fmt.Sprintf("%q", typeStr)
	}
}

// ToStarlark serializes a Table into Starlark syntax.
func (t Table) ToStarlark() string {
	var sb strings.Builder
	schemaName := t.Schema
	if schemaName == "" {
		schemaName = "public"
	}
	sb.WriteString("table(\n")
	sb.WriteString(fmt.Sprintf("    name = %q,\n", t.Name))
	sb.WriteString(fmt.Sprintf("    schema = schema.%s,\n", schemaName))
	if t.Unlogged {
		sb.WriteString("    unlogged = True,\n")
	}
	if t.EnableRLS {
		sb.WriteString("    enable_rls = True,\n")
	}
	if t.ForceRLS {
		sb.WriteString("    force_rls = True,\n")
	}
	sb.WriteString("    columns = [\n")
	for _, col := range t.Columns {
		sb.WriteString("        column(\n")
		sb.WriteString(fmt.Sprintf("            name = %q,\n", col.Name))
		nullable := "False"
		if col.Nullable {
			nullable = "True"
		}
		sb.WriteString(fmt.Sprintf("            nullable = %s,\n", nullable))

		if col.Default != "" {
			def := col.Default
			if strings.HasPrefix(def, "SQL:") {
				sb.WriteString(fmt.Sprintf("            default = sql(%q),\n", strings.TrimPrefix(def, "SQL:")))
			} else {
				sb.WriteString(fmt.Sprintf("            default = %q,\n", def))
			}
		}

		sb.WriteString(fmt.Sprintf("            type = %s,\n", formatStarlarkType(col.Type)))
		if col.Identity != "" {
			sb.WriteString(fmt.Sprintf("            identity = %q,\n", col.Identity))
		}
		if col.Generated != "" {
			sb.WriteString(fmt.Sprintf("            generated = %q,\n", col.Generated))
		}
		if col.Collation != "" {
			sb.WriteString(fmt.Sprintf("            collation = %q,\n", col.Collation))
		}
		sb.WriteString("        ),\n")
	}
	sb.WriteString("    ],\n")

	if len(t.PrimaryKey.Columns) > 0 {
		sb.WriteString("    primary_key = primary_key(\n")
		sb.WriteString("        columns = [\n")
		for _, pkCol := range t.PrimaryKey.Columns {
			sb.WriteString(fmt.Sprintf("            column.%s,\n", pkCol))
		}
		sb.WriteString("        ],\n")
		sb.WriteString("    ),\n")
	}

	if len(t.ForeignKeys) > 0 {
		sb.WriteString("    foreign_keys = [\n")
		for _, fk := range t.ForeignKeys {
			sb.WriteString("        foreign_key(\n")
			sb.WriteString(fmt.Sprintf("            name = %q,\n", fk.Name))
			sb.WriteString("            columns = [")
			for j, c := range fk.Columns {
				if j > 0 {
					sb.WriteString(", ")
				}
				sb.WriteString(fmt.Sprintf("column.%s", c))
			}
			sb.WriteString("],\n")
			sb.WriteString("            ref_columns = [")
			for j, c := range fk.RefColumns {
				if j > 0 {
					sb.WriteString(", ")
				}
				sb.WriteString(c)
			}
			sb.WriteString("],\n")
			sb.WriteString(fmt.Sprintf("            on_update = %s,\n", formatAction(fk.OnUpdate)))
			sb.WriteString(fmt.Sprintf("            on_delete = %s,\n", formatAction(fk.OnDelete)))
			sb.WriteString("        ),\n")
		}
		sb.WriteString("    ],\n")
	}

	if len(t.UniqueConstraints) > 0 {
		sb.WriteString("    unique_constraints = [\n")
		for _, uq := range t.UniqueConstraints {
			sb.WriteString("        unique(\n")
			sb.WriteString(fmt.Sprintf("            name = %q,\n", uq.Name))
			sb.WriteString("            columns = [")
			for j, c := range uq.Columns {
				if j > 0 {
					sb.WriteString(", ")
				}
				sb.WriteString(fmt.Sprintf("%q", c))
			}
			sb.WriteString("],\n")
			if uq.NullsNotDistinct {
				sb.WriteString("            nulls_not_distinct = True,\n")
			}
			sb.WriteString("        ),\n")
		}
		sb.WriteString("    ],\n")
	}

	if len(t.CheckConstraints) > 0 {
		sb.WriteString("    check_constraints = [\n")
		for _, chk := range t.CheckConstraints {
			sb.WriteString("        check(\n")
			sb.WriteString(fmt.Sprintf("            name = %q,\n", chk.Name))
			sb.WriteString(fmt.Sprintf("            expression = %q,\n", chk.Expression))
			if chk.NoInherit {
				sb.WriteString("            no_inherit = True,\n")
			}
			sb.WriteString("        ),\n")
		}
		sb.WriteString("    ],\n")
	}

	if len(t.Indices) > 0 {
		sb.WriteString("    indices = [\n")
		for _, idx := range t.Indices {
			sb.WriteString("        index(\n")
			sb.WriteString(fmt.Sprintf("            name = %q,\n", idx.Name))
			sb.WriteString("            columns = [")
			for j, c := range idx.Columns {
				if j > 0 {
					sb.WriteString(", ")
				}
				sb.WriteString(fmt.Sprintf("%q", c))
			}
			sb.WriteString("],\n")
			if idx.Unique {
				sb.WriteString("            unique = True,\n")
			}
			if idx.Method != "" && idx.Method != "btree" {
				sb.WriteString(fmt.Sprintf("            method = %q,\n", idx.Method))
			}
			if idx.Where != "" {
				sb.WriteString(fmt.Sprintf("            where = %q,\n", idx.Where))
			}
			if len(idx.Include) > 0 {
				sb.WriteString("            include = [")
				for j, c := range idx.Include {
					if j > 0 {
						sb.WriteString(", ")
					}
					sb.WriteString(fmt.Sprintf("%q", c))
				}
				sb.WriteString("],\n")
			}
			sb.WriteString("        ),\n")
		}
		sb.WriteString("    ],\n")
	}

	sb.WriteString(")\n")
	return sb.String()
}

func formatAction(action string) string {
	switch action {
	case "NO ACTION":
		return "NO_ACTION"
	case "SET NULL":
		return "SET_NULL"
	case "SET DEFAULT":
		return "SET_DEFAULT"
	default:
		return action
	}
}

// ToStarlark serializes the entire Config into Starlark syntax.
func (c Config) ToStarlark() string {
	var parts []string

	for _, ext := range c.Extensions {
		parts = append(parts, fmt.Sprintf("extension(name = %q)\n", ext.Name))
	}
	for _, s := range c.Schemas {
		if s.Name != "public" {
			parts = append(parts, fmt.Sprintf("schema(name = %q)\n", s.Name))
		}
	}
	for _, e := range c.Enums {
		vals := make([]string, len(e.Values))
		for i, v := range e.Values {
			vals[i] = fmt.Sprintf("%q", v)
		}
		parts = append(parts, fmt.Sprintf("enum(\n    name = %q,\n    schema = schema.%s,\n    values = [%s],\n)\n", e.Name, defaultSchema(e.Schema), strings.Join(vals, ", ")))
	}
	for _, seq := range c.Sequences {
		parts = append(parts, fmt.Sprintf("sequence(\n    name = %q,\n    schema = schema.%s,\n)\n", seq.Name, defaultSchema(seq.Schema)))
	}
	for _, t := range c.Tables {
		parts = append(parts, t.ToStarlark())
	}
	for _, v := range c.Views {
		parts = append(parts, fmt.Sprintf("view(\n    name = %q,\n    schema = schema.%s,\n    query = %q,\n)\n", v.Name, defaultSchema(v.Schema), v.Query))
	}
	for _, mv := range c.MaterializedViews {
		parts = append(parts, fmt.Sprintf("materialized_view(\n    name = %q,\n    schema = schema.%s,\n    query = %q,\n)\n", mv.Name, defaultSchema(mv.Schema), mv.Query))
	}
	for _, fn := range c.Functions {
		parts = append(parts, fmt.Sprintf("function(\n    name = %q,\n    schema = schema.%s,\n    returns = %q,\n    language = %q,\n    body = %q,\n)\n", fn.Name, defaultSchema(fn.Schema), fn.Returns, fn.Language, fn.Body))
	}
	for _, trig := range c.Triggers {
		events := make([]string, len(trig.Events))
		for i, ev := range trig.Events {
			events[i] = fmt.Sprintf("%q", ev)
		}
		parts = append(parts, fmt.Sprintf("trigger(\n    name = %q,\n    schema = schema.%s,\n    table = %q,\n    timing = %q,\n    events = [%s],\n    function = %q,\n)\n", trig.Name, defaultSchema(trig.Schema), trig.Table, trig.Timing, strings.Join(events, ", "), trig.Function))
	}
	for _, pol := range c.Policies {
		parts = append(parts, fmt.Sprintf("policy(\n    name = %q,\n    schema = schema.%s,\n    table = %q,\n    command = %q,\n    using = %q,\n)\n", pol.Name, defaultSchema(pol.Schema), pol.Table, pol.Command, pol.Using))
	}

	return strings.Join(parts, "\n")
}

func defaultSchema(s string) string {
	if s == "" {
		return "public"
	}
	return s
}
