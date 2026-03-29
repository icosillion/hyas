package database

import (
	"context"
	"fmt"
	"os"

	"github.com/icosillion/hyas/pkg/starlark"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	pool *pgxpool.Pool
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

func (d *Database) ExecSQL(ctx context.Context, sql string) error {
	if d.pool == nil {
		return fmt.Errorf("cannot execute SQL without database connection (HYAS_DSN is not set)")
	}
	_, err := d.pool.Exec(ctx, sql)
	return err
}

func (d *Database) GetCurrentSchema(ctx context.Context) (*starlark.Config, error) {
	if d.pool == nil {
		return &starlark.Config{Tables: []starlark.Table{}}, nil
	}
	tables := make([]starlark.Table, 0)

	// Fetch tables in public schema
	rows, err := d.pool.Query(ctx, `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, fmt.Errorf("failed to scan table name: %w", err)
		}
		tables = append(tables, starlark.Table{
			Name:   tableName,
			Schema: "public",
		})
	}

	for i := range tables {
		// Fetch columns for each table
		cols, err := d.getColumns(ctx, tables[i].Name)
		if err != nil {
			return nil, err
		}
		tables[i].Columns = cols

		// Fetch primary key
		pk, err := d.getPrimaryKey(ctx, tables[i].Name)
		if err != nil {
			return nil, err
		}
		tables[i].PrimaryKey = pk

		// Fetch foreign keys
		fks, err := d.getForeignKeys(ctx, tables[i].Name)
		if err != nil {
			return nil, err
		}
		tables[i].ForeignKeys = fks

		// Fetch indices
		indices, err := d.getIndices(ctx, tables[i].Name)
		if err != nil {
			return nil, err
		}
		tables[i].Indices = indices
	}

	return &starlark.Config{Tables: tables}, nil
}

func (d *Database) getColumns(ctx context.Context, tableName string) ([]starlark.Column, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT column_name, is_nullable, udt_name, character_maximum_length, column_default
		FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1
		ORDER BY ordinal_position
	`, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query columns for table %s: %w", tableName, err)
	}
	defer rows.Close()

	var columns []starlark.Column
	for rows.Next() {
		var colName, isNullable, udtName string
		var charMaxLength *int
		var colDefault *string
		if err := rows.Scan(&colName, &isNullable, &udtName, &charMaxLength, &colDefault); err != nil {
			return nil, fmt.Errorf("failed to scan column info: %w", err)
		}

		colType := udtName
		if udtName == "varchar" && charMaxLength != nil {
			colType = fmt.Sprintf("character varying(%d)", *charMaxLength)
		}

		defaultVal := ""
		if colDefault != nil {
			defaultVal = "SQL:" + *colDefault
		}

		columns = append(columns, starlark.Column{
			Name:     colName,
			Nullable: isNullable == "YES",
			Type:     colType,
			Default:  defaultVal,
		})
	}
	return columns, nil
}

func (d *Database) getPrimaryKey(ctx context.Context, tableName string) (starlark.PrimaryKey, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT kcu.column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu ON tc.constraint_name = kcu.constraint_name
		WHERE tc.table_schema = 'public' AND tc.table_name = $1 AND tc.constraint_type = 'PRIMARY KEY'
		ORDER BY kcu.ordinal_position
	`, tableName)
	if err != nil {
		return starlark.PrimaryKey{}, fmt.Errorf("failed to query primary key for table %s: %w", tableName, err)
	}
	defer rows.Close()

	var pk starlark.PrimaryKey
	for rows.Next() {
		var colName string
		if err := rows.Scan(&colName); err != nil {
			return starlark.PrimaryKey{}, fmt.Errorf("failed to scan pk column info: %w", err)
		}
		pk.Columns = append(pk.Columns, colName)
	}
	return pk, nil
}

func (d *Database) getForeignKeys(ctx context.Context, tableName string) ([]starlark.ForeignKey, error) {
	rows, err := d.pool.Query(ctx, `
		SELECT
			tc.constraint_name,
			kcu.column_name,
			ccu.table_name AS foreign_table_name,
			ccu.column_name AS foreign_column_name,
			rc.update_rule,
			rc.delete_rule
		FROM information_schema.table_constraints AS tc
		JOIN information_schema.key_column_usage AS kcu ON tc.constraint_name = kcu.constraint_name
		JOIN information_schema.referential_constraints AS rc ON tc.constraint_name = rc.constraint_name
		JOIN information_schema.constraint_column_usage AS ccu ON rc.unique_constraint_name = ccu.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_name = $1
	`, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query foreign keys for table %s: %w", tableName, err)
	}
	defer rows.Close()

	fksMap := make(map[string]*starlark.ForeignKey)
	for rows.Next() {
		var constraintName, colName, refTableName, refColName, updateRule, deleteRule string
		if err := rows.Scan(&constraintName, &colName, &refTableName, &refColName, &updateRule, &deleteRule); err != nil {
			return nil, fmt.Errorf("failed to scan fk info: %w", err)
		}

		fk, ok := fksMap[constraintName]
		if !ok {
			fk = &starlark.ForeignKey{
				Name:     constraintName,
				OnUpdate: updateRule,
				OnDelete: deleteRule,
			}
			fksMap[constraintName] = fk
		}
		fk.Columns = append(fk.Columns, colName)
		fk.RefColumns = append(fk.RefColumns, fmt.Sprintf("table.%s.column.%s", refTableName, refColName))
	}

	var fks []starlark.ForeignKey
	for _, fk := range fksMap {
		fks = append(fks, *fk)
	}
	return fks, nil
}

func (d *Database) getIndices(ctx context.Context, tableName string) ([]starlark.Index, error) {
	// We'll use pg_indexes for simplicity, but it doesn't easily show columns.
	// Let's use pg_index and pg_attribute for more detail.
	rows, err := d.pool.Query(ctx, `
		SELECT
			i.relname as index_name,
			ix.indisunique as is_unique,
			ARRAY_AGG(a.attname ORDER BY k.n) as column_names
		FROM
			pg_class t,
			pg_class i,
			pg_index ix,
			pg_attribute a,
			UNNEST(ix.indkey) WITH ORDINALITY k(attnum, n)
		WHERE
			t.oid = ix.indrelid
			AND i.oid = ix.indexrelid
			AND a.attrelid = t.oid
			AND a.attnum = k.attnum
			AND t.relkind = 'r'
			AND t.relname = $1
			AND ix.indisprimary = false -- Exclude primary key
		GROUP BY
			i.relname, ix.indisunique
	`, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query indices for table %s: %w", tableName, err)
	}
	defer rows.Close()

	var indices []starlark.Index
	for rows.Next() {
		var idx starlark.Index
		if err := rows.Scan(&idx.Name, &idx.Unique, &idx.Columns); err != nil {
			return nil, fmt.Errorf("failed to scan index info: %w", err)
		}
		indices = append(indices, idx)
	}
	return indices, nil
}
