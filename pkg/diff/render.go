package diff

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/icosillion/hyas/pkg/starlark"
)

var pgReserved = map[string]bool{
	"all": true, "analyse": true, "analyze": true, "and": true, "any": true,
	"array": true, "as": true, "asc": true, "asymmetric": true, "authorization": true,
	"binary": true, "both": true, "case": true, "cast": true, "check": true,
	"collate": true, "collation": true, "column": true, "concurrently": true,
	"constraint": true, "create": true, "cross": true, "current_catalog": true,
	"current_date": true, "current_role": true, "current_schema": true,
	"current_time": true, "current_timestamp": true, "current_user": true,
	"default": true, "deferrable": true, "desc": true, "distinct": true, "do": true,
	"else": true, "end": true, "except": true, "false": true, "fetch": true,
	"for": true, "foreign": true, "freeze": true, "from": true, "full": true,
	"grant": true, "group": true, "having": true, "ilike": true, "in": true,
	"initially": true, "inner": true, "intersect": true, "into": true, "is": true,
	"isnull": true, "join": true, "lateral": true, "leading": true, "left": true,
	"like": true, "limit": true, "localtime": true, "localtimestamp": true,
	"natural": true, "not": true, "notnull": true, "null": true, "offset": true,
	"on": true, "only": true, "or": true, "order": true, "outer": true,
	"overlaps": true, "placing": true, "primary": true, "references": true,
	"returning": true, "right": true, "select": true, "session_user": true,
	"similar": true, "some": true, "symmetric": true, "table": true, "tablesample": true,
	"then": true, "to": true, "trailing": true, "true": true, "union": true,
	"unique": true, "user": true, "using": true, "variadic": true, "verbose": true,
	"when": true, "where": true, "window": true, "with": true,
}

func quoteIdent(id string) string {
	if id == "" {
		return ""
	}
	if pgReserved[strings.ToLower(id)] {
		return `"` + strings.ReplaceAll(id, `"`, `""`) + `"`
	}
	for i, r := range id {
		if i == 0 {
			if !(unicode.IsLower(r) || r == '_') {
				return `"` + strings.ReplaceAll(id, `"`, `""`) + `"`
			}
		} else {
			if !(unicode.IsLower(r) || unicode.IsDigit(r) || r == '_') {
				return `"` + strings.ReplaceAll(id, `"`, `""`) + `"`
			}
		}
	}
	return id
}

func quoteList(items []string) string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = quoteIdent(it)
	}
	return strings.Join(out, ", ")
}

func qualify(schema, name string) string {
	if schema == "" || schema == "public" {
		return quoteIdent(name)
	}
	return quoteIdent(schema) + "." + quoteIdent(name)
}

func quoteLiteral(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// RenderSQL renders all changes into a single SQL script.
func RenderSQL(changes []Change) string {
	tx, nonTx := RenderStatements(changes)
	var sb strings.Builder
	for _, s := range tx {
		sb.WriteString(s)
		sb.WriteString("\n\n")
	}
	for _, s := range nonTx {
		sb.WriteString(s)
		sb.WriteString("\n\n")
	}
	return sb.String()
}

// RenderStatements renders changes into transactional and non-transactional SQL statements.
func RenderStatements(changes []Change) (transactional []string, nonTransactional []string) {
	for _, c := range changes {
		stmt := renderChange(c)
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if c.NonTransactional {
			nonTransactional = append(nonTransactional, stmt)
		} else {
			transactional = append(transactional, stmt)
		}
	}
	return transactional, nonTransactional
}

func renderChange(c Change) string {
	switch c.Type {
	case CreateExtension:
		s := fmt.Sprintf("CREATE EXTENSION IF NOT EXISTS %s", quoteIdent(c.Extension.Name))
		if c.Extension.Schema != "" {
			s += " SCHEMA " + quoteIdent(c.Extension.Schema)
		}
		if c.Extension.Version != "" {
			s += " VERSION " + quoteLiteral(c.Extension.Version)
		}
		if c.Extension.Cascade {
			s += " CASCADE"
		}
		return s + ";"
	case DropExtension:
		return fmt.Sprintf("DROP EXTENSION IF EXISTS %s CASCADE;", quoteIdent(c.Extension.Name))
	case CreateSchema:
		s := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", quoteIdent(c.Schema.Name))
		if c.Schema.Owner != "" {
			s += " AUTHORIZATION " + quoteIdent(c.Schema.Owner)
		}
		return s + ";"
	case DropSchema:
		return fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE;", quoteIdent(c.Schema.Name))
	case CreateEnum:
		vals := make([]string, len(c.Enum.Values))
		for i, v := range c.Enum.Values {
			vals[i] = quoteLiteral(v)
		}
		return fmt.Sprintf("CREATE TYPE %s AS ENUM (%s);", qualify(c.Enum.Schema, c.Enum.Name), strings.Join(vals, ", "))
	case AlterEnumAddValue:
		return fmt.Sprintf("ALTER TYPE %s ADD VALUE IF NOT EXISTS %s;", qualify(c.Enum.Schema, c.Enum.Name), quoteLiteral(c.EnumValue))
	case DropEnum:
		return fmt.Sprintf("DROP TYPE IF EXISTS %s;", qualify(c.Enum.Schema, c.Enum.Name))
	case CreateCompositeType:
		attrs := make([]string, len(c.CompositeType.Attributes))
		for i, a := range c.CompositeType.Attributes {
			attr := fmt.Sprintf("%s %s", quoteIdent(a.Name), a.Type)
			if a.Collation != "" {
				attr += " COLLATE " + quoteIdent(a.Collation)
			}
			attrs[i] = attr
		}
		return fmt.Sprintf("CREATE TYPE %s AS (%s);", qualify(c.CompositeType.Schema, c.CompositeType.Name), strings.Join(attrs, ", "))
	case DropCompositeType:
		return fmt.Sprintf("DROP TYPE IF EXISTS %s;", qualify(c.CompositeType.Schema, c.CompositeType.Name))
	case CreateRangeType:
		opts := []string{"SUBTYPE = " + c.RangeType.Subtype}
		if c.RangeType.SubtypeOpClass != "" {
			opts = append(opts, "SUBTYPE_OPCLASS = "+c.RangeType.SubtypeOpClass)
		}
		if c.RangeType.Collation != "" {
			opts = append(opts, "COLLATION = "+quoteIdent(c.RangeType.Collation))
		}
		if c.RangeType.Canonical != "" {
			opts = append(opts, "CANONICAL = "+c.RangeType.Canonical)
		}
		if c.RangeType.SubtypeDiff != "" {
			opts = append(opts, "SUBTYPE_DIFF = "+c.RangeType.SubtypeDiff)
		}
		if c.RangeType.MultirangeTypeName != "" {
			opts = append(opts, "MULTIRANGE_TYPE_NAME = "+c.RangeType.MultirangeTypeName)
		}
		return fmt.Sprintf("CREATE TYPE %s AS RANGE (%s);", qualify(c.RangeType.Schema, c.RangeType.Name), strings.Join(opts, ", "))
	case DropRangeType:
		return fmt.Sprintf("DROP TYPE IF EXISTS %s;", qualify(c.RangeType.Schema, c.RangeType.Name))
	case CreateDomain:
		var parts []string
		parts = append(parts, fmt.Sprintf("CREATE DOMAIN %s AS %s", qualify(c.Domain.Schema, c.Domain.Name), c.Domain.Type))
		if c.Domain.Collation != "" {
			parts = append(parts, "COLLATE "+quoteIdent(c.Domain.Collation))
		}
		if c.Domain.Default != "" {
			parts = append(parts, "DEFAULT "+strings.TrimPrefix(c.Domain.Default, "SQL:"))
		}
		if !c.Domain.Nullable {
			parts = append(parts, "NOT NULL")
		}
		for _, chk := range c.Domain.CheckConstraints {
			if chk.Name != "" {
				parts = append(parts, fmt.Sprintf("CONSTRAINT %s CHECK (%s)", quoteIdent(chk.Name), chk.Expression))
			} else {
				parts = append(parts, fmt.Sprintf("CHECK (%s)", chk.Expression))
			}
		}
		return strings.Join(parts, " ") + ";"
	case DropDomain:
		return fmt.Sprintf("DROP DOMAIN IF EXISTS %s;", qualify(c.Domain.Schema, c.Domain.Name))
	case CreateSequence:
		return renderCreateSequence(c.Sequence)
	case AlterSequence:
		return renderAlterSequence(c.Sequence)
	case DropSequence:
		return fmt.Sprintf("DROP SEQUENCE IF EXISTS %s;", qualify(c.Sequence.Schema, c.Sequence.Name))
	case CreateTable:
		return renderCreateTable(c.SchemaName, c.Table)
	case RenameTable:
		return fmt.Sprintf("ALTER TABLE %s RENAME TO %s;", qualify(c.SchemaName, c.OldName), quoteIdent(c.TableName))
	case DropTable:
		return fmt.Sprintf("DROP TABLE %s;", qualify(c.SchemaName, c.TableName))
	case AddColumn:
		return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s;", qualify(c.SchemaName, c.TableName), renderColumnDef(*c.Column))
	case RenameColumn:
		return fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s;", qualify(c.SchemaName, c.TableName), quoteIdent(c.OldName), quoteIdent(c.Column.Name))
	case DropColumn:
		return fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s;", qualify(c.SchemaName, c.TableName), quoteIdent(c.Column.Name))
	case AlterColumn:
		return renderAlterColumn(c.SchemaName, c.TableName, c.CurrentColumn, c.Column)
	case AddPrimaryKey:
		return renderAddPrimaryKey(c.SchemaName, c.TableName, c.PrimaryKey)
	case DropPrimaryKey:
		name := c.PrimaryKey.Name
		if name == "" {
			name = c.TableName + "_pkey"
		}
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", qualify(c.SchemaName, c.TableName), quoteIdent(name))
	case AddForeignKey:
		return renderAddForeignKey(c.SchemaName, c.TableName, c.ForeignKey)
	case DropForeignKey:
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", qualify(c.SchemaName, c.TableName), quoteIdent(c.ForeignKey.Name))
	case AddUnique:
		return fmt.Sprintf("ALTER TABLE %s ADD %s;", qualify(c.SchemaName, c.TableName), renderUniqueClause(*c.Unique))
	case DropUnique:
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", qualify(c.SchemaName, c.TableName), quoteIdent(c.Unique.Name))
	case AddCheck:
		return fmt.Sprintf("ALTER TABLE %s ADD %s;", qualify(c.SchemaName, c.TableName), renderCheckClause(*c.Check))
	case DropCheck:
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", qualify(c.SchemaName, c.TableName), quoteIdent(c.Check.Name))
	case AddExclusion:
		return fmt.Sprintf("ALTER TABLE %s ADD %s;", qualify(c.SchemaName, c.TableName), renderExclusionClause(*c.Exclusion))
	case DropExclusion:
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", qualify(c.SchemaName, c.TableName), quoteIdent(c.Exclusion.Name))
	case EnableRLS:
		return fmt.Sprintf("ALTER TABLE %s ENABLE ROW LEVEL SECURITY;", qualify(c.SchemaName, c.TableName))
	case DisableRLS:
		return fmt.Sprintf("ALTER TABLE %s DISABLE ROW LEVEL SECURITY;", qualify(c.SchemaName, c.TableName))
	case ForceRLS:
		return fmt.Sprintf("ALTER TABLE %s FORCE ROW LEVEL SECURITY;", qualify(c.SchemaName, c.TableName))
	case NoForceRLS:
		return fmt.Sprintf("ALTER TABLE %s NO FORCE ROW LEVEL SECURITY;", qualify(c.SchemaName, c.TableName))
	case AddIndex:
		return renderAddIndex(c.SchemaName, c.TableName, c.Index)
	case DropIndex:
		conc := ""
		if c.Index.Concurrently {
			conc = "CONCURRENTLY "
		}
		return fmt.Sprintf("DROP INDEX %sIF EXISTS %s;", conc, qualify(c.SchemaName, c.Index.Name))
	case CreateView:
		return renderCreateView(c.View)
	case DropView:
		return fmt.Sprintf("DROP VIEW IF EXISTS %s;", qualify(c.View.Schema, c.View.Name))
	case CreateMaterializedVw:
		return renderCreateMaterializedView(c.MaterializedView)
	case DropMaterializedVw:
		return fmt.Sprintf("DROP MATERIALIZED VIEW IF EXISTS %s;", qualify(c.MaterializedView.Schema, c.MaterializedView.Name))
	case CreateFunction:
		return renderCreateFunction(c.Function)
	case DropFunction:
		return fmt.Sprintf("DROP FUNCTION IF EXISTS %s(%s);", qualify(c.Function.Schema, c.Function.Name), renderFuncArgTypes(c.Function.Args))
	case CreateProcedure:
		return renderCreateProcedure(c.Procedure)
	case DropProcedure:
		return fmt.Sprintf("DROP PROCEDURE IF EXISTS %s(%s);", qualify(c.Procedure.Schema, c.Procedure.Name), renderFuncArgTypes(c.Procedure.Args))
	case CreateTrigger:
		return renderCreateTrigger(c.Trigger)
	case DropTrigger:
		return fmt.Sprintf("DROP TRIGGER IF EXISTS %s ON %s;", quoteIdent(c.Trigger.Name), qualify(c.Trigger.Schema, c.Trigger.Table))
	case CreatePolicy:
		return renderCreatePolicy(c.Policy)
	case DropPolicy:
		return fmt.Sprintf("DROP POLICY IF EXISTS %s ON %s;", quoteIdent(c.Policy.Name), qualify(c.Policy.Schema, c.Policy.Table))
	case CreateRole:
		return fmt.Sprintf("CREATE ROLE %s WITH %s;", quoteIdent(c.Role.Name), renderRoleOptions(c.Role))
	case AlterRole:
		return fmt.Sprintf("ALTER ROLE %s WITH %s;", quoteIdent(c.Role.Name), renderRoleOptions(c.Role))
	case DropRole:
		return fmt.Sprintf("DROP ROLE IF EXISTS %s;", quoteIdent(c.Role.Name))
	case GrantPrivilege:
		return renderGrant(c.Grant)
	case AlterDefaultPrivilege:
		return renderDefaultPrivilege(c.DefaultPrivilege)
	case SetComment:
		return fmt.Sprintf("COMMENT ON %s %s IS %s;", strings.ToUpper(c.Comment.ObjectType), c.Comment.Target, quoteLiteral(c.Comment.Text))
	default:
		return ""
	}
}

func renderColumnDef(col starlark.Column) string {
	var parts []string
	parts = append(parts, quoteIdent(col.Name), col.Type)
	if col.Collation != "" {
		parts = append(parts, "COLLATE "+quoteIdent(col.Collation))
	}
	if col.Compression != "" {
		parts = append(parts, "COMPRESSION "+col.Compression)
	}
	if col.Identity != "" {
		idClause := fmt.Sprintf("GENERATED %s AS IDENTITY", col.Identity)
		if col.IdentityOptions != "" {
			idClause += " (" + col.IdentityOptions + ")"
		}
		parts = append(parts, idClause)
	} else if col.Generated != "" {
		storage := col.GeneratedStorage
		if storage == "" {
			storage = "STORED"
		}
		parts = append(parts, fmt.Sprintf("GENERATED ALWAYS AS (%s) %s", col.Generated, storage))
	} else {
		if col.Nullable {
			parts = append(parts, "NULL")
		} else {
			parts = append(parts, "NOT NULL")
		}
		if col.Default != "" {
			parts = append(parts, "DEFAULT "+strings.TrimPrefix(col.Default, "SQL:"))
		}
	}
	return strings.Join(parts, " ")
}

func renderCreateTable(schemaName string, t *starlark.Table) string {
	var sb strings.Builder
	unlogged := ""
	if t.Unlogged {
		unlogged = "UNLOGGED "
	}
	tblName := qualify(schemaName, t.Name)

	if t.PartitionOf != nil {
		sb.WriteString(fmt.Sprintf("CREATE %sTABLE %s PARTITION OF %s", unlogged, tblName, t.PartitionOf.Parent))
		if t.PartitionOf.Default {
			sb.WriteString(" DEFAULT")
		} else if t.PartitionOf.ForValues != "" {
			sb.WriteString(" FOR VALUES " + t.PartitionOf.ForValues)
		}
		sb.WriteString(";")
		return sb.String()
	}

	sb.WriteString(fmt.Sprintf("CREATE %sTABLE %s (\n", unlogged, tblName))
	var entries []string
	for _, col := range t.Columns {
		entries = append(entries, "  "+renderColumnDef(col))
	}
	if len(t.PrimaryKey.Columns) > 0 {
		pkClause := "  "
		if t.PrimaryKey.Name != "" {
			pkClause += fmt.Sprintf("CONSTRAINT %s ", quoteIdent(t.PrimaryKey.Name))
		}
		pkClause += fmt.Sprintf("PRIMARY KEY (%s)", quoteList(t.PrimaryKey.Columns))
		pkClause += renderDeferrable(t.PrimaryKey.Deferrable, t.PrimaryKey.InitiallyDeferred)
		entries = append(entries, pkClause)
	}
	for _, uq := range t.UniqueConstraints {
		entries = append(entries, "  "+renderUniqueClause(uq))
	}
	for _, chk := range t.CheckConstraints {
		entries = append(entries, "  "+renderCheckClause(chk))
	}
	for _, ex := range t.ExclusionConstraints {
		entries = append(entries, "  "+renderExclusionClause(ex))
	}
	sb.WriteString(strings.Join(entries, ",\n"))
	sb.WriteString("\n)")

	if len(t.Inherits) > 0 {
		sb.WriteString(" INHERITS (" + strings.Join(t.Inherits, ", ") + ")")
	}
	if t.PartitionBy != nil {
		sb.WriteString(fmt.Sprintf(" PARTITION BY %s (%s)", strings.ToUpper(t.PartitionBy.Strategy), strings.Join(t.PartitionBy.Columns, ", ")))
	}
	if len(t.StorageParams) > 0 {
		sb.WriteString(" WITH (" + strings.Join(t.StorageParams, ", ") + ")")
	}
	if t.Tablespace != "" {
		sb.WriteString(" TABLESPACE " + quoteIdent(t.Tablespace))
	}
	sb.WriteString(";")
	return sb.String()
}

func renderDeferrable(deferrable, initiallyDeferred bool) string {
	if !deferrable {
		return ""
	}
	if initiallyDeferred {
		return " DEFERRABLE INITIALLY DEFERRED"
	}
	return " DEFERRABLE INITIALLY IMMEDIATE"
}

func renderUniqueClause(uq starlark.UniqueConstraint) string {
	var sb strings.Builder
	if uq.Name != "" {
		sb.WriteString(fmt.Sprintf("CONSTRAINT %s ", quoteIdent(uq.Name)))
	}
	sb.WriteString("UNIQUE ")
	if uq.NullsNotDistinct {
		sb.WriteString("NULLS NOT DISTINCT ")
	}
	sb.WriteString(fmt.Sprintf("(%s)", quoteList(uq.Columns)))
	sb.WriteString(renderDeferrable(uq.Deferrable, uq.InitiallyDeferred))
	return sb.String()
}

func renderCheckClause(chk starlark.CheckConstraint) string {
	var sb strings.Builder
	if chk.Name != "" {
		sb.WriteString(fmt.Sprintf("CONSTRAINT %s ", quoteIdent(chk.Name)))
	}
	sb.WriteString(fmt.Sprintf("CHECK (%s)", chk.Expression))
	if chk.NoInherit {
		sb.WriteString(" NO INHERIT")
	}
	if chk.NotValid {
		sb.WriteString(" NOT VALID")
	}
	return sb.String()
}

func renderExclusionClause(ex starlark.ExclusionConstraint) string {
	var sb strings.Builder
	if ex.Name != "" {
		sb.WriteString(fmt.Sprintf("CONSTRAINT %s ", quoteIdent(ex.Name)))
	}
	if len(ex.Elements) == 1 && strings.HasPrefix(strings.ToUpper(strings.TrimSpace(ex.Elements[0])), "EXCLUDE ") {
		sb.WriteString(ex.Elements[0])
	} else {
		method := ex.Method
		if method == "" {
			method = "gist"
		}
		sb.WriteString(fmt.Sprintf("EXCLUDE USING %s (%s)", method, strings.Join(ex.Elements, ", ")))
		if ex.Where != "" {
			sb.WriteString(" WHERE (" + ex.Where + ")")
		}
	}
	sb.WriteString(renderDeferrable(ex.Deferrable, ex.InitiallyDeferred))
	return sb.String()
}

func renderAlterColumn(schemaName, tableName string, current, desired *starlark.Column) string {
	tbl := qualify(schemaName, tableName)
	col := quoteIdent(desired.Name)
	var stmts []string

	emitType := current == nil || starlark.NormalizeType(current.Type) != starlark.NormalizeType(desired.Type) || current.Collation != desired.Collation
	emitNull := current == nil || current.Nullable != desired.Nullable
	emitDefault := current == nil || current.Default != desired.Default

	if emitType {
		stmt := fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s TYPE %s", tbl, col, desired.Type)
		if desired.Collation != "" {
			stmt += " COLLATE " + quoteIdent(desired.Collation)
		}
		if desired.Using != "" {
			stmt += " USING " + desired.Using
		}
		stmts = append(stmts, stmt+";")
	}
	if emitNull {
		null := "NOT NULL"
		if desired.Nullable {
			null = "NULL"
		}
		stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET %s;", tbl, col, null))
	}
	if emitDefault {
		if desired.Default != "" {
			stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET DEFAULT %s;", tbl, col, strings.TrimPrefix(desired.Default, "SQL:")))
		} else {
			stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP DEFAULT;", tbl, col))
		}
	}
	if desired.Storage != "" && (current == nil || current.Storage != desired.Storage) {
		stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET STORAGE %s;", tbl, col, strings.ToUpper(desired.Storage)))
	}
	return strings.Join(stmts, "\n")
}

func renderAddPrimaryKey(schemaName, tableName string, pk *starlark.PrimaryKey) string {
	tbl := qualify(schemaName, tableName)
	name := pk.Name
	if name == "" {
		name = tableName + "_pkey"
	}
	return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s PRIMARY KEY (%s)%s;",
		tbl, quoteIdent(name), quoteList(pk.Columns), renderDeferrable(pk.Deferrable, pk.InitiallyDeferred))
}

func renderAddForeignKey(schemaName, tableName string, fk *starlark.ForeignKey) string {
	tbl := qualify(schemaName, tableName)
	var refTable string
	var refCols []string
	for _, r := range fk.RefColumns {
		rs, rt, rc := ParseRefColumn(r)
		if rt != "" {
			refTable = qualify(rs, rt)
		}
		refCols = append(refCols, quoteIdent(rc))
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s (%s)",
		tbl, quoteIdent(fk.Name), quoteList(fk.Columns), refTable, strings.Join(refCols, ", ")))
	if fk.Match != "" {
		sb.WriteString(" MATCH " + strings.ToUpper(fk.Match))
	}
	if fk.OnUpdate != "" {
		sb.WriteString(" ON UPDATE " + fk.OnUpdate)
	}
	if fk.OnDelete != "" {
		sb.WriteString(" ON DELETE " + fk.OnDelete)
	}
	sb.WriteString(renderDeferrable(fk.Deferrable, fk.InitiallyDeferred))
	if fk.NotValid {
		sb.WriteString(" NOT VALID")
	}
	sb.WriteString(";")
	return sb.String()
}

func renderAddIndex(schemaName, tableName string, idx *starlark.Index) string {
	var sb strings.Builder
	sb.WriteString("CREATE ")
	if idx.Unique {
		sb.WriteString("UNIQUE ")
	}
	sb.WriteString("INDEX ")
	if idx.Concurrently {
		sb.WriteString("CONCURRENTLY ")
	}
	sb.WriteString(quoteIdent(idx.Name))
	sb.WriteString(" ON ")
	sb.WriteString(qualify(schemaName, tableName))
	if idx.Method != "" && idx.Method != "btree" {
		sb.WriteString(" USING " + idx.Method)
	}
	sb.WriteString(" (")
	sb.WriteString(strings.Join(idx.Columns, ", "))
	sb.WriteString(")")
	if len(idx.Include) > 0 {
		sb.WriteString(fmt.Sprintf(" INCLUDE (%s)", quoteList(idx.Include)))
	}
	if idx.NullsNotDistinct {
		sb.WriteString(" NULLS NOT DISTINCT")
	}
	if len(idx.With) > 0 {
		sb.WriteString(" WITH (" + strings.Join(idx.With, ", ") + ")")
	}
	if idx.Tablespace != "" {
		sb.WriteString(" TABLESPACE " + quoteIdent(idx.Tablespace))
	}
	if idx.Where != "" {
		sb.WriteString(" WHERE " + idx.Where)
	}
	sb.WriteString(";")
	return sb.String()
}

func renderCreateSequence(s *starlark.Sequence) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("CREATE SEQUENCE IF NOT EXISTS %s", qualify(s.Schema, s.Name)))
	if s.DataType != "" {
		parts = append(parts, "AS "+s.DataType)
	}
	if s.Increment != nil {
		parts = append(parts, fmt.Sprintf("INCREMENT BY %d", *s.Increment))
	}
	if s.MinValue != nil {
		parts = append(parts, fmt.Sprintf("MINVALUE %d", *s.MinValue))
	}
	if s.MaxValue != nil {
		parts = append(parts, fmt.Sprintf("MAXVALUE %d", *s.MaxValue))
	}
	if s.Start != nil {
		parts = append(parts, fmt.Sprintf("START WITH %d", *s.Start))
	}
	if s.Cache != nil {
		parts = append(parts, fmt.Sprintf("CACHE %d", *s.Cache))
	}
	if s.Cycle {
		parts = append(parts, "CYCLE")
	}
	if s.OwnedBy != "" {
		parts = append(parts, "OWNED BY "+s.OwnedBy)
	}
	return strings.Join(parts, " ") + ";"
}

func renderAlterSequence(s *starlark.Sequence) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("ALTER SEQUENCE %s", qualify(s.Schema, s.Name)))
	if s.Increment != nil {
		parts = append(parts, fmt.Sprintf("INCREMENT BY %d", *s.Increment))
	}
	if s.MinValue != nil {
		parts = append(parts, fmt.Sprintf("MINVALUE %d", *s.MinValue))
	}
	if s.MaxValue != nil {
		parts = append(parts, fmt.Sprintf("MAXVALUE %d", *s.MaxValue))
	}
	if s.Cache != nil {
		parts = append(parts, fmt.Sprintf("CACHE %d", *s.Cache))
	}
	if s.Cycle {
		parts = append(parts, "CYCLE")
	} else {
		parts = append(parts, "NO CYCLE")
	}
	if s.OwnedBy != "" {
		parts = append(parts, "OWNED BY "+s.OwnedBy)
	}
	return strings.Join(parts, " ") + ";"
}

func renderCreateView(v *starlark.View) string {
	orReplace := ""
	if v.OrReplace {
		orReplace = "OR REPLACE "
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE %sVIEW %s", orReplace, qualify(v.Schema, v.Name)))
	if v.SecurityInvoker {
		sb.WriteString(" WITH (security_invoker = true)")
	}
	sb.WriteString(" AS\n")
	sb.WriteString(strings.TrimSuffix(strings.TrimSpace(v.Query), ";"))
	if v.WithCheckOption != "" {
		sb.WriteString("\nWITH " + strings.ToUpper(v.WithCheckOption) + " CHECK OPTION")
	}
	sb.WriteString(";")
	return sb.String()
}

func renderCreateMaterializedView(mv *starlark.MaterializedView) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE MATERIALIZED VIEW %s", qualify(mv.Schema, mv.Name)))
	if len(mv.StorageParams) > 0 {
		sb.WriteString(" WITH (" + strings.Join(mv.StorageParams, ", ") + ")")
	}
	if mv.Tablespace != "" {
		sb.WriteString(" TABLESPACE " + quoteIdent(mv.Tablespace))
	}
	sb.WriteString(" AS\n")
	sb.WriteString(strings.TrimSuffix(strings.TrimSpace(mv.Query), ";"))
	if mv.WithData {
		sb.WriteString("\nWITH DATA;")
	} else {
		sb.WriteString("\nWITH NO DATA;")
	}
	return sb.String()
}

func renderFuncArgs(args []starlark.FunctionArg) string {
	parts := make([]string, len(args))
	for i, a := range args {
		var p []string
		if a.Mode != "" {
			p = append(p, strings.ToUpper(a.Mode))
		}
		if a.Name != "" {
			p = append(p, quoteIdent(a.Name))
		}
		p = append(p, a.Type)
		if a.Default != "" {
			p = append(p, "DEFAULT "+a.Default)
		}
		parts[i] = strings.Join(p, " ")
	}
	return strings.Join(parts, ", ")
}

func renderFuncArgTypes(args []starlark.FunctionArg) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.Type
	}
	return strings.Join(parts, ", ")
}

func renderCreateFunction(fn *starlark.Function) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE OR REPLACE FUNCTION %s(%s)\n", qualify(fn.Schema, fn.Name), renderFuncArgs(fn.Args)))
	sb.WriteString(fmt.Sprintf("RETURNS %s\n", fn.Returns))
	lang := fn.Language
	if lang == "" {
		lang = "plpgsql"
	}
	sb.WriteString(fmt.Sprintf("LANGUAGE %s\n", lang))
	if fn.Volatility != "" {
		sb.WriteString(strings.ToUpper(fn.Volatility) + "\n")
	}
	if fn.Strict {
		sb.WriteString("STRICT\n")
	}
	if fn.SecurityDefiner {
		sb.WriteString("SECURITY DEFINER\n")
	}
	if fn.Parallel != "" {
		sb.WriteString("PARALLEL " + strings.ToUpper(fn.Parallel) + "\n")
	}
	sb.WriteString(fmt.Sprintf("AS $hyas$\n%s\n$hyas$;", strings.TrimSpace(fn.Body)))
	return sb.String()
}

func renderCreateProcedure(proc *starlark.Procedure) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE OR REPLACE PROCEDURE %s(%s)\n", qualify(proc.Schema, proc.Name), renderFuncArgs(proc.Args)))
	lang := proc.Language
	if lang == "" {
		lang = "plpgsql"
	}
	sb.WriteString(fmt.Sprintf("LANGUAGE %s\n", lang))
	if proc.SecurityDefiner {
		sb.WriteString("SECURITY DEFINER\n")
	}
	sb.WriteString(fmt.Sprintf("AS $hyas$\n%s\n$hyas$;", strings.TrimSpace(proc.Body)))
	return sb.String()
}

func renderCreateTrigger(tr *starlark.Trigger) string {
	events := make([]string, len(tr.Events))
	for i, ev := range tr.Events {
		evUpper := strings.ToUpper(ev)
		if evUpper == "UPDATE" && len(tr.UpdateColumns) > 0 {
			evUpper += " OF " + quoteList(tr.UpdateColumns)
		}
		events[i] = evUpper
	}
	forEach := tr.ForEach
	if forEach == "" {
		forEach = "ROW"
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE TRIGGER %s %s %s ON %s FOR EACH %s",
		quoteIdent(tr.Name), strings.ToUpper(tr.Timing), strings.Join(events, " OR "),
		qualify(tr.Schema, tr.Table), strings.ToUpper(forEach)))
	if tr.When != "" {
		sb.WriteString(fmt.Sprintf(" WHEN (%s)", tr.When))
	}
	fn := tr.Function
	if !strings.Contains(fn, "(") {
		fn += "()"
	}
	sb.WriteString(" EXECUTE FUNCTION " + fn + ";")
	return sb.String()
}

func renderCreatePolicy(p *starlark.Policy) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE POLICY %s ON %s", quoteIdent(p.Name), qualify(p.Schema, p.Table)))
	if !p.Permissive {
		sb.WriteString(" AS RESTRICTIVE")
	}
	if p.Command != "" {
		sb.WriteString(" FOR " + strings.ToUpper(p.Command))
	}
	if len(p.Roles) > 0 {
		sb.WriteString(" TO " + strings.Join(p.Roles, ", "))
	}
	if p.Using != "" {
		sb.WriteString(" USING (" + p.Using + ")")
	}
	if p.WithCheck != "" {
		sb.WriteString(" WITH CHECK (" + p.WithCheck + ")")
	}
	sb.WriteString(";")
	return sb.String()
}

func renderRoleOptions(r *starlark.Role) string {
	var opts []string
	if r.Superuser {
		opts = append(opts, "SUPERUSER")
	} else {
		opts = append(opts, "NOSUPERUSER")
	}
	if r.CreateDB {
		opts = append(opts, "CREATEDB")
	} else {
		opts = append(opts, "NOCREATEDB")
	}
	if r.CreateRole {
		opts = append(opts, "CREATEROLE")
	} else {
		opts = append(opts, "NOCREATEROLE")
	}
	if r.Inherit {
		opts = append(opts, "INHERIT")
	} else {
		opts = append(opts, "NOINHERIT")
	}
	if r.Login {
		opts = append(opts, "LOGIN")
	} else {
		opts = append(opts, "NOLOGIN")
	}
	if r.Replication {
		opts = append(opts, "REPLICATION")
	}
	if r.BypassRLS {
		opts = append(opts, "BYPASSRLS")
	}
	if r.ConnectionLimit != nil {
		opts = append(opts, fmt.Sprintf("CONNECTION LIMIT %d", *r.ConnectionLimit))
	}
	if len(r.InRoles) > 0 {
		opts = append(opts, "IN ROLE "+strings.Join(r.InRoles, ", "))
	}
	return strings.Join(opts, " ")
}

func renderGrant(g *starlark.Grant) string {
	objType := strings.ToUpper(g.ObjectType)
	target := g.ObjectName
	if objType == "TABLE" || objType == "SEQUENCE" || objType == "FUNCTION" || objType == "PROCEDURE" || objType == "VIEW" {
		if g.Schema != "" && g.Schema != "public" && !strings.Contains(target, ".") {
			target = quoteIdent(g.Schema) + "." + target
		}
	}
	stmt := fmt.Sprintf("GRANT %s ON %s %s TO %s", strings.Join(g.Privileges, ", "), objType, target, quoteIdent(g.To))
	if g.WithGrantOption {
		stmt += " WITH GRANT OPTION"
	}
	return stmt + ";"
}

func renderDefaultPrivilege(dp *starlark.DefaultPrivilege) string {
	var sb strings.Builder
	sb.WriteString("ALTER DEFAULT PRIVILEGES")
	if dp.ForRole != "" {
		sb.WriteString(" FOR ROLE " + quoteIdent(dp.ForRole))
	}
	if dp.InSchema != "" {
		sb.WriteString(" IN SCHEMA " + quoteIdent(dp.InSchema))
	}
	sb.WriteString(fmt.Sprintf(" GRANT %s ON %s TO %s", strings.Join(dp.Privileges, ", "), strings.ToUpper(dp.OnObjectType), quoteIdent(dp.To)))
	if dp.WithGrantOption {
		sb.WriteString(" WITH GRANT OPTION")
	}
	sb.WriteString(";")
	return sb.String()
}
