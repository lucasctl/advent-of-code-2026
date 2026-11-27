package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"text/template"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

var templates = template.Must(template.ParseFS(templateFS, "templates/*.tmpl"))

// newDay writes days/dayNN/dayNN.go and dayNN_test.go under root from the
// embedded templates. It won't overwrite an existing file unless force is set,
// so it can never eat a solution by accident.
func newDay(root string, day int, force bool) error {
	if day < 1 || day > aoc.Days {
		return fmt.Errorf("day must be between 1 and %d, got %d", aoc.Days, day)
	}
	data := struct {
		Day, Year int
		Pad       string
	}{day, aoc.Year, fmt.Sprintf("%02d", day)}

	dir := filepath.Join(root, "days", "day"+data.Pad)
	files := map[string]string{
		"day.go.tmpl":      filepath.Join(dir, "day"+data.Pad+".go"),
		"day_test.go.tmpl": filepath.Join(dir, "day"+data.Pad+"_test.go"),
	}
	if !force {
		for _, dest := range files {
			if _, err := os.Stat(dest); err == nil {
				return fmt.Errorf("%s already exists, to overwrite it run: just new %d force", dest, day)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	for name, dest := range files {
		var buf bytes.Buffer
		if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
			return err
		}
		src, err := format.Source(buf.Bytes())
		if err != nil {
			return fmt.Errorf("formatting %s: %w", name, err)
		}
		if err := os.WriteFile(dest, src, 0o644); err != nil {
			return err
		}
	}
	return nil
}
