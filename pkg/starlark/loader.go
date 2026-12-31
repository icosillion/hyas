package starlark

import (
	"fmt"
	"strings"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// Loader is responsible for loading Starlark configuration files.
type Loader struct {
	config Config
}

// NewLoader creates a new Starlark loader.
func NewLoader() *Loader {
	return &Loader{
		config: Config{},
	}
}

// Load loads configuration from multiple Starlark files.
func (l *Loader) Load(files ...string) (*Config, error) {
	thread := &starlark.Thread{Name: "hyas-loader"}

	for _, file := range files {
		predeclared := l.predeclaredGlobals()
		if _, err := starlark.ExecFile(thread, file, nil, predeclared); err != nil {
			return nil, fmt.Errorf("failed to execute %s: %w", file, err)
		}
	}

	return &l.config, nil
}

func (l *Loader) predeclaredGlobals() starlark.StringDict {
	// 'column' as a value that is also a function
	column := &callableStruct{
		Struct: starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{}),
		fn:     starlark.NewBuiltin("column", l.columnFunc),
	}

	// 'table' as a value that is also a function
	table := &callableStruct{
		Struct: starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{}),
		fn:     starlark.NewBuiltin("table", l.tableFunc),
	}

	// 'schema' as a callable (schema(name=...)) that also resolves schema.<name> to "<name>"
	schema := &schemaNamespace{
		fn: starlark.NewBuiltin("schema", l.schemaFunc),
	}

	dict := starlark.StringDict{
		// Top-level object constructors
		"extension":         starlark.NewBuiltin("extension", l.extensionFunc),
		"schema":            schema,
		"enum":              starlark.NewBuiltin("enum", l.enumFunc),
		"composite_type":    starlark.NewBuiltin("composite_type", l.compositeTypeFunc),
		"range_type":        starlark.NewBuiltin("range_type", l.rangeTypeFunc),
		"domain":            starlark.NewBuiltin("domain", l.domainFunc),
		"sequence":          starlark.NewBuiltin("sequence", l.sequenceFunc),
		"table":             table,
		"view":              starlark.NewBuiltin("view", l.viewFunc),
		"materialized_view": starlark.NewBuiltin("materialized_view", l.materializedViewFunc),
		"function":          starlark.NewBuiltin("function", l.functionFunc),
		"procedure":         starlark.NewBuiltin("procedure", l.procedureFunc),
		"trigger":           starlark.NewBuiltin("trigger", l.triggerFunc),
		"policy":            starlark.NewBuiltin("policy", l.policyFunc),
		"role":              starlark.NewBuiltin("role", l.roleFunc),
		"grant":             starlark.NewBuiltin("grant", l.grantFunc),
		"default_privilege": starlark.NewBuiltin("default_privilege", l.defaultPrivilegeFunc),
		"comment":           starlark.NewBuiltin("comment", l.commentFunc),

		// Table-nested constructors
		"column":              column,
		"primary_key":         starlark.NewBuiltin("primary_key", l.primaryKeyFunc),
		"foreign_key":         starlark.NewBuiltin("foreign_key", l.foreignKeyFunc),
		"unique":              starlark.NewBuiltin("unique", l.uniqueFunc),
		"check":               starlark.NewBuiltin("check", l.checkFunc),
		"exclude":             starlark.NewBuiltin("exclude", l.excludeFunc),
		"index":               starlark.NewBuiltin("index", l.indexFunc),
		"partition_by":        starlark.NewBuiltin("partition_by", l.partitionByFunc),
		"partition_of":        starlark.NewBuiltin("partition_of", l.partitionOfFunc),
		"composite_attribute": starlark.NewBuiltin("composite_attribute", l.compositeAttrFunc),
		"arg":                 starlark.NewBuiltin("arg", l.functionArgFunc),

		// Referential action constants
		"CASCADE":     starlark.String("CASCADE"),
		"NO_ACTION":   starlark.String("NO ACTION"),
		"SET_NULL":    starlark.String("SET NULL"),
		"RESTRICT":    starlark.String("RESTRICT"),
		"SET_DEFAULT": starlark.String("SET DEFAULT"),

		// Built-in PostgreSQL data type constants
		"uuid":             starlark.String("uuid"),
		"timestamp":        starlark.String("timestamp"),
		"timestamptz":      starlark.String("timestamp with time zone"),
		"text":             starlark.String("text"),
		"smallint":         starlark.String("smallint"),
		"integer":          starlark.String("integer"),
		"bigint":           starlark.String("bigint"),
		"serial":           starlark.String("serial"),
		"bigserial":        starlark.String("bigserial"),
		"smallserial":      starlark.String("smallserial"),
		"boolean":          starlark.String("boolean"),
		"real":             starlark.String("real"),
		"double_precision": starlark.String("double precision"),
		"json":             starlark.String("json"),
		"jsonb":            starlark.String("jsonb"),
		"date":             starlark.String("date"),
		"time":             starlark.String("time"),
		"timetz":           starlark.String("time with time zone"),
		"interval":         starlark.String("interval"),
		"bytea":            starlark.String("bytea"),
		"inet":             starlark.String("inet"),
		"cidr":             starlark.String("cidr"),
		"macaddr":          starlark.String("macaddr"),
		"tsvector":         starlark.String("tsvector"),
		"tsquery":          starlark.String("tsquery"),
		"int4range":        starlark.String("int4range"),
		"int8range":        starlark.String("int8range"),
		"numrange":         starlark.String("numrange"),
		"tsrange":          starlark.String("tsrange"),
		"tstzrange":        starlark.String("tstzrange"),
		"daterange":        starlark.String("daterange"),

		// Helper functions
		"sql": starlark.NewBuiltin("sql", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var expr string
			if err := starlark.UnpackArgs(b.Name(), args, kwargs, "expr", &expr); err != nil {
				return nil, err
			}
			return starlark.String("SQL:" + expr), nil
		}),
		"varchar": starlark.NewBuiltin("varchar", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var n int
			if err := starlark.UnpackArgs(b.Name(), args, kwargs, "n", &n); err != nil {
				return nil, err
			}
			return starlark.String(fmt.Sprintf("character varying(%d)", n)), nil
		}),
		"char": starlark.NewBuiltin("char", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var n int
			if err := starlark.UnpackArgs(b.Name(), args, kwargs, "n", &n); err != nil {
				return nil, err
			}
			return starlark.String(fmt.Sprintf("character(%d)", n)), nil
		}),
		"numeric": numericBuiltin("numeric"),
		"decimal": numericBuiltin("numeric"),
		"bit":     sizedTypeBuiltin("bit"),
		"varbit":  sizedTypeBuiltin("bit varying"),
		"array": starlark.NewBuiltin("array", func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var elem string
			if err := starlark.UnpackArgs(b.Name(), args, kwargs, "type", &elem); err != nil {
				return nil, err
			}
			return starlark.String(elem + "[]"), nil
		}),
	}

	return dict
}

func numericBuiltin(typeName string) *starlark.Builtin {
	return starlark.NewBuiltin(typeName, func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		var precision int
		var scale = -1
		if err := starlark.UnpackArgs(b.Name(), args, kwargs, "precision", &precision, "scale?", &scale); err != nil {
			return nil, err
		}
		if scale >= 0 {
			return starlark.String(fmt.Sprintf("%s(%d,%d)", typeName, precision, scale)), nil
		}
		return starlark.String(fmt.Sprintf("%s(%d)", typeName, precision)), nil
	})
}

func sizedTypeBuiltin(typeName string) *starlark.Builtin {
	return starlark.NewBuiltin(typeName, func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		var n int
		if err := starlark.UnpackArgs(b.Name(), args, kwargs, "n", &n); err != nil {
			return nil, err
		}
		return starlark.String(fmt.Sprintf("%s(%d)", typeName, n)), nil
	})
}

// schemaNamespace allows `schema.public` / `schema.<name>` attribute access
// as well as calling `schema(name=...)` to declare a managed PostgreSQL schema.
type schemaNamespace struct {
	fn starlark.Callable
}

func (s *schemaNamespace) String() string        { return "schema" }
func (s *schemaNamespace) Type() string          { return "schema_namespace" }
func (s *schemaNamespace) Freeze()               {}
func (s *schemaNamespace) Truth() starlark.Bool  { return starlark.True }
func (s *schemaNamespace) Hash() (uint32, error) { return 0, fmt.Errorf("unhashable type: schema_namespace") }
func (s *schemaNamespace) Attr(name string) (starlark.Value, error) {
	return starlark.String(name), nil
}
func (s *schemaNamespace) AttrNames() []string { return []string{"public"} }
func (s *schemaNamespace) Name() string        { return "schema" }
func (s *schemaNamespace) CallInternal(thread *starlark.Thread, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	return s.fn.CallInternal(thread, args, kwargs)
}

type callableStruct struct {
	*starlarkstruct.Struct
	fn   starlark.Callable
	name string
}

func (c *callableStruct) String() string        { return c.Name() }
func (c *callableStruct) Type() string          { return "callable_struct" }
func (c *callableStruct) Truth() starlark.Bool  { return c.Struct.Truth() }
func (c *callableStruct) Hash() (uint32, error) { return c.Struct.Hash() }
func (c *callableStruct) Attr(name string) (starlark.Value, error) {
	if val, err := c.Struct.Attr(name); err == nil {
		return val, nil
	}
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

var (
	_ starlark.Value    = (*callableStruct)(nil)
	_ starlark.Callable = (*callableStruct)(nil)
	_ starlark.HasAttrs = (*callableStruct)(nil)
)

// --- Top-level object constructors ---

func (l *Loader) extensionFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var ext Extension
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &ext.Name,
		"schema?", &ext.Schema,
		"version?", &ext.Version,
		"cascade?", &ext.Cascade,
	); err != nil {
		return nil, err
	}
	l.config.Extensions = append(l.config.Extensions, ext)
	return starlark.None, nil
}

func (l *Loader) schemaFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var s Schema
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &s.Name,
		"owner?", &s.Owner,
	); err != nil {
		return nil, err
	}
	l.config.Schemas = append(l.config.Schemas, s)
	return starlark.String(s.Name), nil
}

func (l *Loader) enumFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name   string
		schema = "public"
		values *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"values", &values,
		"schema?", &schema,
	); err != nil {
		return nil, err
	}
	l.config.Enums = append(l.config.Enums, Enum{
		Name:   name,
		Schema: schema,
		Values: l.listToStrings(values),
	})
	return starlark.None, nil
}

func (l *Loader) compositeAttrFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var name, typ, collation string
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"type", &typ,
		"collation?", &collation,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":      starlark.String(name),
		"type":      starlark.String(typ),
		"collation": starlark.String(collation),
	}), nil
}

func (l *Loader) compositeTypeFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name       string
		schema     = "public"
		attributes *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"attributes", &attributes,
		"schema?", &schema,
	); err != nil {
		return nil, err
	}
	ct := CompositeType{Name: name, Schema: schema}
	if attributes != nil {
		for i := range attributes.Len() {
			s, ok := attributes.Index(i).(*starlarkstruct.Struct)
			if !ok {
				return nil, fmt.Errorf("composite_attribute must be a struct, got %T", attributes.Index(i))
			}
			ct.Attributes = append(ct.Attributes, CompositeAttribute{
				Name:      getStrAttr(s, "name"),
				Type:      getStrAttr(s, "type"),
				Collation: getStrAttr(s, "collation"),
			})
		}
	}
	l.config.CompositeTypes = append(l.config.CompositeTypes, ct)
	return starlark.None, nil
}

func (l *Loader) rangeTypeFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	rt := RangeType{Schema: "public"}
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &rt.Name,
		"subtype", &rt.Subtype,
		"schema?", &rt.Schema,
		"subtype_opclass?", &rt.SubtypeOpClass,
		"collation?", &rt.Collation,
		"canonical?", &rt.Canonical,
		"subtype_diff?", &rt.SubtypeDiff,
		"multirange_type_name?", &rt.MultirangeTypeName,
	); err != nil {
		return nil, err
	}
	l.config.RangeTypes = append(l.config.RangeTypes, rt)
	return starlark.None, nil
}

func (l *Loader) domainFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name      string
		typ       string
		schema    = "public"
		nullable  = true
		def       string
		collation string
		checks    *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"type", &typ,
		"schema?", &schema,
		"nullable?", &nullable,
		"default?", &def,
		"collation?", &collation,
		"check_constraints?", &checks,
	); err != nil {
		return nil, err
	}
	d := Domain{
		Name:      name,
		Schema:    schema,
		Type:      typ,
		Nullable:  nullable,
		Default:   def,
		Collation: collation,
	}
	if checks != nil {
		parsed, err := parseCheckConstraints(checks)
		if err != nil {
			return nil, err
		}
		d.CheckConstraints = parsed
	}
	l.config.Domains = append(l.config.Domains, d)
	return starlark.None, nil
}

func (l *Loader) sequenceFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name     string
		schema   = "public"
		dataType string
		incVal   starlark.Value = starlark.None
		minVal   starlark.Value = starlark.None
		maxVal   starlark.Value = starlark.None
		startVal starlark.Value = starlark.None
		cacheVal starlark.Value = starlark.None
		cycle    bool
		ownedBy  string
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"schema?", &schema,
		"data_type?", &dataType,
		"increment?", &incVal,
		"min_value?", &minVal,
		"max_value?", &maxVal,
		"start?", &startVal,
		"cache?", &cacheVal,
		"cycle?", &cycle,
		"owned_by?", &ownedBy,
	); err != nil {
		return nil, err
	}
	seq := Sequence{
		Name:     name,
		Schema:   schema,
		DataType: dataType,
		Cycle:    cycle,
		OwnedBy:  ownedBy,
	}
	var err error
	if seq.Increment, err = optionalInt64(incVal); err != nil {
		return nil, err
	}
	if seq.MinValue, err = optionalInt64(minVal); err != nil {
		return nil, err
	}
	if seq.MaxValue, err = optionalInt64(maxVal); err != nil {
		return nil, err
	}
	if seq.Start, err = optionalInt64(startVal); err != nil {
		return nil, err
	}
	if seq.Cache, err = optionalInt64(cacheVal); err != nil {
		return nil, err
	}
	l.config.Sequences = append(l.config.Sequences, seq)
	return starlark.None, nil
}

func (l *Loader) viewFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	v := View{Schema: "public", OrReplace: true}
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &v.Name,
		"query", &v.Query,
		"schema?", &v.Schema,
		"or_replace?", &v.OrReplace,
		"with_check_option?", &v.WithCheckOption,
		"security_invoker?", &v.SecurityInvoker,
		"owner?", &v.Owner,
	); err != nil {
		return nil, err
	}
	l.config.Views = append(l.config.Views, v)
	return starlark.None, nil
}

func (l *Loader) materializedViewFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		mv            = MaterializedView{Schema: "public", WithData: true}
		storageParams *starlark.List
		indices       *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &mv.Name,
		"query", &mv.Query,
		"schema?", &mv.Schema,
		"with_data?", &mv.WithData,
		"tablespace?", &mv.Tablespace,
		"storage_params?", &storageParams,
		"indices?", &indices,
		"owner?", &mv.Owner,
	); err != nil {
		return nil, err
	}
	mv.StorageParams = l.listToStrings(storageParams)
	if indices != nil {
		parsed, err := l.parseIndices(indices)
		if err != nil {
			return nil, err
		}
		mv.Indices = parsed
	}
	l.config.MaterializedViews = append(l.config.MaterializedViews, mv)
	return starlark.None, nil
}

func (l *Loader) functionArgFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var name, typ, mode, def string
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"type", &typ,
		"name?", &name,
		"mode?", &mode,
		"default?", &def,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":    starlark.String(name),
		"type":    starlark.String(typ),
		"mode":    starlark.String(mode),
		"default": starlark.String(def),
	}), nil
}

func (l *Loader) functionFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		fn      = Function{Schema: "public", Language: "plpgsql"}
		argList *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &fn.Name,
		"returns", &fn.Returns,
		"body", &fn.Body,
		"schema?", &fn.Schema,
		"args?", &argList,
		"language?", &fn.Language,
		"volatility?", &fn.Volatility,
		"security_definer?", &fn.SecurityDefiner,
		"strict?", &fn.Strict,
		"parallel?", &fn.Parallel,
		"owner?", &fn.Owner,
	); err != nil {
		return nil, err
	}
	parsedArgs, err := parseFunctionArgs(argList)
	if err != nil {
		return nil, err
	}
	fn.Args = parsedArgs
	l.config.Functions = append(l.config.Functions, fn)
	return starlark.None, nil
}

func (l *Loader) procedureFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		proc    = Procedure{Schema: "public", Language: "plpgsql"}
		argList *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &proc.Name,
		"body", &proc.Body,
		"schema?", &proc.Schema,
		"args?", &argList,
		"language?", &proc.Language,
		"security_definer?", &proc.SecurityDefiner,
		"owner?", &proc.Owner,
	); err != nil {
		return nil, err
	}
	parsedArgs, err := parseFunctionArgs(argList)
	if err != nil {
		return nil, err
	}
	proc.Args = parsedArgs
	l.config.Procedures = append(l.config.Procedures, proc)
	return starlark.None, nil
}

func (l *Loader) triggerFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		trig       = Trigger{Schema: "public", ForEach: "ROW"}
		events     *starlark.List
		updateCols *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &trig.Name,
		"table", &trig.Table,
		"timing", &trig.Timing,
		"events", &events,
		"function", &trig.Function,
		"schema?", &trig.Schema,
		"update_columns?", &updateCols,
		"for_each?", &trig.ForEach,
		"when?", &trig.When,
	); err != nil {
		return nil, err
	}
	trig.Events = l.listToStrings(events)
	trig.UpdateColumns = l.listToStrings(updateCols)
	l.config.Triggers = append(l.config.Triggers, trig)
	return starlark.None, nil
}

func (l *Loader) policyFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		pol   = Policy{Schema: "public", Permissive: true, Command: "ALL"}
		roles *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &pol.Name,
		"table", &pol.Table,
		"schema?", &pol.Schema,
		"permissive?", &pol.Permissive,
		"command?", &pol.Command,
		"roles?", &roles,
		"using?", &pol.Using,
		"with_check?", &pol.WithCheck,
	); err != nil {
		return nil, err
	}
	pol.Roles = l.listToStrings(roles)
	l.config.Policies = append(l.config.Policies, pol)
	return starlark.None, nil
}

func (l *Loader) roleFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		r         = Role{Inherit: true}
		connLimit starlark.Value = starlark.None
		inRoles   *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &r.Name,
		"login?", &r.Login,
		"superuser?", &r.Superuser,
		"createdb?", &r.CreateDB,
		"createrole?", &r.CreateRole,
		"inherit?", &r.Inherit,
		"replication?", &r.Replication,
		"bypassrls?", &r.BypassRLS,
		"connection_limit?", &connLimit,
		"in_roles?", &inRoles,
	); err != nil {
		return nil, err
	}
	if connLimit != starlark.None {
		if n, err := starlark.AsInt32(connLimit); err == nil {
			r.ConnectionLimit = &n
		} else {
			return nil, fmt.Errorf("connection_limit must be an integer: %w", err)
		}
	}
	r.InRoles = l.listToStrings(inRoles)
	l.config.Roles = append(l.config.Roles, r)
	return starlark.None, nil
}

func (l *Loader) grantFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		g          = Grant{Schema: "public"}
		privileges *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"privileges", &privileges,
		"object_type", &g.ObjectType,
		"object_name", &g.ObjectName,
		"to", &g.To,
		"schema?", &g.Schema,
		"with_grant_option?", &g.WithGrantOption,
	); err != nil {
		return nil, err
	}
	g.Privileges = l.listToStrings(privileges)
	l.config.Grants = append(l.config.Grants, g)
	return starlark.None, nil
}

func (l *Loader) defaultPrivilegeFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		dp         = DefaultPrivilege{InSchema: "public"}
		privileges *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"privileges", &privileges,
		"on_object_type", &dp.OnObjectType,
		"to", &dp.To,
		"for_role?", &dp.ForRole,
		"in_schema?", &dp.InSchema,
		"with_grant_option?", &dp.WithGrantOption,
	); err != nil {
		return nil, err
	}
	dp.Privileges = l.listToStrings(privileges)
	l.config.DefaultPrivileges = append(l.config.DefaultPrivileges, dp)
	return starlark.None, nil
}

func (l *Loader) commentFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var c Comment
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"object_type", &c.ObjectType,
		"target", &c.Target,
		"text", &c.Text,
	); err != nil {
		return nil, err
	}
	l.config.Comments = append(l.config.Comments, c)
	return starlark.None, nil
}

// --- Table and nested constructors ---

func (l *Loader) tableFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name                 string
		schema               string
		renamedFrom          string
		unlogged             bool
		inherits             *starlark.List
		partitionBy          *starlarkstruct.Struct
		partitionOf          *starlarkstruct.Struct
		columns              *starlark.List
		primaryKey           *starlarkstruct.Struct
		foreignKeys          *starlark.List
		uniqueConstraints    *starlark.List
		checkConstraints     *starlark.List
		exclusionConstraints *starlark.List
		indices              *starlark.List
		enableRLS            bool
		forceRLS             bool
		storageParams        *starlark.List
		tablespace           string
		owner                string
	)

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"schema", &schema,
		"columns", &columns,
		"primary_key?", &primaryKey,
		"foreign_keys?", &foreignKeys,
		"unique_constraints?", &uniqueConstraints,
		"check_constraints?", &checkConstraints,
		"exclusion_constraints?", &exclusionConstraints,
		"indices?", &indices,
		"renamed_from?", &renamedFrom,
		"unlogged?", &unlogged,
		"inherits?", &inherits,
		"partition_by?", &partitionBy,
		"partition_of?", &partitionOf,
		"enable_rls?", &enableRLS,
		"force_rls?", &forceRLS,
		"storage_params?", &storageParams,
		"tablespace?", &tablespace,
		"owner?", &owner,
	); err != nil {
		return nil, err
	}

	table := Table{
		Name:          name,
		Schema:        schema,
		RenamedFrom:   renamedFrom,
		Unlogged:      unlogged,
		Inherits:      l.listToStrings(inherits),
		EnableRLS:     enableRLS,
		ForceRLS:      forceRLS,
		StorageParams: l.listToStrings(storageParams),
		Tablespace:    tablespace,
		Owner:         owner,
	}

	if partitionBy != nil {
		ps := &PartitionSpec{Strategy: getStrAttr(partitionBy, "strategy")}
		if val, err := partitionBy.Attr("columns"); err == nil {
			if cols, ok := val.(*starlark.List); ok {
				ps.Columns = l.listToStrings(cols)
			}
		}
		table.PartitionBy = ps
	}

	if partitionOf != nil {
		table.PartitionOf = &PartitionOfSpec{
			Parent:    getStrAttr(partitionOf, "parent"),
			ForValues: getStrAttr(partitionOf, "for_values"),
			Default:   getBoolAttr(partitionOf, "default"),
		}
	}

	// Parse columns
	for i := range columns.Len() {
		item := columns.Index(i)
		s, ok := item.(*starlarkstruct.Struct)
		if !ok {
			return nil, fmt.Errorf("column must be a struct, got %T", item)
		}

		table.Columns = append(table.Columns, Column{
			Name:             getStrAttr(s, "name"),
			RenamedFrom:      getStrAttr(s, "renamed_from"),
			Nullable:         getBoolAttr(s, "nullable"),
			Type:             getStrAttr(s, "type"),
			Default:          getStrAttr(s, "default"),
			Using:            getStrAttr(s, "using"),
			Identity:         getStrAttr(s, "identity"),
			IdentityOptions:  getStrAttr(s, "identity_options"),
			Generated:        getStrAttr(s, "generated"),
			GeneratedStorage: getStrAttr(s, "generated_storage"),
			Collation:        getStrAttr(s, "collation"),
			Storage:          getStrAttr(s, "storage"),
			Compression:      getStrAttr(s, "compression"),
		})
	}

	// Parse primary key
	if primaryKey != nil {
		table.PrimaryKey.Name = getStrAttr(primaryKey, "name")
		table.PrimaryKey.Deferrable = getBoolAttr(primaryKey, "deferrable")
		table.PrimaryKey.InitiallyDeferred = getBoolAttr(primaryKey, "initially_deferred")
		if val, err := primaryKey.Attr("columns"); err == nil {
			if pkColumns, ok := val.(*starlark.List); ok {
				table.PrimaryKey.Columns = l.listToStrings(pkColumns)
			}
		}
	}

	// Parse foreign keys
	if foreignKeys != nil {
		for i := range foreignKeys.Len() {
			s, ok := foreignKeys.Index(i).(*starlarkstruct.Struct)
			if !ok {
				return nil, fmt.Errorf("foreign_key must be a struct, got %T", foreignKeys.Index(i))
			}
			fk := ForeignKey{
				Name:              getStrAttr(s, "name"),
				OnUpdate:          getStrAttr(s, "on_update"),
				OnDelete:          getStrAttr(s, "on_delete"),
				Match:             getStrAttr(s, "match"),
				Deferrable:        getBoolAttr(s, "deferrable"),
				InitiallyDeferred: getBoolAttr(s, "initially_deferred"),
				NotValid:          getBoolAttr(s, "not_valid"),
			}
			if val, err := s.Attr("columns"); err == nil {
				if cols, ok := val.(*starlark.List); ok {
					fk.Columns = l.listToStrings(cols)
				}
			}
			if val, err := s.Attr("ref_columns"); err == nil {
				if cols, ok := val.(*starlark.List); ok {
					fk.RefColumns = l.listToStrings(cols)
				}
			}
			table.ForeignKeys = append(table.ForeignKeys, fk)
		}
	}

	// Parse unique constraints
	if uniqueConstraints != nil {
		for i := range uniqueConstraints.Len() {
			s, ok := uniqueConstraints.Index(i).(*starlarkstruct.Struct)
			if !ok {
				return nil, fmt.Errorf("unique constraint must be a struct, got %T", uniqueConstraints.Index(i))
			}
			uq := UniqueConstraint{
				Name:              getStrAttr(s, "name"),
				NullsNotDistinct:  getBoolAttr(s, "nulls_not_distinct"),
				Deferrable:        getBoolAttr(s, "deferrable"),
				InitiallyDeferred: getBoolAttr(s, "initially_deferred"),
			}
			if val, err := s.Attr("columns"); err == nil {
				if cols, ok := val.(*starlark.List); ok {
					uq.Columns = l.listToStrings(cols)
				}
			}
			table.UniqueConstraints = append(table.UniqueConstraints, uq)
		}
	}

	// Parse check constraints
	if checkConstraints != nil {
		parsed, err := parseCheckConstraints(checkConstraints)
		if err != nil {
			return nil, err
		}
		table.CheckConstraints = parsed
	}

	// Parse exclusion constraints
	if exclusionConstraints != nil {
		for i := range exclusionConstraints.Len() {
			s, ok := exclusionConstraints.Index(i).(*starlarkstruct.Struct)
			if !ok {
				return nil, fmt.Errorf("exclude constraint must be a struct, got %T", exclusionConstraints.Index(i))
			}
			ex := ExclusionConstraint{
				Name:              getStrAttr(s, "name"),
				Method:            getStrAttr(s, "method"),
				Where:             getStrAttr(s, "where"),
				Deferrable:        getBoolAttr(s, "deferrable"),
				InitiallyDeferred: getBoolAttr(s, "initially_deferred"),
			}
			if val, err := s.Attr("elements"); err == nil {
				if elems, ok := val.(*starlark.List); ok {
					ex.Elements = l.listToStrings(elems)
				}
			}
			table.ExclusionConstraints = append(table.ExclusionConstraints, ex)
		}
	}

	// Parse indices
	if indices != nil {
		parsed, err := l.parseIndices(indices)
		if err != nil {
			return nil, err
		}
		table.Indices = parsed
	}

	l.config.Tables = append(l.config.Tables, table)
	return starlark.None, nil
}

func (l *Loader) columnFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name             string
		nullable         bool
		typ              string
		def              string
		renamedFrom      string
		using            string
		identity         string
		identityOptions  string
		generated        string
		generatedStorage = "STORED"
		collation        string
		storage          string
		compression      string
	)

	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"nullable", &nullable,
		"type", &typ,
		"default?", &def,
		"renamed_from?", &renamedFrom,
		"using?", &using,
		"identity?", &identity,
		"identity_options?", &identityOptions,
		"generated?", &generated,
		"generated_storage?", &generatedStorage,
		"collation?", &collation,
		"storage?", &storage,
		"compression?", &compression,
	); err != nil {
		return nil, err
	}

	dict := starlark.StringDict{
		"name":     starlark.String(name),
		"nullable": starlark.Bool(nullable),
		"type":     starlark.String(typ),
	}
	if def != "" {
		dict["default"] = starlark.String(def)
	}
	if renamedFrom != "" {
		dict["renamed_from"] = starlark.String(renamedFrom)
	}
	if using != "" {
		dict["using"] = starlark.String(using)
	}
	if identity != "" {
		dict["identity"] = starlark.String(identity)
	}
	if identityOptions != "" {
		dict["identity_options"] = starlark.String(identityOptions)
	}
	if generated != "" {
		dict["generated"] = starlark.String(generated)
		dict["generated_storage"] = starlark.String(generatedStorage)
	}
	if collation != "" {
		dict["collation"] = starlark.String(collation)
	}
	if storage != "" {
		dict["storage"] = starlark.String(storage)
	}
	if compression != "" {
		dict["compression"] = starlark.String(compression)
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, dict), nil
}

func (l *Loader) primaryKeyFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name              string
		columns           *starlark.List
		deferrable        bool
		initiallyDeferred bool
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"columns", &columns,
		"name?", &name,
		"deferrable?", &deferrable,
		"initially_deferred?", &initiallyDeferred,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":               starlark.String(name),
		"columns":            columns,
		"deferrable":         starlark.Bool(deferrable),
		"initially_deferred": starlark.Bool(initiallyDeferred),
	}), nil
}

func (l *Loader) foreignKeyFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name              string
		columns           *starlark.List
		refColumns        *starlark.List
		onUpdate          = "NO ACTION"
		onDelete          = "NO ACTION"
		match             string
		deferrable        bool
		initiallyDeferred bool
		notValid          bool
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"columns", &columns,
		"ref_columns", &refColumns,
		"on_update?", &onUpdate,
		"on_delete?", &onDelete,
		"match?", &match,
		"deferrable?", &deferrable,
		"initially_deferred?", &initiallyDeferred,
		"not_valid?", &notValid,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":               starlark.String(name),
		"columns":            columns,
		"ref_columns":        refColumns,
		"on_update":          starlark.String(onUpdate),
		"on_delete":          starlark.String(onDelete),
		"match":              starlark.String(match),
		"deferrable":         starlark.Bool(deferrable),
		"initially_deferred": starlark.Bool(initiallyDeferred),
		"not_valid":          starlark.Bool(notValid),
	}), nil
}

func (l *Loader) uniqueFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name              string
		columns           *starlark.List
		nullsNotDistinct  bool
		deferrable        bool
		initiallyDeferred bool
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"columns", &columns,
		"nulls_not_distinct?", &nullsNotDistinct,
		"deferrable?", &deferrable,
		"initially_deferred?", &initiallyDeferred,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":               starlark.String(name),
		"columns":            columns,
		"nulls_not_distinct": starlark.Bool(nullsNotDistinct),
		"deferrable":         starlark.Bool(deferrable),
		"initially_deferred": starlark.Bool(initiallyDeferred),
	}), nil
}

func (l *Loader) checkFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name       string
		expression string
		noInherit  bool
		notValid   bool
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"expression", &expression,
		"no_inherit?", &noInherit,
		"not_valid?", &notValid,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":       starlark.String(name),
		"expression": starlark.String(expression),
		"no_inherit": starlark.Bool(noInherit),
		"not_valid":  starlark.Bool(notValid),
	}), nil
}

func (l *Loader) excludeFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name              string
		method            = "gist"
		elements          *starlark.List
		where             string
		deferrable        bool
		initiallyDeferred bool
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"elements", &elements,
		"method?", &method,
		"where?", &where,
		"deferrable?", &deferrable,
		"initially_deferred?", &initiallyDeferred,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"name":               starlark.String(name),
		"method":             starlark.String(method),
		"elements":           elements,
		"where":              starlark.String(where),
		"deferrable":         starlark.Bool(deferrable),
		"initially_deferred": starlark.Bool(initiallyDeferred),
	}), nil
}

func (l *Loader) indexFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		name             string
		columns          *starlark.List
		unique           bool
		method           string
		where            string
		include          *starlark.List
		concurrently     bool
		nullsNotDistinct bool
		tablespace       string
		with             *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"name", &name,
		"columns", &columns,
		"unique?", &unique,
		"method?", &method,
		"where?", &where,
		"include?", &include,
		"concurrently?", &concurrently,
		"nulls_not_distinct?", &nullsNotDistinct,
		"tablespace?", &tablespace,
		"with?", &with,
	); err != nil {
		return nil, err
	}
	dict := starlark.StringDict{
		"name":               starlark.String(name),
		"columns":            columns,
		"unique":             starlark.Bool(unique),
		"method":             starlark.String(method),
		"where":              starlark.String(where),
		"concurrently":       starlark.Bool(concurrently),
		"nulls_not_distinct": starlark.Bool(nullsNotDistinct),
		"tablespace":         starlark.String(tablespace),
	}
	if include != nil {
		dict["include"] = include
	}
	if with != nil {
		dict["with"] = with
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, dict), nil
}

func (l *Loader) partitionByFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		strategy string
		columns  *starlark.List
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"strategy", &strategy,
		"columns", &columns,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"strategy": starlark.String(strategy),
		"columns":  columns,
	}), nil
}

func (l *Loader) partitionOfFunc(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var (
		parent    string
		forValues string
		isDefault bool
	)
	if err := starlark.UnpackArgs(b.Name(), args, kwargs,
		"parent", &parent,
		"for_values?", &forValues,
		"default?", &isDefault,
	); err != nil {
		return nil, err
	}
	return starlarkstruct.FromStringDict(starlarkstruct.Default, starlark.StringDict{
		"parent":     starlark.String(parent),
		"for_values": starlark.String(forValues),
		"default":    starlark.Bool(isDefault),
	}), nil
}

// --- Parsing helpers ---

func (l *Loader) parseIndices(indices *starlark.List) ([]Index, error) {
	var out []Index
	for i := range indices.Len() {
		s, ok := indices.Index(i).(*starlarkstruct.Struct)
		if !ok {
			return nil, fmt.Errorf("index must be a struct, got %T", indices.Index(i))
		}
		idx := Index{
			Name:             getStrAttr(s, "name"),
			Unique:           getBoolAttr(s, "unique"),
			Method:           getStrAttr(s, "method"),
			Where:            getStrAttr(s, "where"),
			Concurrently:     getBoolAttr(s, "concurrently"),
			NullsNotDistinct: getBoolAttr(s, "nulls_not_distinct"),
			Tablespace:       getStrAttr(s, "tablespace"),
		}
		if val, err := s.Attr("columns"); err == nil {
			if cols, ok := val.(*starlark.List); ok {
				idx.Columns = l.listToStrings(cols)
			}
		}
		if val, err := s.Attr("include"); err == nil {
			if cols, ok := val.(*starlark.List); ok {
				idx.Include = l.listToStrings(cols)
			}
		}
		if val, err := s.Attr("with"); err == nil {
			if w, ok := val.(*starlark.List); ok {
				idx.With = l.listToStrings(w)
			}
		}
		out = append(out, idx)
	}
	return out, nil
}

func parseCheckConstraints(checks *starlark.List) ([]CheckConstraint, error) {
	var out []CheckConstraint
	for i := range checks.Len() {
		s, ok := checks.Index(i).(*starlarkstruct.Struct)
		if !ok {
			return nil, fmt.Errorf("check constraint must be a struct, got %T", checks.Index(i))
		}
		out = append(out, CheckConstraint{
			Name:       getStrAttr(s, "name"),
			Expression: getStrAttr(s, "expression"),
			NoInherit:  getBoolAttr(s, "no_inherit"),
			NotValid:   getBoolAttr(s, "not_valid"),
		})
	}
	return out, nil
}

func parseFunctionArgs(argList *starlark.List) ([]FunctionArg, error) {
	if argList == nil {
		return nil, nil
	}
	var out []FunctionArg
	for i := range argList.Len() {
		s, ok := argList.Index(i).(*starlarkstruct.Struct)
		if !ok {
			return nil, fmt.Errorf("arg must be a struct, got %T", argList.Index(i))
		}
		out = append(out, FunctionArg{
			Name:    getStrAttr(s, "name"),
			Type:    getStrAttr(s, "type"),
			Mode:    getStrAttr(s, "mode"),
			Default: getStrAttr(s, "default"),
		})
	}
	return out, nil
}

func (l *Loader) listToStrings(list *starlark.List) []string {
	if list == nil {
		return nil
	}
	out := make([]string, 0, list.Len())
	for i := range list.Len() {
		out = append(out, l.valToString(list.Index(i)))
	}
	return out
}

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
		if nameVal, err := st.Attr("name"); err == nil {
			if name, ok := nameVal.(starlark.String); ok {
				return string(name)
			}
		}
	}
	return v.String()
}

func getStrAttr(s *starlarkstruct.Struct, name string) string {
	val, err := s.Attr(name)
	if err != nil {
		return ""
	}
	if str, ok := val.(starlark.String); ok {
		return string(str)
	}
	return ""
}

func getBoolAttr(s *starlarkstruct.Struct, name string) bool {
	val, err := s.Attr(name)
	if err != nil {
		return false
	}
	if b, ok := val.(starlark.Bool); ok {
		return bool(b)
	}
	return false
}

func optionalInt64(v starlark.Value) (*int64, error) {
	if v == nil || v == starlark.None {
		return nil, nil
	}
	n, err := starlark.AsInt32(v)
	if err != nil {
		if i, ok := v.(starlark.Int); ok {
			if val, ok := i.Int64(); ok {
				return &val, nil
			}
		}
		return nil, fmt.Errorf("expected integer, got %T", v)
	}
	val := int64(n)
	return &val, nil
}
