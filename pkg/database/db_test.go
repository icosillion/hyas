package database

import (
	"context"
	"reflect"
	"testing"

	"github.com/icosillion/hyas/pkg/starlark"
)

func TestFirstLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "whitespace only", in: "   \n\t  ", want: ""},
		{name: "single line", in: "  CREATE TABLE foo (id int);  ", want: "CREATE TABLE foo (id int);"},
		{name: "multi line", in: "\n  CREATE TABLE foo (\n  id int\n);", want: "CREATE TABLE foo ("},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := firstLine(tt.in); got != tt.want {
				t.Errorf("firstLine(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestDecodeFKAction(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"a", "NO ACTION"},
		{"r", "RESTRICT"},
		{"c", "CASCADE"},
		{"n", "SET NULL"},
		{"d", "SET DEFAULT"},
		{"x", "x"},
		{"", ""},
	}

	for _, tt := range tests {
		if got := decodeFKAction(tt.code); got != tt.want {
			t.Errorf("decodeFKAction(%q) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestDecodeFKMatch(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"f", "FULL"},
		{"p", "PARTIAL"},
		{"s", ""},
		{"x", "x"},
	}

	for _, tt := range tests {
		if got := decodeFKMatch(tt.code); got != tt.want {
			t.Errorf("decodeFKMatch(%q) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestParseIntrospectedArgs(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []starlark.FunctionArg
	}{
		{name: "empty", in: "", want: nil},
		{name: "whitespace", in: "   ", want: nil},
		{
			name: "unnamed single arg",
			in:   "integer",
			want: []starlark.FunctionArg{{Type: "integer"}},
		},
		{
			name: "named args with multi-word type",
			in:   "user_id uuid, created_at timestamp with time zone",
			want: []starlark.FunctionArg{
				{Name: "user_id", Type: "uuid"},
				{Name: "created_at", Type: "timestamp with time zone"},
			},
		},
		{
			name: "trailing comma ignored",
			in:   "a text, ",
			want: []starlark.FunctionArg{{Name: "a", Type: "text"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseIntrospectedArgs(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseIntrospectedArgs(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestDecodeVolatility(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"i", "IMMUTABLE"},
		{"s", "STABLE"},
		{"v", "VOLATILE"},
		{"?", ""},
	}
	for _, tt := range tests {
		if got := decodeVolatility(tt.code); got != tt.want {
			t.Errorf("decodeVolatility(%q) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestDecodeParallel(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{"u", "UNSAFE"},
		{"r", "RESTRICTED"},
		{"s", "SAFE"},
		{"?", ""},
	}
	for _, tt := range tests {
		if got := decodeParallel(tt.code); got != tt.want {
			t.Errorf("decodeParallel(%q) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestNewDatabaseEmptyAndInvalidDSN(t *testing.T) {
	ctx := context.Background()

	db, err := NewDatabase(ctx, "")
	if err != nil {
		t.Fatalf("NewDatabase(ctx, \"\") unexpected error: %v", err)
	}
	if db.pool != nil {
		t.Fatal("expected nil pool for empty DSN")
	}

	if _, err := NewDatabase(ctx, "://invalid-dsn"); err == nil {
		t.Fatal("expected error for invalid DSN")
	}
}
