package diff

import "testing"

func TestChangeActionAndSummarize(t *testing.T) {
	changes := []Change{
		{Type: CreateTable, TableName: "users"},
		{Type: AddColumn, TableName: "users"},
		{Type: AlterColumn, TableName: "users"},
		{Type: RenameTable, TableName: "accounts"},
		{Type: DropColumn, TableName: "users"},
		{Type: DropTable, TableName: "legacy"},
	}

	if changes[0].IsDestructive() {
		t.Fatal("CreateTable should not be destructive")
	}
	if changes[2].IsDestructive() {
		t.Fatal("AlterColumn should not be destructive")
	}
	if !changes[4].IsDestructive() || !changes[5].IsDestructive() {
		t.Fatal("DropColumn and DropTable should be destructive")
	}

	s := Summarize(changes)
	if s.Create != 2 || s.Alter != 2 || s.Drop != 2 {
		t.Fatalf("unexpected summary: %+v", s)
	}
}
