package diff

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/icosillion/hyas/pkg/starlark"
)

type ChangeType string

const (
	CreateExtension       ChangeType = "CREATE_EXTENSION"
	DropExtension         ChangeType = "DROP_EXTENSION"
	CreateSchema          ChangeType = "CREATE_SCHEMA"
	DropSchema            ChangeType = "DROP_SCHEMA"
	CreateEnum            ChangeType = "CREATE_ENUM"
	AlterEnumAddValue     ChangeType = "ALTER_ENUM_ADD_VALUE"
	DropEnum              ChangeType = "DROP_ENUM"
	CreateCompositeType   ChangeType = "CREATE_COMPOSITE_TYPE"
	DropCompositeType     ChangeType = "DROP_COMPOSITE_TYPE"
	CreateRangeType       ChangeType = "CREATE_RANGE_TYPE"
	DropRangeType         ChangeType = "DROP_RANGE_TYPE"
	CreateDomain          ChangeType = "CREATE_DOMAIN"
	DropDomain            ChangeType = "DROP_DOMAIN"
	CreateSequence        ChangeType = "CREATE_SEQUENCE"
	AlterSequence         ChangeType = "ALTER_SEQUENCE"
	DropSequence          ChangeType = "DROP_SEQUENCE"
	CreateTable           ChangeType = "CREATE_TABLE"
	RenameTable           ChangeType = "RENAME_TABLE"
	DropTable             ChangeType = "DROP_TABLE"
	AddColumn             ChangeType = "ADD_COLUMN"
	RenameColumn          ChangeType = "RENAME_COLUMN"
	DropColumn            ChangeType = "DROP_COLUMN"
	AlterColumn           ChangeType = "ALTER_COLUMN"
	AddPrimaryKey         ChangeType = "ADD_PRIMARY_KEY"
	DropPrimaryKey        ChangeType = "DROP_PRIMARY_KEY"
	AddForeignKey         ChangeType = "ADD_FOREIGN_KEY"
	DropForeignKey        ChangeType = "DROP_FOREIGN_KEY"
	AddUnique             ChangeType = "ADD_UNIQUE"
	DropUnique            ChangeType = "DROP_UNIQUE"
	AddCheck              ChangeType = "ADD_CHECK"
	DropCheck             ChangeType = "DROP_CHECK"
	AddExclusion          ChangeType = "ADD_EXCLUSION"
	DropExclusion         ChangeType = "DROP_EXCLUSION"
	EnableRLS             ChangeType = "ENABLE_RLS"
	DisableRLS            ChangeType = "DISABLE_RLS"
	ForceRLS              ChangeType = "FORCE_RLS"
	NoForceRLS            ChangeType = "NO_FORCE_RLS"
	AddIndex              ChangeType = "ADD_INDEX"
	DropIndex             ChangeType = "DROP_INDEX"
	CreateView            ChangeType = "CREATE_VIEW"
	DropView              ChangeType = "DROP_VIEW"
	CreateMaterializedVw  ChangeType = "CREATE_MATERIALIZED_VIEW"
	DropMaterializedVw    ChangeType = "DROP_MATERIALIZED_VIEW"
	CreateFunction        ChangeType = "CREATE_FUNCTION"
	DropFunction          ChangeType = "DROP_FUNCTION"
	CreateProcedure       ChangeType = "CREATE_PROCEDURE"
	DropProcedure         ChangeType = "DROP_PROCEDURE"
	CreateTrigger         ChangeType = "CREATE_TRIGGER"
	DropTrigger           ChangeType = "DROP_TRIGGER"
	CreatePolicy          ChangeType = "CREATE_POLICY"
	DropPolicy            ChangeType = "DROP_POLICY"
	CreateRole            ChangeType = "CREATE_ROLE"
	AlterRole             ChangeType = "ALTER_ROLE"
	DropRole              ChangeType = "DROP_ROLE"
	GrantPrivilege        ChangeType = "GRANT"
	AlterDefaultPrivilege ChangeType = "ALTER_DEFAULT_PRIVILEGE"
	SetComment            ChangeType = "SET_COMMENT"
)

type Change struct {
	Type             ChangeType
	SchemaName       string
	TableName        string
	OldName          string
	NonTransactional bool

	Extension        *starlark.Extension
	Schema           *starlark.Schema
	Enum             *starlark.Enum
	EnumValue        string
	CompositeType    *starlark.CompositeType
	RangeType        *starlark.RangeType
	Domain           *starlark.Domain
	Sequence         *starlark.Sequence
	Table            *starlark.Table
	Column           *starlark.Column
	CurrentColumn    *starlark.Column
	PrimaryKey       *starlark.PrimaryKey
	ForeignKey       *starlark.ForeignKey
	Unique           *starlark.UniqueConstraint
	Check            *starlark.CheckConstraint
	Exclusion        *starlark.ExclusionConstraint
	Index            *starlark.Index
	View             *starlark.View
	MaterializedView *starlark.MaterializedView
	Function         *starlark.Function
	Procedure        *starlark.Procedure
	Trigger          *starlark.Trigger
	Policy           *starlark.Policy
	Role             *starlark.Role
	Grant            *starlark.Grant
	DefaultPrivilege *starlark.DefaultPrivilege
	Comment          *starlark.Comment
}

func (c Change) String() string {
	switch c.Type {
	case CreateExtension:
		return fmt.Sprintf("Create extension %s", c.Extension.Name)
	case DropExtension:
		return fmt.Sprintf("Drop extension %s", c.Extension.Name)
	case CreateSchema:
		return fmt.Sprintf("Create schema %s", c.Schema.Name)
	case DropSchema:
		return fmt.Sprintf("Drop schema %s", c.Schema.Name)
	case CreateEnum:
		return fmt.Sprintf("Create enum %s", c.Enum.Name)
	case AlterEnumAddValue:
		return fmt.Sprintf("Add value %s to enum %s", c.EnumValue, c.Enum.Name)
	case DropEnum:
		return fmt.Sprintf("Drop enum %s", c.Enum.Name)
	case CreateCompositeType:
		return fmt.Sprintf("Create composite type %s", c.CompositeType.Name)
	case DropCompositeType:
		return fmt.Sprintf("Drop composite type %s", c.CompositeType.Name)
	case CreateRangeType:
		return fmt.Sprintf("Create range type %s", c.RangeType.Name)
	case DropRangeType:
		return fmt.Sprintf("Drop range type %s", c.RangeType.Name)
	case CreateDomain:
		return fmt.Sprintf("Create domain %s", c.Domain.Name)
	case DropDomain:
		return fmt.Sprintf("Drop domain %s", c.Domain.Name)
	case CreateSequence:
		return fmt.Sprintf("Create sequence %s", c.Sequence.Name)
	case AlterSequence:
		return fmt.Sprintf("Alter sequence %s", c.Sequence.Name)
	case DropSequence:
		return fmt.Sprintf("Drop sequence %s", c.Sequence.Name)
	case CreateTable:
		return fmt.Sprintf("Create table %s", c.TableName)
	case RenameTable:
		return fmt.Sprintf("Rename table %s to %s", c.OldName, c.TableName)
	case DropTable:
		return fmt.Sprintf("Drop table %s", c.TableName)
	case AddColumn:
		return fmt.Sprintf("Add column %s to table %s", c.Column.Name, c.TableName)
	case RenameColumn:
		return fmt.Sprintf("Rename column %s to %s in table %s", c.OldName, c.Column.Name, c.TableName)
	case DropColumn:
		return fmt.Sprintf("Drop column %s from table %s", c.Column.Name, c.TableName)
	case AlterColumn:
		return fmt.Sprintf("Alter column %s in table %s", c.Column.Name, c.TableName)
	case AddPrimaryKey:
		return fmt.Sprintf("Add primary key to table %s", c.TableName)
	case DropPrimaryKey:
		return fmt.Sprintf("Drop primary key from table %s", c.TableName)
	case AddForeignKey:
		return fmt.Sprintf("Add foreign key %s to table %s", c.ForeignKey.Name, c.TableName)
	case DropForeignKey:
		return fmt.Sprintf("Drop foreign key %s from table %s", c.ForeignKey.Name, c.TableName)
	case AddUnique:
		return fmt.Sprintf("Add unique constraint %s to table %s", c.Unique.Name, c.TableName)
	case DropUnique:
		return fmt.Sprintf("Drop unique constraint %s from table %s", c.Unique.Name, c.TableName)
	case AddCheck:
		return fmt.Sprintf("Add check constraint %s to table %s", c.Check.Name, c.TableName)
	case DropCheck:
		return fmt.Sprintf("Drop check constraint %s from table %s", c.Check.Name, c.TableName)
	case AddExclusion:
		return fmt.Sprintf("Add exclusion constraint %s to table %s", c.Exclusion.Name, c.TableName)
	case DropExclusion:
		return fmt.Sprintf("Drop exclusion constraint %s from table %s", c.Exclusion.Name, c.TableName)
	case EnableRLS:
		return fmt.Sprintf("Enable row-level security on table %s", c.TableName)
	case DisableRLS:
		return fmt.Sprintf("Disable row-level security on table %s", c.TableName)
	case ForceRLS:
		return fmt.Sprintf("Force row-level security on table %s", c.TableName)
	case NoForceRLS:
		return fmt.Sprintf("Disable forced row-level security on table %s", c.TableName)
	case AddIndex:
		return fmt.Sprintf("Add index %s to table %s", c.Index.Name, c.TableName)
	case DropIndex:
		return fmt.Sprintf("Drop index %s from table %s", c.Index.Name, c.TableName)
	case CreateView:
		return fmt.Sprintf("Create or replace view %s", c.View.Name)
	case DropView:
		return fmt.Sprintf("Drop view %s", c.View.Name)
	case CreateMaterializedVw:
		return fmt.Sprintf("Create materialized view %s", c.MaterializedView.Name)
	case DropMaterializedVw:
		return fmt.Sprintf("Drop materialized view %s", c.MaterializedView.Name)
	case CreateFunction:
		return fmt.Sprintf("Create or replace function %s", c.Function.Name)
	case DropFunction:
		return fmt.Sprintf("Drop function %s", c.Function.Name)
	case CreateProcedure:
		return fmt.Sprintf("Create or replace procedure %s", c.Procedure.Name)
	case DropProcedure:
		return fmt.Sprintf("Drop procedure %s", c.Procedure.Name)
	case CreateTrigger:
		return fmt.Sprintf("Create trigger %s on table %s", c.Trigger.Name, c.Trigger.Table)
	case DropTrigger:
		return fmt.Sprintf("Drop trigger %s on table %s", c.Trigger.Name, c.Trigger.Table)
	case CreatePolicy:
		return fmt.Sprintf("Create policy %s on table %s", c.Policy.Name, c.Policy.Table)
	case DropPolicy:
		return fmt.Sprintf("Drop policy %s on table %s", c.Policy.Name, c.Policy.Table)
	case CreateRole:
		return fmt.Sprintf("Create role %s", c.Role.Name)
	case AlterRole:
		return fmt.Sprintf("Alter role %s", c.Role.Name)
	case DropRole:
		return fmt.Sprintf("Drop role %s", c.Role.Name)
	case GrantPrivilege:
		return fmt.Sprintf("Grant %s on %s %s to %s", strings.Join(c.Grant.Privileges, ", "), c.Grant.ObjectType, c.Grant.ObjectName, c.Grant.To)
	case AlterDefaultPrivilege:
		return fmt.Sprintf("Alter default privileges on %s to %s", c.DefaultPrivilege.OnObjectType, c.DefaultPrivilege.To)
	case SetComment:
		return fmt.Sprintf("Set comment on %s %s", c.Comment.ObjectType, c.Comment.Target)
	default:
		return "Unknown change"
	}
}

// ActionKind classifies a Change as a creation, modification, or removal.
type ActionKind string

const (
	ActionCreate ActionKind = "create"
	ActionAlter  ActionKind = "alter"
	ActionDrop   ActionKind = "drop"
)

// Action returns whether this change creates, alters, or drops an object.
func (c Change) Action() ActionKind {
	switch c.Type {
	case DropExtension, DropSchema, DropEnum, DropCompositeType, DropRangeType,
		DropDomain, DropSequence, DropTable, DropColumn, DropPrimaryKey,
		DropForeignKey, DropUnique, DropCheck, DropExclusion,
		DisableRLS, NoForceRLS, DropIndex, DropView, DropMaterializedVw,
		DropFunction, DropProcedure, DropTrigger, DropPolicy, DropRole:
		return ActionDrop
	case AlterEnumAddValue, AlterSequence, RenameTable, RenameColumn,
		AlterColumn, AlterRole, AlterDefaultPrivilege, SetComment:
		return ActionAlter
	default:
		return ActionCreate
	}
}

// IsDestructive reports whether the change drops a schema object or column.
func (c Change) IsDestructive() bool {
	return c.Action() == ActionDrop
}

// Summary holds counts of changes grouped by action kind.
type Summary struct {
	Create int
	Alter  int
	Drop   int
}

// Summarize counts the number of create, alter, and drop changes.
func Summarize(changes []Change) Summary {
	var s Summary
	for _, c := range changes {
		switch c.Action() {
		case ActionCreate:
			s.Create++
		case ActionAlter:
			s.Alter++
		case ActionDrop:
			s.Drop++
		}
	}
	return s
}

func normSchema(s string) string {
	if s == "" {
		return "public"
	}
	return s
}

func objKey(schema, name string) string {
	return normSchema(schema) + "." + name
}

// Diff computes the ordered list of changes needed to bring current to desired.
func Diff(current, desired *starlark.Config) []Change {
	if current == nil {
		current = &starlark.Config{}
	}
	if desired == nil {
		desired = &starlark.Config{}
	}

	var changes []Change

	// 1. Roles (only when desired roles are declared)
	changes = append(changes, diffRoles(current.Roles, desired.Roles)...)

	// 2. Extensions
	changes = append(changes, diffExtensions(current.Extensions, desired.Extensions)...)

	// 3. Schemas
	changes = append(changes, diffSchemas(current.Schemas, desired.Schemas)...)

	// 4. Custom Types & Domains
	changes = append(changes, diffEnums(current.Enums, desired.Enums)...)
	changes = append(changes, diffCompositeTypes(current.CompositeTypes, desired.CompositeTypes)...)
	changes = append(changes, diffRangeTypes(current.RangeTypes, desired.RangeTypes)...)
	changes = append(changes, diffDomains(current.Domains, desired.Domains)...)

	// 5. Sequences
	changes = append(changes, diffSequences(current.Sequences, desired.Sequences)...)

	// 6. Tables, columns, constraints, FKs, and indices
	changes = append(changes, diffTables(current.Tables, desired.Tables)...)

	// 7. Views & Materialized Views
	changes = append(changes, diffViews(current.Views, desired.Views)...)
	changes = append(changes, diffMaterializedViews(current.MaterializedViews, desired.MaterializedViews)...)

	// 8. Functions & Procedures
	changes = append(changes, diffFunctions(current.Functions, desired.Functions)...)
	changes = append(changes, diffProcedures(current.Procedures, desired.Procedures)...)

	// 9. Triggers
	changes = append(changes, diffTriggers(current.Triggers, desired.Triggers)...)

	// 10. Policies
	changes = append(changes, diffPolicies(current.Policies, desired.Policies)...)

	// 11. Grants & Default Privileges
	for i := range desired.Grants {
		g := desired.Grants[i]
		changes = append(changes, Change{Type: GrantPrivilege, Grant: &g})
	}
	for i := range desired.DefaultPrivileges {
		dp := desired.DefaultPrivileges[i]
		changes = append(changes, Change{Type: AlterDefaultPrivilege, DefaultPrivilege: &dp})
	}

	// 12. Comments
	for i := range desired.Comments {
		cm := desired.Comments[i]
		changes = append(changes, Change{Type: SetComment, Comment: &cm})
	}

	return changes
}

func diffRoles(current, desired []starlark.Role) []Change {
	var changes []Change
	curMap := make(map[string]starlark.Role)
	for _, r := range current {
		curMap[r.Name] = r
	}
	desMap := make(map[string]starlark.Role)
	for _, r := range desired {
		desMap[r.Name] = r
	}
	for _, r := range desired {
		rc := r
		if cur, ok := curMap[r.Name]; !ok {
			changes = append(changes, Change{Type: CreateRole, Role: &rc})
		} else if !reflect.DeepEqual(cur, r) {
			changes = append(changes, Change{Type: AlterRole, Role: &rc})
		}
	}
	for _, r := range current {
		if _, ok := desMap[r.Name]; !ok {
			rc := r
			changes = append(changes, Change{Type: DropRole, Role: &rc})
		}
	}
	return changes
}

func diffExtensions(current, desired []starlark.Extension) []Change {
	var changes []Change
	curMap := make(map[string]starlark.Extension)
	for _, e := range current {
		curMap[e.Name] = e
	}
	desMap := make(map[string]starlark.Extension)
	for _, e := range desired {
		desMap[e.Name] = e
	}
	for _, e := range desired {
		if _, ok := curMap[e.Name]; !ok {
			ec := e
			changes = append(changes, Change{Type: CreateExtension, Extension: &ec})
		}
	}
	for _, e := range current {
		if _, ok := desMap[e.Name]; !ok {
			ec := e
			changes = append(changes, Change{Type: DropExtension, Extension: &ec})
		}
	}
	return changes
}

func diffSchemas(current, desired []starlark.Schema) []Change {
	var changes []Change
	curMap := make(map[string]starlark.Schema)
	for _, s := range current {
		curMap[s.Name] = s
	}
	desMap := make(map[string]starlark.Schema)
	for _, s := range desired {
		desMap[s.Name] = s
	}
	for _, s := range desired {
		if _, ok := curMap[s.Name]; !ok {
			sc := s
			changes = append(changes, Change{Type: CreateSchema, Schema: &sc})
		}
	}
	for _, s := range current {
		if s.Name == "public" {
			continue
		}
		if _, ok := desMap[s.Name]; !ok {
			sc := s
			changes = append(changes, Change{Type: DropSchema, Schema: &sc})
		}
	}
	return changes
}

func diffEnums(current, desired []starlark.Enum) []Change {
	var changes []Change
	curMap := make(map[string]starlark.Enum)
	for _, e := range current {
		curMap[objKey(e.Schema, e.Name)] = e
	}
	desMap := make(map[string]starlark.Enum)
	for _, e := range desired {
		desMap[objKey(e.Schema, e.Name)] = e
	}
	for _, e := range desired {
		ec := e
		cur, ok := curMap[objKey(e.Schema, e.Name)]
		if !ok {
			changes = append(changes, Change{Type: CreateEnum, SchemaName: e.Schema, Enum: &ec})
			continue
		}
		existingVals := make(map[string]bool)
		for _, v := range cur.Values {
			existingVals[v] = true
		}
		for _, v := range e.Values {
			if !existingVals[v] {
				changes = append(changes, Change{
					Type:       AlterEnumAddValue,
					SchemaName: e.Schema,
					Enum:       &ec,
					EnumValue:  v,
				})
			}
		}
	}
	for _, e := range current {
		if _, ok := desMap[objKey(e.Schema, e.Name)]; !ok {
			ec := e
			changes = append(changes, Change{Type: DropEnum, SchemaName: e.Schema, Enum: &ec})
		}
	}
	return changes
}

func diffCompositeTypes(current, desired []starlark.CompositeType) []Change {
	var changes []Change
	curMap := make(map[string]starlark.CompositeType)
	for _, t := range current {
		curMap[objKey(t.Schema, t.Name)] = t
	}
	desMap := make(map[string]starlark.CompositeType)
	for _, t := range desired {
		desMap[objKey(t.Schema, t.Name)] = t
	}
	for _, t := range desired {
		if _, ok := curMap[objKey(t.Schema, t.Name)]; !ok {
			tc := t
			changes = append(changes, Change{Type: CreateCompositeType, SchemaName: t.Schema, CompositeType: &tc})
		}
	}
	for _, t := range current {
		if _, ok := desMap[objKey(t.Schema, t.Name)]; !ok {
			tc := t
			changes = append(changes, Change{Type: DropCompositeType, SchemaName: t.Schema, CompositeType: &tc})
		}
	}
	return changes
}

func diffRangeTypes(current, desired []starlark.RangeType) []Change {
	var changes []Change
	curMap := make(map[string]starlark.RangeType)
	for _, t := range current {
		curMap[objKey(t.Schema, t.Name)] = t
	}
	desMap := make(map[string]starlark.RangeType)
	for _, t := range desired {
		desMap[objKey(t.Schema, t.Name)] = t
	}
	for _, t := range desired {
		if _, ok := curMap[objKey(t.Schema, t.Name)]; !ok {
			tc := t
			changes = append(changes, Change{Type: CreateRangeType, SchemaName: t.Schema, RangeType: &tc})
		}
	}
	for _, t := range current {
		if _, ok := desMap[objKey(t.Schema, t.Name)]; !ok {
			tc := t
			changes = append(changes, Change{Type: DropRangeType, SchemaName: t.Schema, RangeType: &tc})
		}
	}
	return changes
}

func diffDomains(current, desired []starlark.Domain) []Change {
	var changes []Change
	curMap := make(map[string]starlark.Domain)
	for _, d := range current {
		curMap[objKey(d.Schema, d.Name)] = d
	}
	desMap := make(map[string]starlark.Domain)
	for _, d := range desired {
		desMap[objKey(d.Schema, d.Name)] = d
	}
	for _, d := range desired {
		if _, ok := curMap[objKey(d.Schema, d.Name)]; !ok {
			dc := d
			changes = append(changes, Change{Type: CreateDomain, SchemaName: d.Schema, Domain: &dc})
		}
	}
	for _, d := range current {
		if _, ok := desMap[objKey(d.Schema, d.Name)]; !ok {
			dc := d
			changes = append(changes, Change{Type: DropDomain, SchemaName: d.Schema, Domain: &dc})
		}
	}
	return changes
}

func diffSequences(current, desired []starlark.Sequence) []Change {
	var changes []Change
	curMap := make(map[string]starlark.Sequence)
	for _, s := range current {
		curMap[objKey(s.Schema, s.Name)] = s
	}
	desMap := make(map[string]starlark.Sequence)
	for _, s := range desired {
		desMap[objKey(s.Schema, s.Name)] = s
	}
	for _, s := range desired {
		sc := s
		cur, ok := curMap[objKey(s.Schema, s.Name)]
		if !ok {
			changes = append(changes, Change{Type: CreateSequence, SchemaName: s.Schema, Sequence: &sc})
		} else if !reflect.DeepEqual(cur, s) {
			changes = append(changes, Change{Type: AlterSequence, SchemaName: s.Schema, Sequence: &sc})
		}
	}
	for _, s := range current {
		if _, ok := desMap[objKey(s.Schema, s.Name)]; !ok {
			sc := s
			changes = append(changes, Change{Type: DropSequence, SchemaName: s.Schema, Sequence: &sc})
		}
	}
	return changes
}

func diffTables(current, desired []starlark.Table) []Change {
	var changes []Change

	currentTables := make(map[string]starlark.Table)
	for _, t := range current {
		currentTables[objKey(t.Schema, t.Name)] = t
	}

	desiredTables := make(map[string]starlark.Table)
	for _, t := range desired {
		desiredTables[objKey(t.Schema, t.Name)] = t
	}

	// Sort desired tables topologically (parents/referenced tables first)
	orderedDesired := topoSortTables(desired)

	// Track renamed tables so we don't drop them
	renamedFromKeys := make(map[string]bool)
	for _, t := range orderedDesired {
		if t.RenamedFrom != "" {
			oldKey := objKey(t.Schema, t.RenamedFrom)
			if _, ok := currentTables[oldKey]; ok {
				renamedFromKeys[oldKey] = true
			}
		}
	}

	var deferredFKChanges []Change
	var deferredIndexChanges []Change

	for _, t := range orderedDesired {
		tc := t
		key := objKey(t.Schema, t.Name)

		// Check explicit rename
		if t.RenamedFrom != "" {
			oldKey := objKey(t.Schema, t.RenamedFrom)
			if curTable, ok := currentTables[oldKey]; ok {
				changes = append(changes, Change{
					Type:       RenameTable,
					SchemaName: t.Schema,
					TableName:  t.Name,
					OldName:    t.RenamedFrom,
					Table:      &tc,
				})
				curTable.Name = t.Name
				currentTables[key] = curTable
			}
		}

		cur, exists := currentTables[key]
		if !exists {
			changes = append(changes, Change{
				Type:       CreateTable,
				SchemaName: t.Schema,
				TableName:  t.Name,
				Table:      &tc,
			})
			for i := range t.ForeignKeys {
				fk := t.ForeignKeys[i]
				deferredFKChanges = append(deferredFKChanges, Change{
					Type:       AddForeignKey,
					SchemaName: t.Schema,
					TableName:  t.Name,
					ForeignKey: &fk,
				})
			}
			for i := range t.Indices {
				idx := t.Indices[i]
				deferredIndexChanges = append(deferredIndexChanges, Change{
					Type:             AddIndex,
					SchemaName:       t.Schema,
					TableName:        t.Name,
					Index:            &idx,
					NonTransactional: idx.Concurrently,
				})
			}
			if t.EnableRLS {
				changes = append(changes, Change{Type: EnableRLS, SchemaName: t.Schema, TableName: t.Name, Table: &tc})
			}
			if t.ForceRLS {
				changes = append(changes, Change{Type: ForceRLS, SchemaName: t.Schema, TableName: t.Name, Table: &tc})
			}
			continue
		}

		// Existing table: diff columns, PK, constraints, RLS, FKs, and indices
		changes = append(changes, diffColumns(t.Schema, t.Name, cur, t)...)
		changes = append(changes, diffPrimaryKey(t.Schema, t.Name, cur, t)...)
		changes = append(changes, diffUniqueConstraints(t.Schema, t.Name, cur, t)...)
		changes = append(changes, diffCheckConstraints(t.Schema, t.Name, cur, t)...)
		changes = append(changes, diffExclusionConstraints(t.Schema, t.Name, cur, t)...)
		changes = append(changes, diffRLS(t.Schema, t.Name, cur, t)...)
		deferredFKChanges = append(deferredFKChanges, diffForeignKeys(t.Schema, t.Name, cur, t)...)
		deferredIndexChanges = append(deferredIndexChanges, diffIndices(t.Schema, t.Name, cur, t)...)
	}

	// Emit FK changes after all tables exist
	changes = append(changes, deferredFKChanges...)
	// Emit index changes
	changes = append(changes, deferredIndexChanges...)

	// Tables to drop (in reverse topological order)
	orderedCurrent := topoSortTables(current)
	for i := len(orderedCurrent) - 1; i >= 0; i-- {
		t := orderedCurrent[i]
		key := objKey(t.Schema, t.Name)
		if renamedFromKeys[key] {
			continue
		}
		if _, ok := desiredTables[key]; !ok {
			tc := t
			changes = append(changes, Change{
				Type:       DropTable,
				SchemaName: t.Schema,
				TableName:  t.Name,
				Table:      &tc,
			})
		}
	}

	return changes
}

func topoSortTables(tables []starlark.Table) []starlark.Table {
	byKey := make(map[string]starlark.Table, len(tables))
	keys := make([]string, 0, len(tables))
	for _, t := range tables {
		k := objKey(t.Schema, t.Name)
		byKey[k] = t
		keys = append(keys, k)
	}
	sort.Strings(keys)

	visited := make(map[string]bool)
	visiting := make(map[string]bool)
	var result []starlark.Table

	var visit func(k string)
	visit = func(k string) {
		if visited[k] || visiting[k] {
			return
		}
		visiting[k] = true
		t, ok := byKey[k]
		if ok {
			// Dependencies: partition parent, inherits, and FK referenced tables
			if t.PartitionOf != nil && t.PartitionOf.Parent != "" {
				pKey := t.PartitionOf.Parent
				if !strings.Contains(pKey, ".") {
					pKey = objKey(t.Schema, pKey)
				}
				visit(pKey)
			}
			for _, inh := range t.Inherits {
				iKey := inh
				if !strings.Contains(iKey, ".") {
					iKey = objKey(t.Schema, iKey)
				}
				visit(iKey)
			}
			for _, fk := range t.ForeignKeys {
				for _, ref := range fk.RefColumns {
					refSchema, refTable, _ := ParseRefColumn(ref)
					if refTable != "" {
						rKey := objKey(refSchema, refTable)
						if rKey != k {
							visit(rKey)
						}
					}
				}
			}
			visited[k] = true
			result = append(result, t)
		}
		visiting[k] = false
	}

	for _, k := range keys {
		visit(k)
	}
	return result
}

// ParseRefColumn parses "table.<t>.column.<c>" or "table.<s>.<t>.column.<c>".
func ParseRefColumn(ref string) (schema, table, column string) {
	parts := strings.Split(ref, ".")
	if len(parts) == 4 && parts[0] == "table" && parts[2] == "column" {
		return "public", parts[1], parts[3]
	}
	if len(parts) == 5 && parts[0] == "table" && parts[3] == "column" {
		return parts[1], parts[2], parts[4]
	}
	return "", "", ref
}

func diffColumns(schemaName, tableName string, current, desired starlark.Table) []Change {
	var changes []Change

	currentCols := make(map[string]starlark.Column)
	for _, c := range current.Columns {
		currentCols[c.Name] = c
	}
	desiredCols := make(map[string]starlark.Column)
	for _, c := range desired.Columns {
		desiredCols[c.Name] = c
	}

	renamedFrom := make(map[string]bool)
	for _, c := range desired.Columns {
		if c.RenamedFrom != "" {
			if _, ok := currentCols[c.RenamedFrom]; ok {
				renamedFrom[c.RenamedFrom] = true
			}
		}
	}

	for _, c := range desired.Columns {
		cc := c
		if c.RenamedFrom != "" {
			if oldCol, ok := currentCols[c.RenamedFrom]; ok {
				changes = append(changes, Change{
					Type:       RenameColumn,
					SchemaName: schemaName,
					TableName:  tableName,
					OldName:    c.RenamedFrom,
					Column:     &cc,
				})
				oldCol.Name = c.Name
				currentCols[c.Name] = oldCol
			}
		}

		cur, ok := currentCols[c.Name]
		if !ok {
			changes = append(changes, Change{
				Type:       AddColumn,
				SchemaName: schemaName,
				TableName:  tableName,
				Column:     &cc,
			})
			continue
		}

		if columnsDiffer(cur, c) {
			curCopy := cur
			changes = append(changes, Change{
				Type:          AlterColumn,
				SchemaName:    schemaName,
				TableName:     tableName,
				Column:        &cc,
				CurrentColumn: &curCopy,
			})
		}
	}

	for _, c := range current.Columns {
		if renamedFrom[c.Name] {
			continue
		}
		if _, ok := desiredCols[c.Name]; !ok {
			cc := c
			changes = append(changes, Change{
				Type:       DropColumn,
				SchemaName: schemaName,
				TableName:  tableName,
				Column:     &cc,
			})
		}
	}

	return changes
}

func columnsDiffer(a, b starlark.Column) bool {
	if starlark.NormalizeType(a.Type) != starlark.NormalizeType(b.Type) {
		return true
	}
	if a.Nullable != b.Nullable {
		return true
	}
	if a.Default != b.Default {
		return true
	}
	if a.Identity != b.Identity || a.Generated != b.Generated || a.Collation != b.Collation {
		return true
	}
	return false
}

func diffPrimaryKey(schemaName, tableName string, current, desired starlark.Table) []Change {
	var changes []Change
	curCols := current.PrimaryKey.Columns
	desCols := desired.PrimaryKey.Columns
	if reflect.DeepEqual(curCols, desCols) &&
		current.PrimaryKey.Deferrable == desired.PrimaryKey.Deferrable &&
		current.PrimaryKey.InitiallyDeferred == desired.PrimaryKey.InitiallyDeferred {
		return nil
	}
	if len(curCols) > 0 {
		pk := current.PrimaryKey
		if pk.Name == "" {
			pk.Name = tableName + "_pkey"
		}
		changes = append(changes, Change{
			Type:       DropPrimaryKey,
			SchemaName: schemaName,
			TableName:  tableName,
			PrimaryKey: &pk,
		})
	}
	if len(desCols) > 0 {
		pk := desired.PrimaryKey
		changes = append(changes, Change{
			Type:       AddPrimaryKey,
			SchemaName: schemaName,
			TableName:  tableName,
			PrimaryKey: &pk,
		})
	}
	return changes
}

func diffForeignKeys(schemaName, tableName string, current, desired starlark.Table) []Change {
	var changes []Change
	curMap := make(map[string]starlark.ForeignKey)
	for _, fk := range current.ForeignKeys {
		curMap[fk.Name] = fk
	}
	desMap := make(map[string]starlark.ForeignKey)
	for _, fk := range desired.ForeignKeys {
		desMap[fk.Name] = fk
	}

	for _, fk := range desired.ForeignKeys {
		fkc := fk
		cur, ok := curMap[fk.Name]
		if !ok {
			changes = append(changes, Change{Type: AddForeignKey, SchemaName: schemaName, TableName: tableName, ForeignKey: &fkc})
		} else if !reflect.DeepEqual(cur, fk) {
			curCopy := cur
			changes = append(changes, Change{Type: DropForeignKey, SchemaName: schemaName, TableName: tableName, ForeignKey: &curCopy})
			changes = append(changes, Change{Type: AddForeignKey, SchemaName: schemaName, TableName: tableName, ForeignKey: &fkc})
		}
	}
	for _, fk := range current.ForeignKeys {
		if _, ok := desMap[fk.Name]; !ok {
			fkc := fk
			changes = append(changes, Change{Type: DropForeignKey, SchemaName: schemaName, TableName: tableName, ForeignKey: &fkc})
		}
	}
	return changes
}

func diffUniqueConstraints(schemaName, tableName string, current, desired starlark.Table) []Change {
	var changes []Change
	curMap := make(map[string]starlark.UniqueConstraint)
	for _, u := range current.UniqueConstraints {
		curMap[u.Name] = u
	}
	desMap := make(map[string]starlark.UniqueConstraint)
	for _, u := range desired.UniqueConstraints {
		desMap[u.Name] = u
	}
	for _, u := range desired.UniqueConstraints {
		uc := u
		cur, ok := curMap[u.Name]
		if !ok {
			changes = append(changes, Change{Type: AddUnique, SchemaName: schemaName, TableName: tableName, Unique: &uc})
		} else if !reflect.DeepEqual(cur, u) {
			curCopy := cur
			changes = append(changes, Change{Type: DropUnique, SchemaName: schemaName, TableName: tableName, Unique: &curCopy})
			changes = append(changes, Change{Type: AddUnique, SchemaName: schemaName, TableName: tableName, Unique: &uc})
		}
	}
	for _, u := range current.UniqueConstraints {
		if _, ok := desMap[u.Name]; !ok {
			uc := u
			changes = append(changes, Change{Type: DropUnique, SchemaName: schemaName, TableName: tableName, Unique: &uc})
		}
	}
	return changes
}

func diffCheckConstraints(schemaName, tableName string, current, desired starlark.Table) []Change {
	var changes []Change
	curMap := make(map[string]starlark.CheckConstraint)
	for _, c := range current.CheckConstraints {
		curMap[c.Name] = c
	}
	desMap := make(map[string]starlark.CheckConstraint)
	for _, c := range desired.CheckConstraints {
		desMap[c.Name] = c
	}
	for _, c := range desired.CheckConstraints {
		cc := c
		cur, ok := curMap[c.Name]
		if !ok {
			changes = append(changes, Change{Type: AddCheck, SchemaName: schemaName, TableName: tableName, Check: &cc})
		} else if !reflect.DeepEqual(cur, c) {
			curCopy := cur
			changes = append(changes, Change{Type: DropCheck, SchemaName: schemaName, TableName: tableName, Check: &curCopy})
			changes = append(changes, Change{Type: AddCheck, SchemaName: schemaName, TableName: tableName, Check: &cc})
		}
	}
	for _, c := range current.CheckConstraints {
		if _, ok := desMap[c.Name]; !ok {
			cc := c
			changes = append(changes, Change{Type: DropCheck, SchemaName: schemaName, TableName: tableName, Check: &cc})
		}
	}
	return changes
}

func diffExclusionConstraints(schemaName, tableName string, current, desired starlark.Table) []Change {
	var changes []Change
	curMap := make(map[string]starlark.ExclusionConstraint)
	for _, e := range current.ExclusionConstraints {
		curMap[e.Name] = e
	}
	desMap := make(map[string]starlark.ExclusionConstraint)
	for _, e := range desired.ExclusionConstraints {
		desMap[e.Name] = e
	}
	for _, e := range desired.ExclusionConstraints {
		ec := e
		if _, ok := curMap[e.Name]; !ok {
			changes = append(changes, Change{Type: AddExclusion, SchemaName: schemaName, TableName: tableName, Exclusion: &ec})
		}
	}
	for _, e := range current.ExclusionConstraints {
		if _, ok := desMap[e.Name]; !ok {
			ec := e
			changes = append(changes, Change{Type: DropExclusion, SchemaName: schemaName, TableName: tableName, Exclusion: &ec})
		}
	}
	return changes
}

func diffRLS(schemaName, tableName string, current, desired starlark.Table) []Change {
	var changes []Change
	t := desired
	if !current.EnableRLS && desired.EnableRLS {
		changes = append(changes, Change{Type: EnableRLS, SchemaName: schemaName, TableName: tableName, Table: &t})
	} else if current.EnableRLS && !desired.EnableRLS {
		changes = append(changes, Change{Type: DisableRLS, SchemaName: schemaName, TableName: tableName, Table: &t})
	}
	if !current.ForceRLS && desired.ForceRLS {
		changes = append(changes, Change{Type: ForceRLS, SchemaName: schemaName, TableName: tableName, Table: &t})
	} else if current.ForceRLS && !desired.ForceRLS {
		changes = append(changes, Change{Type: NoForceRLS, SchemaName: schemaName, TableName: tableName, Table: &t})
	}
	return changes
}

func diffIndices(schemaName, tableName string, current, desired starlark.Table) []Change {
	var changes []Change

	currentIndexes := make(map[string]starlark.Index)
	for _, idx := range current.Indices {
		currentIndexes[idx.Name] = idx
	}
	desiredIndexes := make(map[string]starlark.Index)
	for _, idx := range desired.Indices {
		desiredIndexes[idx.Name] = idx
	}

	for _, idx := range desired.Indices {
		ic := idx
		cur, ok := currentIndexes[idx.Name]
		if !ok {
			changes = append(changes, Change{
				Type:             AddIndex,
				SchemaName:       schemaName,
				TableName:        tableName,
				Index:            &ic,
				NonTransactional: idx.Concurrently,
			})
		} else if indicesDiffer(cur, idx) {
			curCopy := cur
			changes = append(changes, Change{
				Type:             DropIndex,
				SchemaName:       schemaName,
				TableName:        tableName,
				Index:            &curCopy,
				NonTransactional: idx.Concurrently,
			})
			changes = append(changes, Change{
				Type:             AddIndex,
				SchemaName:       schemaName,
				TableName:        tableName,
				Index:            &ic,
				NonTransactional: idx.Concurrently,
			})
		}
	}

	for _, idx := range current.Indices {
		if _, ok := desiredIndexes[idx.Name]; !ok {
			ic := idx
			changes = append(changes, Change{
				Type:             DropIndex,
				SchemaName:       schemaName,
				TableName:        tableName,
				Index:            &ic,
				NonTransactional: idx.Concurrently,
			})
		}
	}

	return changes
}

func indicesDiffer(a, b starlark.Index) bool {
	if a.Unique != b.Unique || a.NullsNotDistinct != b.NullsNotDistinct {
		return true
	}
	ma, mb := a.Method, b.Method
	if ma == "" {
		ma = "btree"
	}
	if mb == "" {
		mb = "btree"
	}
	if ma != mb || a.Where != b.Where {
		return true
	}
	if !reflect.DeepEqual(a.Columns, b.Columns) || !reflect.DeepEqual(a.Include, b.Include) {
		return true
	}
	return false
}

func diffViews(current, desired []starlark.View) []Change {
	var changes []Change
	curMap := make(map[string]starlark.View)
	for _, v := range current {
		curMap[objKey(v.Schema, v.Name)] = v
	}
	desMap := make(map[string]starlark.View)
	for _, v := range desired {
		desMap[objKey(v.Schema, v.Name)] = v
	}
	for _, v := range desired {
		vc := v
		cur, ok := curMap[objKey(v.Schema, v.Name)]
		if !ok || strings.TrimSpace(cur.Query) != strings.TrimSpace(v.Query) {
			changes = append(changes, Change{Type: CreateView, SchemaName: v.Schema, View: &vc})
		}
	}
	for _, v := range current {
		if _, ok := desMap[objKey(v.Schema, v.Name)]; !ok {
			vc := v
			changes = append(changes, Change{Type: DropView, SchemaName: v.Schema, View: &vc})
		}
	}
	return changes
}

func diffMaterializedViews(current, desired []starlark.MaterializedView) []Change {
	var changes []Change
	curMap := make(map[string]starlark.MaterializedView)
	for _, mv := range current {
		curMap[objKey(mv.Schema, mv.Name)] = mv
	}
	desMap := make(map[string]starlark.MaterializedView)
	for _, mv := range desired {
		desMap[objKey(mv.Schema, mv.Name)] = mv
	}
	for _, mv := range desired {
		mvc := mv
		cur, ok := curMap[objKey(mv.Schema, mv.Name)]
		if !ok {
			changes = append(changes, Change{Type: CreateMaterializedVw, SchemaName: mv.Schema, MaterializedView: &mvc})
			for i := range mv.Indices {
				idx := mv.Indices[i]
				changes = append(changes, Change{Type: AddIndex, SchemaName: mv.Schema, TableName: mv.Name, Index: &idx, NonTransactional: idx.Concurrently})
			}
		} else if strings.TrimSpace(cur.Query) != strings.TrimSpace(mv.Query) {
			changes = append(changes, Change{Type: DropMaterializedVw, SchemaName: mv.Schema, MaterializedView: &mvc})
			changes = append(changes, Change{Type: CreateMaterializedVw, SchemaName: mv.Schema, MaterializedView: &mvc})
			for i := range mv.Indices {
				idx := mv.Indices[i]
				changes = append(changes, Change{Type: AddIndex, SchemaName: mv.Schema, TableName: mv.Name, Index: &idx, NonTransactional: idx.Concurrently})
			}
		}
	}
	for _, mv := range current {
		if _, ok := desMap[objKey(mv.Schema, mv.Name)]; !ok {
			mvc := mv
			changes = append(changes, Change{Type: DropMaterializedVw, SchemaName: mv.Schema, MaterializedView: &mvc})
		}
	}
	return changes
}

func diffFunctions(current, desired []starlark.Function) []Change {
	var changes []Change
	curMap := make(map[string]starlark.Function)
	for _, f := range current {
		curMap[objKey(f.Schema, f.Name)] = f
	}
	desMap := make(map[string]starlark.Function)
	for _, f := range desired {
		desMap[objKey(f.Schema, f.Name)] = f
	}
	for _, f := range desired {
		fc := f
		cur, ok := curMap[objKey(f.Schema, f.Name)]
		if !ok || strings.TrimSpace(cur.Body) != strings.TrimSpace(f.Body) || cur.Returns != f.Returns || cur.Language != f.Language {
			changes = append(changes, Change{Type: CreateFunction, SchemaName: f.Schema, Function: &fc})
		}
	}
	for _, f := range current {
		if _, ok := desMap[objKey(f.Schema, f.Name)]; !ok {
			fc := f
			changes = append(changes, Change{Type: DropFunction, SchemaName: f.Schema, Function: &fc})
		}
	}
	return changes
}

func diffProcedures(current, desired []starlark.Procedure) []Change {
	var changes []Change
	curMap := make(map[string]starlark.Procedure)
	for _, p := range current {
		curMap[objKey(p.Schema, p.Name)] = p
	}
	desMap := make(map[string]starlark.Procedure)
	for _, p := range desired {
		desMap[objKey(p.Schema, p.Name)] = p
	}
	for _, p := range desired {
		pc := p
		cur, ok := curMap[objKey(p.Schema, p.Name)]
		if !ok || strings.TrimSpace(cur.Body) != strings.TrimSpace(p.Body) || cur.Language != p.Language {
			changes = append(changes, Change{Type: CreateProcedure, SchemaName: p.Schema, Procedure: &pc})
		}
	}
	for _, p := range current {
		if _, ok := desMap[objKey(p.Schema, p.Name)]; !ok {
			pc := p
			changes = append(changes, Change{Type: DropProcedure, SchemaName: p.Schema, Procedure: &pc})
		}
	}
	return changes
}

func diffTriggers(current, desired []starlark.Trigger) []Change {
	var changes []Change
	trigKey := func(t starlark.Trigger) string {
		return objKey(t.Schema, t.Table) + "." + t.Name
	}
	curMap := make(map[string]starlark.Trigger)
	for _, t := range current {
		curMap[trigKey(t)] = t
	}
	desMap := make(map[string]starlark.Trigger)
	for _, t := range desired {
		desMap[trigKey(t)] = t
	}
	for _, t := range desired {
		tc := t
		cur, ok := curMap[trigKey(t)]
		if !ok {
			changes = append(changes, Change{Type: CreateTrigger, SchemaName: t.Schema, Trigger: &tc})
		} else if cur.Timing != t.Timing || !reflect.DeepEqual(cur.Events, t.Events) || cur.ForEach != t.ForEach || cur.Function != t.Function {
			curCopy := cur
			changes = append(changes, Change{Type: DropTrigger, SchemaName: t.Schema, Trigger: &curCopy})
			changes = append(changes, Change{Type: CreateTrigger, SchemaName: t.Schema, Trigger: &tc})
		}
	}
	for _, t := range current {
		if _, ok := desMap[trigKey(t)]; !ok {
			tc := t
			changes = append(changes, Change{Type: DropTrigger, SchemaName: t.Schema, Trigger: &tc})
		}
	}
	return changes
}

func diffPolicies(current, desired []starlark.Policy) []Change {
	var changes []Change
	polKey := func(p starlark.Policy) string {
		return objKey(p.Schema, p.Table) + "." + p.Name
	}
	curMap := make(map[string]starlark.Policy)
	for _, p := range current {
		curMap[polKey(p)] = p
	}
	desMap := make(map[string]starlark.Policy)
	for _, p := range desired {
		desMap[polKey(p)] = p
	}
	for _, p := range desired {
		pc := p
		cur, ok := curMap[polKey(p)]
		if !ok {
			changes = append(changes, Change{Type: CreatePolicy, SchemaName: p.Schema, Policy: &pc})
		} else if cur.Command != p.Command || cur.Permissive != p.Permissive || cur.Using != p.Using || cur.WithCheck != p.WithCheck {
			curCopy := cur
			changes = append(changes, Change{Type: DropPolicy, SchemaName: p.Schema, Policy: &curCopy})
			changes = append(changes, Change{Type: CreatePolicy, SchemaName: p.Schema, Policy: &pc})
		}
	}
	for _, p := range current {
		if _, ok := desMap[polKey(p)]; !ok {
			pc := p
			changes = append(changes, Change{Type: DropPolicy, SchemaName: p.Schema, Policy: &pc})
		}
	}
	return changes
}
