package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/icosillion/hyas/pkg/database"
	"github.com/icosillion/hyas/pkg/diff"
	"github.com/icosillion/hyas/pkg/starlark"
	"github.com/icosillion/hyas/pkg/ui"
)

// ExitError signals that the command should exit with a specific non-zero status code.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("exit status %d", e.Code)
}

func (e *ExitError) Unwrap() error {
	return e.Err
}

func loadDesiredState(p *ui.Printer, dir string) (*starlark.Config, int, error) {
	pattern := filepath.Join(dir, "*.star")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find migrations: %w", err)
	}
	if len(matches) == 0 {
		return nil, 0, nil
	}

	spin := ui.NewSpinner(p)
	spin.Start(fmt.Sprintf("Loading %d migration file(s)...", len(matches)))
	desired, err := starlark.NewLoader().Load(matches...)
	spin.Stop()
	if err != nil {
		return nil, len(matches), fmt.Errorf("failed to load desired state: %w", err)
	}
	return desired, len(matches), nil
}

func resolveDSN() string {
	if DSN != "" {
		return DSN
	}
	return os.Getenv("HYAS_DSN")
}

func fetchCurrentSchema(ctx context.Context, p *ui.Printer, dsn string) (*database.Database, *starlark.Config, error) {
	spin := ui.NewSpinner(p)
	spin.Start("Connecting to database...")
	db, err := database.NewDatabase(ctx, dsn)
	if err != nil {
		spin.Stop()
		return nil, nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	spin.Update("Inspecting current database schema...")
	current, err := db.GetCurrentSchema(ctx)
	spin.Stop()
	if err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("failed to fetch current schema: %w", err)
	}

	return db, current, nil
}

func printChanges(p *ui.Printer, changes []diff.Change) {
	for _, c := range changes {
		var symbol, color string
		switch c.Action() {
		case diff.ActionCreate:
			symbol, color = "+", ui.Green
		case diff.ActionAlter:
			symbol, color = "~", ui.Yellow
		case diff.ActionDrop:
			symbol, color = "-", ui.Red
		}
		fmt.Fprintf(p.Out, "  %s %s\n", p.Style(symbol, color, ui.Bold), p.Style(c.String(), color))
	}
}

func printSummary(p *ui.Printer, changes []diff.Change) {
	s := diff.Summarize(changes)
	var parts []string
	if s.Create > 0 {
		parts = append(parts, p.Style(fmt.Sprintf("+%d to create", s.Create), ui.Green, ui.Bold))
	}
	if s.Alter > 0 {
		parts = append(parts, p.Style(fmt.Sprintf("~%d to alter", s.Alter), ui.Yellow, ui.Bold))
	}
	if s.Drop > 0 {
		parts = append(parts, p.Style(fmt.Sprintf("-%d to drop", s.Drop), ui.Red, ui.Bold))
	}
	if len(parts) == 0 {
		return
	}
	fmt.Fprintf(p.Out, "\n%s %s\n", p.Style("Summary:", ui.Bold), strings.Join(parts, ", "))
}
