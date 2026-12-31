package starlark

import (
	"fmt"
	"strings"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// Table represents a table definition from Starlark
type Table struct {
	Name        string
	Schema      string
	Columns     []Column
	PrimaryKey  PrimaryKey
	ForeignKeys []ForeignKey
	Indices     []Index
}

// Column represents a column definition
type Column struct {
	Name     string
	Nullable bool
	Type     string
	Default  string
}

// PrimaryKey represents a primary key definition
type PrimaryKey struct {
	Columns []string
}

// ForeignKey represents a foreign key definition
type ForeignKey struct {
	Name       string
	Columns    []string
	RefColumns []string
	OnUpdate   string
	OnDelete   string
}

// Index represents an index definition
type Index struct {
	Name    string
	Columns []string
	Unique  bool
}

// Config is the result of loading Starlark files
type Config struct {
	Tables []Table
}

func (t Table) ToStarlark() string {
	var sb strings.Builder
	sb.WriteString("table(\n")
	sb.WriteString(fmt.Sprintf("    name = %q,\n", t.Name))
	sb.WriteString(fmt.Sprintf("    schema = schema.%s,\n", t.Schema))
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

		// Check for known types to use bare names, otherwise use function call or string
		typeStr := col.Type
		switch typeStr {
		case "uuid", "timestamp", "text":
			// These are bare globals in Starlark
			sb.WriteString(fmt.Sprintf("            type = %s,\n", typeStr))
		default:
			if strings.HasPrefix(typeStr, "character varying(") {
				nStr := strings.TrimPrefix(typeStr, "character varying(")
				nStr = strings.TrimSuffix(nStr, ")")
				sb.WriteString(fmt.Sprintf("            type = varchar(%s),\n", nStr))
			} else {
				sb.WriteString(fmt.Sprintf("            type = %q,\n", typeStr))
			}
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
				// RefColumns are stored as strings "table.T.column.C"
				sb.WriteString(c)
			}
			sb.WriteString("],\n")
			sb.WriteString(fmt.Sprintf("            on_update = %s,\n", formatAction(fk.OnUpdate)))
			sb.WriteString(fmt.Sprintf("            on_delete = %s,\n", formatAction(fk.OnDelete)))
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

func (c Config) ToStarlark() string {
	var sb strings.Builder
	for i, t := range c.Tables {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(t.ToStarlark())
	}
	return sb.String()
}

// Loader is responsible for loading Starlark configuration files
type Loader struct {
	config Config
}

// NewLoader creates a new Starlark loader
func NewLoader() *Loader {
	return &Loader{
		config: Config{},
	}
}

// Load loads configuration from multiple Starlark files
func (l *Loader) Load(files ...string) (*Config, error) {
	thread := &starlark.Thread{Name: "hyas-loader"}

	for _, file := range files {
		predeclared := l.predeclaredGlobals()

		globals, err := starlark.ExecFile(thread, file, nil, predeclared)
		if err != nil {
			return nil, fmt.Errorf("failed to execute %s: %w", file, err)
		}

		// The `table` function in Starlark will populate l.config.Tables via its side effect or we could collect from globals
		// Looking at audit_logs.star, it's just a call to `table(...)`.
		// If it's a top-level call, we need to make sure the `table` function we provide actually stores the result.
		_ = globals
	}

	return &l.config, nil
}

func (l *Loader) predeclaredGlobals() starlark.StringDict {
	// Define constants/enums
	CASCADE := starlark.String("CASCADE")
	NO_ACTION := starlark.String("NO ACTION")
	SET_NULL := starlark.String("SET NULL")
	RESTRICT := starlark.String("RESTRICT")
	SET_DEFAULT := starlark.String("SET DEFAULT")

	// Define schemas
	schema := starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"public": starlark.String("public"),
	})

	// Define types (as strings for now)
	uuid := starlark.String("uuid")
	timestamp := starlark.String("timestamp")
	text := starlark.String("text")

	// Helper for namespaced column access in audit_logs.star:
	// primary_key(columns = [column.id])
	// foreign_key(columns = [column.organisation_id], ref_columns = [table.organisations.column.id])

	// 'column' as a value that is also a function
	column := &callableStruct{
		Struct: starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{}),
		fn:     starlark.NewBuiltin("column", l.columnFunc),
	}

	// 'table' as a value that is also a function
	// and nested namespaces
	table := &callableStruct{
		Struct: starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{}),
		fn:     starlark.NewBuiltin("table", l.tableFunc),
	}

	return starlark.StringDict{
		"table":       table,
		"column":      column,
		"primary_key": starlark.NewBuiltin("primary_key", l.primaryKeyFunc),
		"foreign_key": starlark.NewBuiltin("foreign_key", l.foreignKeyFunc),
		"index":       starlark.NewBuiltin("index", l.indexFunc),
		"schema":      schema,
		"uuid":        uuid,
		"timestamp":   timestamp,
		"text":        text,
		"CASCADE":     CASCADE,
		"NO_ACTION":   NO_ACTION,
		"SET_NULL":    SET_NULL,
		"RESTRICT":    RESTRICT,
		"SET_DEFAULT": SET_DEFAULT,
		"sql": starlark.NewBuiltin("sql", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var expr string
			if err := starlark.UnpackArgs(b.Name(), args, kwargs, "expr", &expr); err != nil {
				return nil, err
			}
			return starlark.String(fmt.Sprintf("SQL:%s", expr)), nil
		}),
		"varchar": starlark.NewBuiltin("varchar", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var n int
			if err := starlark.UnpackArgs(b.Name(), args, kwargs, "n", &n); err != nil {
				return nil, err
			}
			return starlark.String(fmt.Sprintf("character varying(%d)", n)), nil
		}),
	}
}

type callableStruct struct {
	*starlarkstruct.Struct
	fn   starlark.Callable
	name string
}

func (c *callableStruct) String() string {
	return c.Name()
}

func (c *callableStruct) Type() string          { return "callable_struct" }
func (c *callableStruct) Truth() starlark.Bool  { return c.Struct.Truth() }
func (c *callableStruct) Hash() (uint32, error) { return c.Struct.Hash() }

func (c *callableStruct) Attr(name string) (starlark.Value, error) {
	val, err := c.Struct.Attr(name)
	if err == nil {
		return val, nil
	}
	// Dynamic attribute access returns a new callableStruct with the name appended
	return &callableStruct{
		Struct: starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{}),
		fn:     c.fn,
		name:   c.Name() + "." + name,
	}, nil
}
func (c *callableStruct) AttrNames() []string { return c.Struct.AttrNames() }

func (c *callableStruct) CallInternal(thread *starlark.Thread, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	return c.fn.CallInternal(thread, args, kwargs)
}

func (c *callableStruct) Name() string {
	if c.name != "" {
		return c.name
	}
	if n, ok := c.fn.(interface{ Name() string }); ok {
		return n.Name()
	}
	return "callable_struct"
}

// Ensure it implements starlark.Value and starlark.Callable
var _ starlark.Value = (*callableStruct)(nil)
var _ starlark.Callable = (*callableStruct)(nil)
var _ starlark.HasAttrs = (*callableStruct)(nil)

func (l *Loader) tableFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name        string
		schema      string
		columns     *starlark.List
		primaryKey  *starlarkstruct.Struct
		foreignKeys *starlark.List
		indices     *starlark.List
	)

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"schema", &schema,
		"columns", &columns,
		"primary_key?", &primaryKey,
		"foreign_keys?", &foreignKeys,
		"indices?", &indices,
	); err != nil {
		return nil, err
	}

	table := Table{
		Name:   name,
		Schema: schema,
	}

	// Parse columns
	for i := range columns.Len() {
		item := columns.Index(i)
		s, ok := item.(*starlarkstruct.Struct)
		if !ok {
			return nil, fmt.Errorf("column must be a struct, got %T", item)
		}

		var col Column
		if val, err := s.Attr("name"); err == nil {
			col.Name = val.(starlark.String).GoString()
		}
		if val, err := s.Attr("nullable"); err == nil {
			col.Nullable = bool(val.(starlark.Bool))
		}
		if val, err := s.Attr("type"); err == nil {
			col.Type = val.(starlark.String).GoString()
		}
		if val, err := s.Attr("default"); err == nil {
			col.Default = val.(starlark.String).GoString()
		}
		table.Columns = append(table.Columns, col)
	}

	// Parse primary key
	if primaryKey != nil {
		if val, err := primaryKey.Attr("columns"); err == nil {
			pkColumns := val.(*starlark.List)
			for i := range pkColumns.Len() {
				table.PrimaryKey.Columns = append(table.PrimaryKey.Columns, l.valToString(pkColumns.Index(i)))
			}
		}
	}

	// Parse foreign keys
	if foreignKeys != nil {
		for i := range foreignKeys.Len() {
			item := foreignKeys.Index(i)
			s, ok := item.(*starlarkstruct.Struct)
			if !ok {
				return nil, fmt.Errorf("foreign_key must be a struct, got %T", item)
			}

			var fk ForeignKey
			if val, err := s.Attr("name"); err == nil {
				fk.Name = val.(starlark.String).GoString()
			}
			if val, err := s.Attr("columns"); err == nil {
				fkCols := val.(*starlark.List)
				for j := range fkCols.Len() {
					fk.Columns = append(fk.Columns, l.valToString(fkCols.Index(j)))
				}
			}
			if val, err := s.Attr("ref_columns"); err == nil {
				refCols := val.(*starlark.List)
				for j := range refCols.Len() {
					fk.RefColumns = append(fk.RefColumns, l.valToString(refCols.Index(j)))
				}
			}
			if val, err := s.Attr("on_update"); err == nil {
				fk.OnUpdate = val.(starlark.String).GoString()
			}
			if val, err := s.Attr("on_delete"); err == nil {
				fk.OnDelete = val.(starlark.String).GoString()
			}
			table.ForeignKeys = append(table.ForeignKeys, fk)
		}
	}

	// Parse indices
	if indices != nil {
		for i := range indices.Len() {
			item := indices.Index(i)
			s, ok := item.(*starlarkstruct.Struct)
			if !ok {
				return nil, fmt.Errorf("index must be a struct, got %T", item)
			}

			var idx Index
			if val, err := s.Attr("name"); err == nil {
				idx.Name = val.(starlark.String).GoString()
			}
			if val, err := s.Attr("columns"); err == nil {
				idxCols := val.(*starlark.List)
				for j := range idxCols.Len() {
					idx.Columns = append(idx.Columns, l.valToString(idxCols.Index(j)))
				}
			}
			if val, err := s.Attr("unique"); err == nil {
				idx.Unique = bool(val.(starlark.Bool))
			}
			table.Indices = append(table.Indices, idx)
		}
	}

	l.config.Tables = append(l.config.Tables, table)

	return starlark.None, nil
}

func (l *Loader) columnFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name     string
		nullable bool
		typ      string
		def      string
	)

	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "name", &name, "nullable", &nullable, "type", &typ, "default?", &def); err != nil {
		return nil, err
	}

	// Return a struct representing the column
	dict := starlark.StringDict{
		"name":     starlark.String(name),
		"nullable": starlark.Bool(nullable),
		"type":     starlark.String(typ),
	}
	if def != "" {
		dict["default"] = starlark.String(def)
	}
	col := starlarkstruct.FromStringDict(starlarkstruct.Default, dict)

	// To handle column.name access in Starlark (like column.id in primary_key)
	// We'll also return it so it can be assigned to 'column' global if needed.
	// But in audit_logs.star, it's used inside the table() call.
	// The primary_key call uses column.id. This means 'column' must be a global struct
	// that has 'id' as a member.
	// This is tricky because 'column' is also a function.

	return col, nil
}

func (l *Loader) primaryKeyFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var columns *starlark.List
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "columns", &columns); err != nil {
		return nil, err
	}

	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"columns": columns,
	}), nil
}

func (l *Loader) foreignKeyFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name       string
		columns    *starlark.List
		refColumns *starlark.List
		onUpdate   string
		onDelete   string
	)

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"columns", &columns,
		"ref_columns", &refColumns,
		"on_update", &onUpdate,
		"on_delete", &onDelete,
	); err != nil {
		return nil, err
	}

	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":        starlark.String(name),
		"columns":     columns,
		"ref_columns": refColumns,
		"on_update":   starlark.String(onUpdate),
		"on_delete":   starlark.String(onDelete),
	}), nil
}

func (l *Loader) indexFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name    string
		columns *starlark.List
		unique  bool
	)

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"columns", &columns,
		"unique?", &unique,
	); err != nil {
		return nil, err
	}

	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":    starlark.String(name),
		"columns": columns,
		"unique":  starlark.Bool(unique),
	}), nil
}

// valToString tries to get a string name from a value (like a column struct or table.column)
func (l *Loader) valToString(v starlark.Value) string {
	if s, ok := v.(starlark.String); ok {
		return string(s)
	}
	if cs, ok := v.(*callableStruct); ok {
		name := cs.Name()
		if strings.HasPrefix(name, "column.") {
			return strings.TrimPrefix(name, "column.")
		}
		return name
	}
	if st, ok := v.(*starlarkstruct.Struct); ok {
		// Try to get "name" field if it's a column struct
		if nameVal, err := st.Attr("name"); err == nil {
			if name, ok := nameVal.(starlark.String); ok {
				return string(name)
			}
		}
	}
	return v.String()
}

// unpackStruct is a helper to unpack starlark.Struct into a Go struct
// This is a simplified version, ideally we'd use something more robust.
func (l *Loader) unpackStruct(s *starlarkstruct.Struct, out any) error {
	// For simplicity, we'll manually unpack in the calling functions or use reflection.
	// Since I'm using it as a placeholder, I'll update it to actually do something basic if needed.
	// But let's fix the calls instead.
	return nil
}

func (l *Loader) getAttr(s *starlarkstruct.Struct, name string) (starlark.Value, bool) {
	v, err := s.Attr(name)
	if err != nil {
		return nil, false
	}
	return v, true
}
