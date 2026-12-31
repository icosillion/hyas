package database

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/icosillion/hyas/pkg/starlark"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	pool          *pgxpool.Pool
	serverVersion int
}

func NewDatabase(ctx context.Context) (*Database, error) {
	dsn := os.Getenv("HYAS_DSN")
	if dsn == "" {
		return &Database{pool: nil}, nil
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HYAS_DSN: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &Database{pool: pool}, nil
}

func (d *Database) Close() {
	if d.pool != nil {
		d.pool.Close()
	}
}

// ExecSQL executes raw SQL directly (kept for backwards compatibility).
func (d *Database) ExecSQL(ctx context.Context, sql string) error {
	if d.pool == nil {
		return fmt.Errorf("cannot execute SQL without database connection (HYAS_DSN is not set)")
	}
	_, err := d.pool.Exec(ctx, sql)
	return err
}

// ExecStatements executes transactional statements inside a single transaction,
// and non-transactional statements (such as CONCURRENTLY index operations)
// sequentially outside the transaction.
func (d *Database) ExecStatements(ctx context.Context, transactional []string, nonTransactional []string) error {
	if d.pool == nil {
		return fmt.Errorf("cannot execute SQL without database connection (HYAS_DSN is not set)")
	}

	if len(transactional) > 0 {
		tx, err := d.pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()

		for _, stmt := range transactional {
			if strings.TrimSpace(stmt) == "" {
				continue
			}
			if _, err := tx.Exec(ctx, stmt); err != nil {
				return fmt.Errorf("failed to execute transactional SQL (%s): %w", firstLine(stmt), err)
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit transaction: %w", err)
		}
	}

	for _, stmt := range nonTransactional {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := d.pool.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("failed to execute non-transactional SQL (%s): %w", firstLine(stmt), err)
		}
	}

	return nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		return s[:idx]
	}
	return s
}

func (d *Database) detectServerVersion(ctx context.Context) error {
	var ver int
	if err := d.pool.QueryRow(ctx, `SELECT current_setting('server_version_num')::int`).Scan(&ver); err != nil {
		return fmt.Errorf("failed to detect PostgreSQL server version: %w", err)
	}
	d.serverVersion = ver
	return nil
}

func (d *Database) GetCurrentSchema(ctx context.Context) (*starlark.Config, error) {
	if d.pool == nil {
		return &starlark.Config{Tables: []starlark.Table{}}, nil
	}

	if err := d.detectServerVersion(ctx); err != nil {
		return nil, err
	}

	cfg := &starlark.Config{}
	var err error

	if cfg.Extensions, err = d.getExtensions(ctx); err != nil {
		return nil, err
	}
	if cfg.Schemas, err = d.getSchemas(ctx); err != nil {
		return nil, err
	}
	if cfg.Enums, err = d.getEnums(ctx); err != nil {
		return nil, err
	}
	if cfg.CompositeTypes, err = d.getCompositeTypes(ctx); err != nil {
		return nil, err
	}
	if cfg.RangeTypes, err = d.getRangeTypes(ctx); err != nil {
		return nil, err
	}
	if cfg.Domains, err = d.getDomains(ctx); err != nil {
		return nil, err
	}
	if cfg.Sequences, err = d.getSequences(ctx); err != nil {
		return nil, err
	}
	if cfg.Tables, err = d.getTables(ctx); err != nil {
		return nil, err
	}
	if cfg.Views, err = d.getViews(ctx); err != nil {
		return nil, err
	}
	if cfg.MaterializedViews, err = d.getMaterializedViews(ctx); err != nil {
		return nil, err
	}
	if cfg.Functions, cfg.Procedures, err = d.getRoutines(ctx); err != nil {
		return nil, err
	}
	if cfg.Triggers, err = d.getTriggers(ctx); err != nil {
		return nil, err
	}
	if cfg.Policies, err = d.getPolicies(ctx); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (d *Database) getExtensions(ctx context.Context) ([]starlark.Extension, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT e.extname, n.nspname, e.extversion
		FROM pg_extension e
		JOIN pg_namespace n ON n.oid = e.extnamespace
		WHERE e.extname <> 'plpgsql'
		ORDER BY e.extname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query extensions: %w", err)
	}
	defer rows.Close()

	var exts []starlark.Extension
	for rows.Next() {
		var ext starlark.Extension
		if err := rows.Scan(&ext.Name, &ext.Schema, &ext.Version); err != nil {
			return nil, err
		}
		exts = append(exts, ext)
	}
	return exts, nil
}

func (d *Database) getSchemas(ctx context.Context) ([]starlark.Schema, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT n.nspname, pg_get_userbyid(n.nspowner)
		FROM pg_namespace n
		WHERE n.nspname NOT IN ('pg_catalog', 'information_schema')
		  AND n.nspname NOT LIKE 'pg_toast%'
		  AND n.nspname NOT LIKE 'pg_temp%'
		ORDER BY n.nspname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query schemas: %w", err)
	}
	defer rows.Close()

	var schemas []starlark.Schema
	for rows.Next() {
		var s starlark.Schema
		if err := rows.Scan(&s.Name, &s.Owner); err != nil {
			return nil, err
		}
		schemas = append(schemas, s)
	}
	return schemas, nil
}

func (d *Database) getEnums(ctx context.Context) ([]starlark.Enum, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT n.nspname, t.typname, ARRAY_AGG(e.enumlabel ORDER BY e.enumsortorder)
		FROM pg_type t
		JOIN pg_namespace n ON n.oid = t.typnamespace
		JOIN pg_enum e ON e.enumtypid = t.oid
		WHERE t.typtype = 'e'
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		GROUP BY n.nspname, t.typname
		ORDER BY n.nspname, t.typname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query enums: %w", err)
	}
	defer rows.Close()

	var enums []starlark.Enum
	for rows.Next() {
		var e starlark.Enum
		if err := rows.Scan(&e.Schema, &e.Name, &e.Values); err != nil {
			return nil, err
		}
		enums = append(enums, e)
	}
	return enums, nil
}

func (d *Database) getCompositeTypes(ctx context.Context) ([]starlark.CompositeType, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT n.nspname, t.typname, a.attname, format_type(a.atttypid, a.atttypmod)
		FROM pg_type t
		JOIN pg_namespace n ON n.oid = t.typnamespace
		JOIN pg_class c ON c.oid = t.typrelid
		JOIN pg_attribute a ON a.attrelid = c.oid
		WHERE t.typtype = 'c'
		  AND c.relkind = 'c'
		  AND a.attnum > 0
		  AND NOT a.attisdropped
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY n.nspname, t.typname, a.attnum
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query composite types: %w", err)
	}
	defer rows.Close()

	byKey := make(map[string]*starlark.CompositeType)
	var order []string
	for rows.Next() {
		var schema, name, attrName, attrType string
		if err := rows.Scan(&schema, &name, &attrName, &attrType); err != nil {
			return nil, err
		}
		key := schema + "." + name
		ct, ok := byKey[key]
		if !ok {
			ct = &starlark.CompositeType{Name: name, Schema: schema}
			byKey[key] = ct
			order = append(order, key)
		}
		ct.Attributes = append(ct.Attributes, starlark.CompositeAttribute{
			Name: attrName,
			Type: attrType,
		})
	}
	out := make([]starlark.CompositeType, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	return out, nil
}

func (d *Database) getRangeTypes(ctx context.Context) ([]starlark.RangeType, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT n.nspname, t.typname, format_type(r.rngsubtype, NULL)
		FROM pg_range r
		JOIN pg_type t ON t.oid = r.rngtypid
		JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE n.nspname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY n.nspname, t.typname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query range types: %w", err)
	}
	defer rows.Close()

	var out []starlark.RangeType
	for rows.Next() {
		var rt starlark.RangeType
		if err := rows.Scan(&rt.Schema, &rt.Name, &rt.Subtype); err != nil {
			return nil, err
		}
		out = append(out, rt)
	}
	return out, nil
}

func (d *Database) getDomains(ctx context.Context) ([]starlark.Domain, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT n.nspname, t.typname, format_type(t.typbasetype, t.typtypmod),
		       NOT t.typnotnull, COALESCE(t.typdefault, '')
		FROM pg_type t
		JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE t.typtype = 'd'
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY n.nspname, t.typname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query domains: %w", err)
	}
	defer rows.Close()

	var out []starlark.Domain
	for rows.Next() {
		var dom starlark.Domain
		var def string
		if err := rows.Scan(&dom.Schema, &dom.Name, &dom.Type, &dom.Nullable, &def); err != nil {
			return nil, err
		}
		if def != "" {
			dom.Default = "SQL:" + def
		}
		out = append(out, dom)
	}
	return out, nil
}

func (d *Database) getSequences(ctx context.Context) ([]starlark.Sequence, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT schemaname, sequencename, data_type::text,
		       increment_by, min_value, max_value, start_value, cache_size, cycle
		FROM pg_sequences
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY schemaname, sequencename
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query sequences: %w", err)
	}
	defer rows.Close()

	var out []starlark.Sequence
	for rows.Next() {
		var seq starlark.Sequence
		var inc, minV, maxV, startV, cacheV int64
		if err := rows.Scan(&seq.Schema, &seq.Name, &seq.DataType, &inc, &minV, &maxV, &startV, &cacheV, &seq.Cycle); err != nil {
			return nil, err
		}
		seq.Increment = &inc
		seq.MinValue = &minV
		seq.MaxValue = &maxV
		seq.Start = &startV
		seq.Cache = &cacheV
		out = append(out, seq)
	}
	return out, nil
}

func (d *Database) getTables(ctx context.Context) ([]starlark.Table, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT
			n.nspname,
			c.relname,
			c.relpersistence = 'u',
			c.relrowsecurity,
			c.relforcerowsecurity,
			COALESCE(ts.spcname, ''),
			COALESCE(c.reloptions, ARRAY[]::text[]),
			pg_get_userbyid(c.relowner),
			COALESCE(
				(SELECT CASE pt.partstrat
					WHEN 'r' THEN 'RANGE'
					WHEN 'l' THEN 'LIST'
					WHEN 'h' THEN 'HASH'
					ELSE ''
				END FROM pg_partitioned_table pt WHERE pt.partrelid = c.oid),
				''
			),
			COALESCE(pg_get_expr(c.relpartbound, c.oid), '')
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_tablespace ts ON ts.oid = c.reltablespace
		WHERE c.relkind IN ('r', 'p')
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		  AND n.nspname NOT LIKE 'pg_toast%'
		ORDER BY n.nspname, c.relname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables: %w", err)
	}
	defer rows.Close()

	var tables []starlark.Table
	type tableMeta struct {
		partStrat string
		partBound string
	}
	var metas []tableMeta

	for rows.Next() {
		var t starlark.Table
		var m tableMeta
		if err := rows.Scan(
			&t.Schema, &t.Name, &t.Unlogged, &t.EnableRLS, &t.ForceRLS,
			&t.Tablespace, &t.StorageParams, &t.Owner, &m.partStrat, &m.partBound,
		); err != nil {
			return nil, fmt.Errorf("failed to scan table info: %w", err)
		}
		tables = append(tables, t)
		metas = append(metas, m)
	}

	for i := range tables {
		schema := tables[i].Schema
		name := tables[i].Name

		cols, err := d.getColumns(ctx, schema, name)
		if err != nil {
			return nil, err
		}
		tables[i].Columns = cols

		pk, err := d.getPrimaryKey(ctx, schema, name)
		if err != nil {
			return nil, err
		}
		tables[i].PrimaryKey = pk

		fks, err := d.getForeignKeys(ctx, schema, name)
		if err != nil {
			return nil, err
		}
		tables[i].ForeignKeys = fks

		uqs, err := d.getUniqueConstraints(ctx, schema, name)
		if err != nil {
			return nil, err
		}
		tables[i].UniqueConstraints = uqs

		chks, err := d.getCheckConstraints(ctx, schema, name)
		if err != nil {
			return nil, err
		}
		tables[i].CheckConstraints = chks

		exs, err := d.getExclusionConstraints(ctx, schema, name)
		if err != nil {
			return nil, err
		}
		tables[i].ExclusionConstraints = exs

		indices, err := d.getIndices(ctx, schema, name)
		if err != nil {
			return nil, err
		}
		tables[i].Indices = indices

		if metas[i].partStrat != "" {
			partCols, err := d.getPartitionColumns(ctx, schema, name)
			if err != nil {
				return nil, err
			}
			tables[i].PartitionBy = &starlark.PartitionSpec{
				Strategy: metas[i].partStrat,
				Columns:  partCols,
			}
		}
		if metas[i].partBound != "" {
			parent, err := d.getPartitionParent(ctx, schema, name)
			if err != nil {
				return nil, err
			}
			spec := &starlark.PartitionOfSpec{Parent: parent}
			if strings.EqualFold(metas[i].partBound, "DEFAULT") {
				spec.Default = true
			} else {
				spec.ForValues = strings.TrimPrefix(metas[i].partBound, "FOR VALUES ")
			}
			tables[i].PartitionOf = spec
		}
	}

	return tables, nil
}

func (d *Database) getColumns(ctx context.Context, schemaName, tableName string) ([]starlark.Column, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT
			a.attname,
			NOT a.attnotnull,
			format_type(a.atttypid, a.atttypmod),
			COALESCE(pg_get_expr(ad.adbin, ad.adrelid), ''),
			a.attidentity::text,
			a.attgenerated::text,
			COALESCE(coll.collname, '')
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_attrdef ad ON ad.adrelid = a.attrelid AND ad.adnum = a.attnum
		LEFT JOIN pg_collation coll ON coll.oid = a.attcollation AND a.attcollation <> 0 AND coll.collname <> 'default'
		WHERE n.nspname = $1
		  AND c.relname = $2
		  AND a.attnum > 0
		  AND NOT a.attisdropped
		ORDER BY a.attnum
	`, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query columns for %s.%s: %w", schemaName, tableName, err)
	}
	defer rows.Close()

	var columns []starlark.Column
	for rows.Next() {
		var col starlark.Column
		var def, identity, generated string
		if err := rows.Scan(&col.Name, &col.Nullable, &col.Type, &def, &identity, &generated, &col.Collation); err != nil {
			return nil, fmt.Errorf("failed to scan column info: %w", err)
		}
		col.Type = strings.TrimSuffix(col.Type, " without time zone")
		switch identity {
		case "a":
			col.Identity = "ALWAYS"
		case "d":
			col.Identity = "BY DEFAULT"
		}
		switch generated {
		case "s":
			col.Generated = def
			col.GeneratedStorage = "STORED"
		case "v":
			col.Generated = def
			col.GeneratedStorage = "VIRTUAL"
		default:
			if def != "" {
				col.Default = "SQL:" + def
			}
		}
		columns = append(columns, col)
	}
	return columns, nil
}

func (d *Database) getPrimaryKey(ctx context.Context, schemaName, tableName string) (starlark.PrimaryKey, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT con.conname, con.condeferrable, con.condeferred, a.attname
		FROM pg_constraint con
		JOIN pg_class c ON c.oid = con.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN UNNEST(con.conkey) WITH ORDINALITY k(attnum, ord) ON true
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = k.attnum
		WHERE n.nspname = $1 AND c.relname = $2 AND con.contype = 'p'
		ORDER BY k.ord
	`, schemaName, tableName)
	if err != nil {
		return starlark.PrimaryKey{}, fmt.Errorf("failed to query primary key for %s.%s: %w", schemaName, tableName, err)
	}
	defer rows.Close()

	var pk starlark.PrimaryKey
	for rows.Next() {
		var colName string
		if err := rows.Scan(&pk.Name, &pk.Deferrable, &pk.InitiallyDeferred, &colName); err != nil {
			return starlark.PrimaryKey{}, fmt.Errorf("failed to scan pk column info: %w", err)
		}
		pk.Columns = append(pk.Columns, colName)
	}
	return pk, nil
}

func (d *Database) getForeignKeys(ctx context.Context, schemaName, tableName string) ([]starlark.ForeignKey, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT
			con.conname,
			la.attname,
			rn.nspname,
			rc.relname,
			ra.attname,
			con.confupdtype::text,
			con.confdeltype::text,
			con.confmatchtype::text,
			con.condeferrable,
			con.condeferred,
			NOT con.convalidated
		FROM pg_constraint con
		JOIN pg_class c ON c.oid = con.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_class rc ON rc.oid = con.confrelid
		JOIN pg_namespace rn ON rn.oid = rc.relnamespace
		JOIN UNNEST(con.conkey, con.confkey) WITH ORDINALITY k(l_attnum, r_attnum, ord) ON true
		JOIN pg_attribute la ON la.attrelid = c.oid AND la.attnum = k.l_attnum
		JOIN pg_attribute ra ON ra.attrelid = rc.oid AND ra.attnum = k.r_attnum
		WHERE n.nspname = $1 AND c.relname = $2 AND con.contype = 'f'
		ORDER BY con.conname, k.ord
	`, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query foreign keys for %s.%s: %w", schemaName, tableName, err)
	}
	defer rows.Close()

	fksMap := make(map[string]*starlark.ForeignKey)
	var order []string
	for rows.Next() {
		var conName, colName, refSchema, refTable, refCol, upd, del, match string
		var deferrable, deferred, notValid bool
		if err := rows.Scan(&conName, &colName, &refSchema, &refTable, &refCol, &upd, &del, &match, &deferrable, &deferred, &notValid); err != nil {
			return nil, fmt.Errorf("failed to scan fk info: %w", err)
		}
		fk, ok := fksMap[conName]
		if !ok {
			fk = &starlark.ForeignKey{
				Name:              conName,
				OnUpdate:          decodeFKAction(upd),
				OnDelete:          decodeFKAction(del),
				Match:             decodeFKMatch(match),
				Deferrable:        deferrable,
				InitiallyDeferred: deferred,
				NotValid:          notValid,
			}
			fksMap[conName] = fk
			order = append(order, conName)
		}
		fk.Columns = append(fk.Columns, colName)
		if refSchema == "public" {
			fk.RefColumns = append(fk.RefColumns, fmt.Sprintf("table.%s.column.%s", refTable, refCol))
		} else {
			fk.RefColumns = append(fk.RefColumns, fmt.Sprintf("table.%s.%s.column.%s", refSchema, refTable, refCol))
		}
	}

	fks := make([]starlark.ForeignKey, 0, len(order))
	for _, k := range order {
		fks = append(fks, *fksMap[k])
	}
	return fks, nil
}

func decodeFKAction(code string) string {
	switch code {
	case "a":
		return "NO ACTION"
	case "r":
		return "RESTRICT"
	case "c":
		return "CASCADE"
	case "n":
		return "SET NULL"
	case "d":
		return "SET DEFAULT"
	default:
		return code
	}
}

func decodeFKMatch(code string) string {
	switch code {
	case "f":
		return "FULL"
	case "p":
		return "PARTIAL"
	case "s":
		return ""
	default:
		return code
	}
}

func (d *Database) getUniqueConstraints(ctx context.Context, schemaName, tableName string) ([]starlark.UniqueConstraint, error) {
	nullsNotDistinctExpr := "false"
	if d.serverVersion >= 150000 {
		nullsNotDistinctExpr = "COALESCE(ix.indnullsnotdistinct, false)"
	}
	rows, err := d.pool.Query(ctx, fmt.Sprintf(`
		SELECT con.conname, con.condeferrable, con.condeferred,
		       %s, a.attname
		FROM pg_constraint con
		JOIN pg_class c ON c.oid = con.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_index ix ON ix.indexrelid = con.conindid
		JOIN UNNEST(con.conkey) WITH ORDINALITY k(attnum, ord) ON true
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = k.attnum
		WHERE n.nspname = $1 AND c.relname = $2 AND con.contype = 'u'
		ORDER BY con.conname, k.ord
	`, nullsNotDistinctExpr), schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query unique constraints for %s.%s: %w", schemaName, tableName, err)
	}
	defer rows.Close()

	byName := make(map[string]*starlark.UniqueConstraint)
	var order []string
	for rows.Next() {
		var name, col string
		var deferrable, deferred, nullsNotDistinct bool
		if err := rows.Scan(&name, &deferrable, &deferred, &nullsNotDistinct, &col); err != nil {
			return nil, err
		}
		uq, ok := byName[name]
		if !ok {
			uq = &starlark.UniqueConstraint{
				Name:              name,
				NullsNotDistinct:  nullsNotDistinct,
				Deferrable:        deferrable,
				InitiallyDeferred: deferred,
			}
			byName[name] = uq
			order = append(order, name)
		}
		uq.Columns = append(uq.Columns, col)
	}
	out := make([]starlark.UniqueConstraint, 0, len(order))
	for _, k := range order {
		out = append(out, *byName[k])
	}
	return out, nil
}

func (d *Database) getCheckConstraints(ctx context.Context, schemaName, tableName string) ([]starlark.CheckConstraint, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT con.conname, pg_get_expr(con.conbin, con.conrelid), con.connoinherit, NOT con.convalidated
		FROM pg_constraint con
		JOIN pg_class c ON c.oid = con.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = $1 AND c.relname = $2 AND con.contype = 'c'
		ORDER BY con.conname
	`, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query check constraints for %s.%s: %w", schemaName, tableName, err)
	}
	defer rows.Close()

	var out []starlark.CheckConstraint
	for rows.Next() {
		var chk starlark.CheckConstraint
		if err := rows.Scan(&chk.Name, &chk.Expression, &chk.NoInherit, &chk.NotValid); err != nil {
			return nil, err
		}
		out = append(out, chk)
	}
	return out, nil
}

func (d *Database) getExclusionConstraints(ctx context.Context, schemaName, tableName string) ([]starlark.ExclusionConstraint, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT con.conname, pg_get_constraintdef(con.oid), con.condeferrable, con.condeferred
		FROM pg_constraint con
		JOIN pg_class c ON c.oid = con.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = $1 AND c.relname = $2 AND con.contype = 'x'
		ORDER BY con.conname
	`, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query exclusion constraints for %s.%s: %w", schemaName, tableName, err)
	}
	defer rows.Close()

	var out []starlark.ExclusionConstraint
	for rows.Next() {
		var ex starlark.ExclusionConstraint
		var def string
		if err := rows.Scan(&ex.Name, &def, &ex.Deferrable, &ex.InitiallyDeferred); err != nil {
			return nil, err
		}
		ex.Elements = []string{def}
		out = append(out, ex)
	}
	return out, nil
}

func (d *Database) getIndices(ctx context.Context, schemaName, tableName string) ([]starlark.Index, error) {
	nullsNotDistinctExpr := "false"
	if d.serverVersion >= 150000 {
		nullsNotDistinctExpr = "ix.indnullsnotdistinct"
	}
	rows, err := d.pool.Query(ctx, fmt.Sprintf(`
		SELECT
			i.relname,
			ix.indisunique,
			am.amname,
			COALESCE(pg_get_expr(ix.indpred, ix.indrelid), ''),
			%s,
			COALESCE(ts.spcname, ''),
			COALESCE(i.reloptions, ARRAY[]::text[]),
			ix.indnkeyatts,
			ARRAY(
				SELECT pg_get_indexdef(ix.indexrelid, gs.pos, true)
				FROM generate_series(1, ix.indnatts) AS gs(pos)
			)
		FROM pg_index ix
		JOIN pg_class t ON t.oid = ix.indrelid
		JOIN pg_namespace n ON n.oid = t.relnamespace
		JOIN pg_class i ON i.oid = ix.indexrelid
		JOIN pg_am am ON am.oid = i.relam
		LEFT JOIN pg_tablespace ts ON ts.oid = i.reltablespace
		WHERE n.nspname = $1
		  AND t.relname = $2
		  AND NOT ix.indisprimary
		  AND NOT EXISTS (
			  SELECT 1 FROM pg_constraint con
			  WHERE con.conindid = ix.indexrelid AND con.contype IN ('p', 'u', 'x')
		  )
		ORDER BY i.relname
	`, nullsNotDistinctExpr), schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query indices for %s.%s: %w", schemaName, tableName, err)
	}
	defer rows.Close()

	var indices []starlark.Index
	for rows.Next() {
		var idx starlark.Index
		var nKeyAtts int
		var allCols []string
		if err := rows.Scan(
			&idx.Name, &idx.Unique, &idx.Method, &idx.Where,
			&idx.NullsNotDistinct, &idx.Tablespace, &idx.With,
			&nKeyAtts, &allCols,
		); err != nil {
			return nil, fmt.Errorf("failed to scan index info: %w", err)
		}
		if nKeyAtts > 0 && nKeyAtts <= len(allCols) {
			idx.Columns = allCols[:nKeyAtts]
			if nKeyAtts < len(allCols) {
				idx.Include = allCols[nKeyAtts:]
			}
		} else {
			idx.Columns = allCols
		}
		indices = append(indices, idx)
	}
	return indices, nil
}

func (d *Database) getPartitionColumns(ctx context.Context, schemaName, tableName string) ([]string, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT a.attname
		FROM pg_partitioned_table pt
		JOIN pg_class c ON c.oid = pt.partrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN UNNEST(pt.partattrs) WITH ORDINALITY k(attnum, ord) ON true
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = k.attnum
		WHERE n.nspname = $1 AND c.relname = $2
		ORDER BY k.ord
	`, schemaName, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []string
	for rows.Next() {
		var col string
		if err := rows.Scan(&col); err != nil {
			return nil, err
		}
		cols = append(cols, col)
	}
	return cols, nil
}

func (d *Database) getPartitionParent(ctx context.Context, schemaName, tableName string) (string, error) {
	var parent string
	err := d.pool.QueryRow(ctx, `
		SELECT pn.nspname || '.' || p.relname
		FROM pg_inherits inh
		JOIN pg_class c ON c.oid = inh.inhrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_class p ON p.oid = inh.inhparent
		JOIN pg_namespace pn ON pn.oid = p.relnamespace
		WHERE n.nspname = $1 AND c.relname = $2
		LIMIT 1
	`, schemaName, tableName).Scan(&parent)
	return parent, err
}

func (d *Database) getViews(ctx context.Context) ([]starlark.View, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT n.nspname, c.relname, pg_get_viewdef(c.oid, true), pg_get_userbyid(c.relowner)
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind = 'v'
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY n.nspname, c.relname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query views: %w", err)
	}
	defer rows.Close()

	var views []starlark.View
	for rows.Next() {
		var v starlark.View
		if err := rows.Scan(&v.Schema, &v.Name, &v.Query, &v.Owner); err != nil {
			return nil, err
		}
		v.OrReplace = true
		views = append(views, v)
	}
	return views, nil
}

func (d *Database) getMaterializedViews(ctx context.Context) ([]starlark.MaterializedView, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT n.nspname, c.relname, pg_get_viewdef(c.oid, true), c.relispopulated,
		       COALESCE(ts.spcname, ''), COALESCE(c.reloptions, ARRAY[]::text[]),
		       pg_get_userbyid(c.relowner)
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_tablespace ts ON ts.oid = c.reltablespace
		WHERE c.relkind = 'm'
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY n.nspname, c.relname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query materialized views: %w", err)
	}
	defer rows.Close()

	var mvs []starlark.MaterializedView
	for rows.Next() {
		var mv starlark.MaterializedView
		if err := rows.Scan(&mv.Schema, &mv.Name, &mv.Query, &mv.WithData, &mv.Tablespace, &mv.StorageParams, &mv.Owner); err != nil {
			return nil, err
		}
		mvs = append(mvs, mv)
	}
	for i := range mvs {
		idxs, err := d.getIndices(ctx, mvs[i].Schema, mvs[i].Name)
		if err != nil {
			return nil, err
		}
		mvs[i].Indices = idxs
	}
	return mvs, nil
}

func (d *Database) getRoutines(ctx context.Context) ([]starlark.Function, []starlark.Procedure, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT
			n.nspname,
			p.proname,
			p.prokind::text,
			pg_get_function_arguments(p.oid),
			COALESCE(pg_get_function_result(p.oid), ''),
			l.lanname,
			p.prosrc,
			p.provolatile::text,
			p.prosecdef,
			p.proisstrict,
			p.proparallel::text,
			pg_get_userbyid(p.proowner)
		FROM pg_proc p
		JOIN pg_namespace n ON n.oid = p.pronamespace
		JOIN pg_language l ON l.oid = p.prolang
		WHERE p.prokind IN ('f', 'p')
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		  AND NOT EXISTS (
			  SELECT 1 FROM pg_depend dep
			  WHERE dep.objid = p.oid AND dep.deptype = 'e'
		  )
		ORDER BY n.nspname, p.proname
	`)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query functions/procedures: %w", err)
	}
	defer rows.Close()

	var funcs []starlark.Function
	var procs []starlark.Procedure
	for rows.Next() {
		var schema, name, kind, argsStr, returns, lang, body, vol, parallel, owner string
		var secDef, strict bool
		if err := rows.Scan(&schema, &name, &kind, &argsStr, &returns, &lang, &body, &vol, &secDef, &strict, &parallel, &owner); err != nil {
			return nil, nil, err
		}
		args := parseIntrospectedArgs(argsStr)
		if kind == "p" {
			procs = append(procs, starlark.Procedure{
				Name:            name,
				Schema:          schema,
				Args:            args,
				Language:        lang,
				Body:            body,
				SecurityDefiner: secDef,
				Owner:           owner,
			})
		} else {
			funcs = append(funcs, starlark.Function{
				Name:            name,
				Schema:          schema,
				Args:            args,
				Returns:         returns,
				Language:        lang,
				Body:            body,
				Volatility:      decodeVolatility(vol),
				SecurityDefiner: secDef,
				Strict:          strict,
				Parallel:        decodeParallel(parallel),
				Owner:           owner,
			})
		}
	}
	return funcs, procs, nil
}

func parseIntrospectedArgs(s string) []starlark.FunctionArg {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var args []starlark.FunctionArg
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		fields := strings.Fields(p)
		if len(fields) == 1 {
			args = append(args, starlark.FunctionArg{Type: fields[0]})
		} else {
			args = append(args, starlark.FunctionArg{
				Name: fields[0],
				Type: strings.Join(fields[1:], " "),
			})
		}
	}
	return args
}

func decodeVolatility(v string) string {
	switch v {
	case "i":
		return "IMMUTABLE"
	case "s":
		return "STABLE"
	case "v":
		return "VOLATILE"
	default:
		return ""
	}
}

func decodeParallel(p string) string {
	switch p {
	case "u":
		return "UNSAFE"
	case "r":
		return "RESTRICTED"
	case "s":
		return "SAFE"
	default:
		return ""
	}
}

func (d *Database) getTriggers(ctx context.Context) ([]starlark.Trigger, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT
			n.nspname,
			c.relname,
			t.tgname,
			pn.nspname || '.' || p.proname,
			t.tgtype::int
		FROM pg_trigger t
		JOIN pg_class c ON c.oid = t.tgrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_proc p ON p.oid = t.tgfoid
		JOIN pg_namespace pn ON pn.oid = p.pronamespace
		WHERE NOT t.tgisinternal
		  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY n.nspname, c.relname, t.tgname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query triggers: %w", err)
	}
	defer rows.Close()

	var trigs []starlark.Trigger
	for rows.Next() {
		var tr starlark.Trigger
		var tgType int
		if err := rows.Scan(&tr.Schema, &tr.Table, &tr.Name, &tr.Function, &tgType); err != nil {
			return nil, err
		}
		if tgType&1 != 0 {
			tr.ForEach = "ROW"
		} else {
			tr.ForEach = "STATEMENT"
		}
		switch {
		case tgType&2 != 0:
			tr.Timing = "BEFORE"
		case tgType&64 != 0:
			tr.Timing = "INSTEAD OF"
		default:
			tr.Timing = "AFTER"
		}
		if tgType&4 != 0 {
			tr.Events = append(tr.Events, "INSERT")
		}
		if tgType&8 != 0 {
			tr.Events = append(tr.Events, "DELETE")
		}
		if tgType&16 != 0 {
			tr.Events = append(tr.Events, "UPDATE")
		}
		if tgType&32 != 0 {
			tr.Events = append(tr.Events, "TRUNCATE")
		}
		trigs = append(trigs, tr)
	}
	return trigs, nil
}

func (d *Database) getPolicies(ctx context.Context) ([]starlark.Policy, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT
			n.nspname,
			c.relname,
			pol.polname,
			pol.polpermissive,
			pol.polcmd::text,
			COALESCE(pg_get_expr(pol.polqual, pol.polrelid), ''),
			COALESCE(pg_get_expr(pol.polwithcheck, pol.polrelid), ''),
			ARRAY(
				SELECT CASE WHEN r = 0 THEN 'PUBLIC' ELSE pg_get_userbyid(r) END
				FROM UNNEST(pol.polroles) AS r
			)
		FROM pg_policy pol
		JOIN pg_class c ON c.oid = pol.polrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY n.nspname, c.relname, pol.polname
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query policies: %w", err)
	}
	defer rows.Close()

	var pols []starlark.Policy
	for rows.Next() {
		var p starlark.Policy
		var cmd string
		if err := rows.Scan(&p.Schema, &p.Table, &p.Name, &p.Permissive, &cmd, &p.Using, &p.WithCheck, &p.Roles); err != nil {
			return nil, err
		}
		switch cmd {
		case "*":
			p.Command = "ALL"
		case "r":
			p.Command = "SELECT"
		case "a":
			p.Command = "INSERT"
		case "w":
			p.Command = "UPDATE"
		case "d":
			p.Command = "DELETE"
		default:
			p.Command = cmd
		}
		pols = append(pols, p)
	}
	return pols, nil
}
