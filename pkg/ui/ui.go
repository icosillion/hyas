package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// ANSI escape codes for terminal styling.
const (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Dim     = "\033[2m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	Gray    = "\033[90m"
)

// IsTTY reports whether f is connected to an interactive terminal.
func IsTTY(f *os.File) bool {
	if f == nil {
		return false
	}
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

// ShouldUseColor reports whether ANSI color output should be enabled for f.
// It respects the --no-color flag, the NO_COLOR environment variable, and TERM=dumb.
func ShouldUseColor(f *os.File, noColorFlag bool) bool {
	if noColorFlag {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	return IsTTY(f)
}

// ShouldUseSpinner reports whether interactive spinners should be shown on f.
func ShouldUseSpinner(f *os.File) bool {
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	return IsTTY(f)
}

// Printer handles styled and plain CLI output depending on terminal capabilities.
type Printer struct {
	Out         io.Writer
	Err         io.Writer
	Color       bool
	Interactive bool
	ErrColor    bool
	ErrTTY      bool
}

// NewPrinter creates a Printer configured for stdout/stderr and the --no-color flag.
func NewPrinter(noColorFlag bool) *Printer {
	return &Printer{
		Out:         os.Stdout,
		Err:         os.Stderr,
		Color:       ShouldUseColor(os.Stdout, noColorFlag),
		Interactive: IsTTY(os.Stdout) && !strings.EqualFold(os.Getenv("TERM"), "dumb"),
		ErrColor:    ShouldUseColor(os.Stderr, noColorFlag),
		ErrTTY:      ShouldUseSpinner(os.Stderr),
	}
}

// Style wraps s in the given ANSI codes if Color is enabled.
func (p *Printer) Style(s string, codes ...string) string {
	if !p.Color || len(codes) == 0 {
		return s
	}
	return strings.Join(codes, "") + s + Reset
}

// StyleErr wraps s in the given ANSI codes if ErrColor is enabled.
func (p *Printer) StyleErr(s string, codes ...string) string {
	if !p.ErrColor || len(codes) == 0 {
		return s
	}
	return strings.Join(codes, "") + s + Reset
}

// Emoji returns emoji + " " when Interactive is true, or fallback otherwise.
func (p *Printer) Emoji(emoji, fallback string) string {
	if !p.Interactive {
		return fallback
	}
	return emoji + " "
}

// Success prints a green success message (with an emoji in interactive mode).
func (p *Printer) Success(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	prefix := p.Emoji("✅", "")
	fmt.Fprintf(p.Out, "%s%s\n", prefix, p.Style(msg, Green, Bold))
}

// Warning prints a yellow warning message (with an emoji in interactive mode).
func (p *Printer) Warning(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	prefix := p.Emoji("⚠️ ", "Warning: ")
	fmt.Fprintf(p.Out, "%s%s\n", prefix, p.Style(msg, Yellow))
}

// Info prints an informational message.
func (p *Printer) Info(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(p.Out, msg)
}

// Errorf prints a formatted error message to stderr without log timestamps.
func (p *Printer) Errorf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	prefix := "Error: "
	if p.ErrTTY {
		prefix = "❌ "
	}
	fmt.Fprintf(p.Err, "%s%s\n", p.StyleErr(prefix, Red, Bold), p.StyleErr(msg, Red))
}
