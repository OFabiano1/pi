package report

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OFabiano1/pi/internal/checks"
	"github.com/OFabiano1/pi/internal/inspect"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

func problems() Report {
	return New(
		inspect.Project{
			Name: "comet", Path: "/projects/comet",
			Stacks: []inspect.Stack{
				{ID: "node", Name: "Node.js", Manifests: []string{"package.json"}},
				{ID: "rust", Name: "Rust", Manifests: []string{"Cargo.toml"}},
			},
		},
		[]checks.Result{
			{ID: "readme", Title: "README", Status: checks.Pass, Message: "README.md"},
			{ID: "license", Title: "License", Status: checks.Fail, Message: "not found", Recommendation: "Add a LICENSE <file>."},
			{ID: "gitignore", Title: "Ignore rules", Status: checks.Warn, Message: "no rules", Recommendation: "Add a .gitignore."},
		},
	)
}

func clean() Report {
	return New(
		inspect.Project{Name: "notes", Path: "/projects/notes", Stacks: []inspect.Stack{}},
		[]checks.Result{{ID: "readme", Title: "README", Status: checks.Pass, Message: "README.md"}},
	)
}

func TestText(t *testing.T) {
	for name, r := range map[string]Report{"problems.txt": problems(), "clean.txt": clean()} {
		var out bytes.Buffer
		if err := r.WriteText(&out, false); err != nil {
			t.Fatal(err)
		}
		golden(t, name, out.Bytes())
	}
}

func TestJSON(t *testing.T) {
	for name, r := range map[string]Report{"problems.json": problems(), "clean.json": clean()} {
		var out bytes.Buffer
		if err := r.WriteJSON(&out); err != nil {
			t.Fatal(err)
		}
		golden(t, name, out.Bytes())
	}
}

func TestTextColorOnlyWhenAsked(t *testing.T) {
	var plain, color bytes.Buffer
	problems().WriteText(&plain, false)
	problems().WriteText(&color, true)
	if strings.Contains(plain.String(), "\x1b") {
		t.Error("plain output contains escape codes")
	}
	if !strings.Contains(color.String(), "\x1b[31mFAIL\x1b[0m") {
		t.Errorf("color output does not highlight FAIL:\n%q", color.String())
	}
}

func TestTextNeutralizesControlCharactersInNames(t *testing.T) {
	r := clean()
	r.Project.Name = "evil\x1b[2J\nPASS"
	var out bytes.Buffer
	r.WriteText(&out, false)
	if !strings.Contains(out.String(), "evil?[2J?PASS") {
		t.Errorf("control characters reached the terminal: %q", out.String())
	}
}
