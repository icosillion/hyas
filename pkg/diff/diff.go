package diff

import (
	"fmt"
	"strings"

	"github.com/icosillion/hyas/pkg/starlark"
)

type ChangeType string

const (
	CreateTable ChangeType = "CREATE_TABLE"
	DropTable   ChangeType = "DROP_TABLE"
	AddColumn   ChangeType = "ADD_COLUMN"
	DropColumn  ChangeType = "DROP_COLUMN"
	AlterColumn ChangeType = "ALTER_COLUMN"
	AddIndex    ChangeType = "ADD_INDEX"
)

type Change struct {
	Type      ChangeType
	TableName string
	Column    *starlark.Column
	Table     *starlark.Table
	Index     *starlark.Index
}

func (c Change) String() string {
	switch c.Type {
	case CreateTable:
		return fmt.Sprintf("Create table %s", c.TableName)
	case DropTable:
		return fmt.Sprintf("Drop table %s", c.TableName)
	case AddColumn:
		return fmt.Sprintf("Add column %s to table %s", c.Column.Name, c.TableName)
	case DropColumn:
		return fmt.Sprintf("Drop column %s from table %s", c.Column.Name, c.TableName)
	case AlterColumn:
		return fmt.Sprintf("Alter column %s in table %s", c.Column.Name, c.TableName)
	case AddIndex:
		return fmt.Sprintf("Add index %s to table %s", c.Index.Name, c.TableName)
	default:
		return "Unknown change"
	}
}

func Diff(current, desired *starlark.Config) []Change {
	var changes []Change

	currentTables := make(map[string]starlark.Table)
	for _, t := range current.Tables {
		currentTables[t.Name] = t
	}

	desiredTables := make(map[string]starlark.Table)
	for _, t := range desired.Tables {
		desiredTables[t.Name] = t
	}

	// Tables to create
	for name, t := range desiredTables {
		if _, ok := currentTables[name]; !ok {
			changes = append(changes, Change{
				Type:      CreateTable,
				TableName: name,
				Table:     &t,
			})
			// Add indices for the new table
			for _, idx := range t.Indices {
				changes = append(changes, Change{
					Type:      AddIndex,
					TableName: name,
					Index:     &idx,
				})
			}
		} else {
			// Compare columns
			changes = append(changes, diffColumns(name, currentTables[name], t)...)
			// Compare indices
			changes = append(changes, diffIndices(name, currentTables[name], t)...)
		}
	}

	// Tables to drop
	for name, t := range currentTables {
		if _, ok := desiredTables[name]; !ok {
			changes = append(changes, Change{
				Type:      DropTable,
				TableName: name,
				Table:     &t,
			})
		}
	}

	return changes
}

func diffColumns(tableName string, current, desired starlark.Table) []Change {
	var changes []Change

	currentCols := make(map[string]starlark.Column)
	for _, c := range current.Columns {
		currentCols[c.Name] = c
	}

	desiredCols := make(map[string]starlark.Column)
	for _, c := range desired.Columns {
		desiredCols[c.Name] = c
	}

	for name, c := range desiredCols {
		if _, ok := currentCols[name]; !ok {
			changes = append(changes, Change{
				Type:      AddColumn,
				TableName: tableName,
				Column:    &c,
			})
		} else {
			// Check for changes in column definition (type, nullability, default)
			currentCol := currentCols[name]
			if currentCol.Type != c.Type || currentCol.Nullable != c.Nullable || currentCol.Default != c.Default {
				changes = append(changes, Change{
					Type:      AlterColumn,
					TableName: tableName,
					Column:    &c,
				})
			}
		}
	}

	for name, c := range currentCols {
		if _, ok := desiredCols[name]; !ok {
			changes = append(changes, Change{
				Type:      DropColumn,
				TableName: tableName,
				Column:    &c,
			})
		}
	}

	return changes
}

func diffIndices(tableName string, current, desired starlark.Table) []Change {
	var changes []Change

	currentIndexes := make(map[string]starlark.Index)
	for _, idx := range current.Indices {
		currentIndexes[idx.Name] = idx
	}

	for _, idx := range desired.Indices {
		if _, ok := currentIndexes[idx.Name]; !ok {
			changes = append(changes, Change{
				Type:      AddIndex,
				TableName: tableName,
				Index:     &idx,
			})
		}
	}

	return changes
}

func RenderSQL(changes []Change) string {
	var sb strings.Builder
	for _, c := range changes {
		switch c.Type {
		case CreateTable:
			sb.WriteString(fmt.Sprintf("CREATE TABLE %s (\n", c.TableName))
			var cols []string
			for _, col := range c.Table.Columns {
				null := "NOT NULL"
				if col.Nullable {
					null = "NULL"
				}
				def := ""
				if col.Default != "" {
					def = " DEFAULT " + strings.TrimPrefix(col.Default, "SQL:")
				}
				cols = append(cols, fmt.Sprintf("  %s %s %s%s", col.Name, col.Type, null, def))
			}
			if len(c.Table.PrimaryKey.Columns) > 0 {
				cols = append(cols, fmt.Sprintf("  PRIMARY KEY (%s)", strings.Join(c.Table.PrimaryKey.Columns, ", ")))
			}
			sb.WriteString(strings.Join(cols, ",\n"))
			sb.WriteString("\n);\n\n")
		case DropTable:
			sb.WriteString(fmt.Sprintf("DROP TABLE %s;\n\n", c.TableName))
		case AddColumn:
			null := "NOT NULL"
			if c.Column.Nullable {
				null = "NULL"
			}
			def := ""
			if c.Column.Default != "" {
				def = " DEFAULT " + strings.TrimPrefix(c.Column.Default, "SQL:")
			}
			sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s %s%s;\n\n", c.TableName, c.Column.Name, c.Column.Type, null, def))
		case DropColumn:
			sb.WriteString(fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s;\n\n", c.TableName, c.Column.Name))
		case AlterColumn:
			null := "NOT NULL"
			if c.Column.Nullable {
				null = "NULL"
			}
			sb.WriteString(fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s TYPE %s;\n", c.TableName, c.Column.Name, c.Column.Type))
			sb.WriteString(fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET %s;\n", c.TableName, c.Column.Name, null))
			if c.Column.Default != "" {
				sb.WriteString(fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET DEFAULT %s;\n", c.TableName, c.Column.Name, strings.TrimPrefix(c.Column.Default, "SQL:")))
			} else {
				sb.WriteString(fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP DEFAULT;\n", c.TableName, c.Column.Name))
			}
			sb.WriteString("\n")
		case AddIndex:
			unique := ""
			if c.Index.Unique {
				unique = "UNIQUE "
			}
			sb.WriteString(fmt.Sprintf("CREATE %sINDEX %s ON %s (%s);\n\n", unique, c.Index.Name, c.TableName, strings.Join(c.Index.Columns, ", ")))
		}
	}
	return sb.String()
}
