// Package report renders inspection results for people and for programs.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/OFabiano1/pi/internal/checks"
	"github.com/OFabiano1/pi/internal/inspect"
)

// SchemaVersion changes only when the JSON report changes incompatibly.
const SchemaVersion = 1

// Report is the JSON contract. Adding fields is compatible; renaming or
// removing them requires a new SchemaVersion.
type Report struct {
	SchemaVersion int     `json:"schemaVersion"`
	Project       Project `json:"project"`
	Checks        []Check `json:"checks"`
	Summary       Summary `json:"summary"`
}

type Project struct {
	Name   string  `json:"name"`
	Path   string  `json:"path"`
	Stacks []Stack `json:"stacks"`
}

type Stack struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Manifests []string `json:"manifests"`
}

type Check struct {
	ID             string        `json:"id"`
	Title          string        `json:"title"`
	Status         checks.Status `json:"status"`
	Message        string        `json:"message"`
	Recommendation string        `json:"recommendation"`
}

type Summary struct {
	Passed   int `json:"passed"`
	Warnings int `json:"warnings"`
	Failed   int `json:"failed"`
}

// New builds the report for a project and its check results.
func New(p inspect.Project, results []checks.Result) Report {
	r := Report{
		SchemaVersion: SchemaVersion,
		Project:       Project{Name: p.Name, Path: p.Path, Stacks: []Stack{}},
		Checks:        []Check{},
	}
	for _, s := range p.Stacks {
		r.Project.Stacks = append(r.Project.Stacks, Stack(s))
	}
	for _, c := range results {
		r.Checks = append(r.Checks, Check(c))
		switch c.Status {
		case checks.Pass:
			r.Summary.Passed++
		case checks.Warn:
			r.Summary.Warnings++
		case checks.Fail:
			r.Summary.Failed++
		}
	}
	return r
}

// WriteJSON writes the report as indented JSON.
func (r Report) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}

var colors = map[checks.Status]string{
	checks.Pass: "\x1b[32m",
	checks.Warn: "\x1b[33m",
	checks.Fail: "\x1b[31m",
}

// WriteText writes the report for a terminal.
func (r Report) WriteText(w io.Writer, color bool) error {
	stacks := "no stack detected"
	if len(r.Project.Stacks) > 0 {
		var names []string
		for _, s := range r.Project.Stacks {
			names = append(names, s.Name)
		}
		stacks = strings.Join(names, " + ")
	}

	var b strings.Builder
	fmt.Fprintf(&b, "π project inspector\n%s / %s\n\n", printable(r.Project.Name), stacks)

	width := 0
	for _, c := range r.Checks {
		width = max(width, len(c.Title))
	}
	var fixes []string
	for _, c := range r.Checks {
		status := strings.ToUpper(string(c.Status))
		if color {
			status = colors[c.Status] + status + "\x1b[0m"
		}
		fmt.Fprintf(&b, "%s  %-*s  %s\n", status, width, c.Title, c.Message)
		if c.Recommendation != "" {
			fixes = append(fixes, c.Recommendation)
		}
	}

	fmt.Fprintf(&b, "\n%d passed", r.Summary.Passed)
	if n := r.Summary.Warnings; n == 1 {
		b.WriteString(" · 1 warning")
	} else if n > 1 {
		fmt.Fprintf(&b, " · %d warnings", n)
	}
	if n := r.Summary.Failed; n > 0 {
		fmt.Fprintf(&b, " · %d failed", n)
	}
	b.WriteString("\n")

	if len(fixes) > 0 {
		b.WriteString("\nTo fix:\n")
		for _, fix := range fixes {
			fmt.Fprintf(&b, "  - %s\n", fix)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// printable keeps a directory name from sending escape codes to the terminal.
func printable(s string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsPrint(c) {
			return c
		}
		return '?'
	}, s)
}
