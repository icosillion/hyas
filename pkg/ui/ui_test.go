package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestShouldUseColorRespectsEnvAndFlags(t *testing.T) {
	// Non-TTY file (pipe) should always be false
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	if ShouldUseColor(w, false) {
		t.Fatal("expected ShouldUseColor to be false for pipe")
	}
	if ShouldUseColor(nil, false) {
		t.Fatal("expected ShouldUseColor to be false for nil file")
	}
	if ShouldUseColor(os.Stdout, true) {
		t.Fatal("expected ShouldUseColor to be false when noColorFlag is true")
	}

	t.Setenv("NO_COLOR", "1")
	if ShouldUseColor(os.Stdout, false) {
		t.Fatal("expected ShouldUseColor to be false when NO_COLOR is set")
	}

	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if ShouldUseColor(os.Stdout, false) {
		t.Fatal("expected ShouldUseColor to be false when TERM=dumb")
	}
}

func TestHighlightSQL(t *testing.T) {
	raw := "CREATE TABLE \"users\" (id INT DEFAULT 1, bio TEXT DEFAULT 'it''s ok'); -- comment\nCREATE FUNCTION f() RETURNS void LANGUAGE plpgsql AS $hyas$\nBEGIN\nEND;\n$hyas$;"

	if got := HighlightSQL(raw, false); got != raw {
		t.Fatalf("expected HighlightSQL(enabled=false) to return input unchanged")
	}

	highlighted := HighlightSQL(raw, true)
	if !strings.Contains(highlighted, Cyan+"CREATE"+Reset) {
		t.Errorf("expected CREATE keyword to be highlighted, got:\n%s", highlighted)
	}
	if !strings.Contains(highlighted, Yellow+"\"users\""+Reset) {
		t.Errorf("expected quoted identifier to be highlighted, got:\n%s", highlighted)
	}
	if !strings.Contains(highlighted, Green+"'it''s ok'"+Reset) {
		t.Errorf("expected single-quoted string to be highlighted, got:\n%s", highlighted)
	}
	if !strings.Contains(highlighted, Gray+"-- comment"+Reset) {
		t.Errorf("expected comment to be highlighted, got:\n%s", highlighted)
	}
	if !strings.Contains(highlighted, Magenta+"1"+Reset) {
		t.Errorf("expected numeric literal to be highlighted, got:\n%s", highlighted)
	}
	if !strings.Contains(highlighted, Green+"$hyas$\nBEGIN\nEND;\n$hyas$"+Reset) {
		t.Errorf("expected dollar-quoted block to be highlighted, got:\n%s", highlighted)
	}
}

func TestPromptConfirm(t *testing.T) {
	cases := []struct {
		name           string
		input          string
		requireYesWord bool
		want           bool
	}{
		{"y_normal", "y\n", false, true},
		{"yes_normal", "YES\n", false, true},
		{"n_normal", "n\n", false, false},
		{"empty_normal", "\n", false, false},
		{"y_destructive_rejected", "y\n", true, false},
		{"yes_destructive_accepted", " yes \n", true, true},
		{"eof", "", false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			got, err := PromptConfirm(strings.NewReader(tc.input), &out, "Confirm? ", tc.requireYesWord)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			if out.String() != "Confirm? " {
				t.Fatalf("unexpected prompt output %q", out.String())
			}
		})
	}
}

func TestSpinnerDisabledNoOp(t *testing.T) {
	var errBuf bytes.Buffer
	p := &Printer{Err: &errBuf, ErrTTY: false, ErrColor: false}
	spin := NewSpinner(p)
	spin.Start("Working...")
	spin.Update("Still working...")
	spin.Stop()
	if errBuf.Len() != 0 {
		t.Fatalf("expected no output when spinner disabled, got %q", errBuf.String())
	}
}
