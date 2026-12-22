package inspect

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadDetectsStacksFromFixtures(t *testing.T) {
	tests := map[string][]Stack{
		"node":    {{ID: "node", Name: "Node.js", Manifests: []string{"package.json"}}},
		"rust":    {{ID: "rust", Name: "Rust", Manifests: []string{"Cargo.toml"}}},
		"gradle":  {{ID: "gradle", Name: "Gradle/Kotlin", Manifests: []string{"build.gradle.kts", "settings.gradle.kts"}}},
		"python":  {{ID: "python", Name: "Python", Manifests: []string{"pyproject.toml"}}},
		"go":      {{ID: "go", Name: "Go", Manifests: []string{"go.mod"}}},
		"generic": {},
		"mixed": {
			{ID: "node", Name: "Node.js", Manifests: []string{"package.json"}},
			{ID: "rust", Name: "Rust", Manifests: []string{"Cargo.toml"}},
		},
	}
	for fixture, want := range tests {
		t.Run(fixture, func(t *testing.T) {
			p, err := Load(filepath.Join("..", "..", "testdata", fixture))
			if err != nil {
				t.Fatal(err)
			}
			if p.Name != fixture {
				t.Errorf("Name = %q, want %q", p.Name, fixture)
			}
			if !filepath.IsAbs(p.Path) {
				t.Errorf("Path = %q, want an absolute path", p.Path)
			}
			if !reflect.DeepEqual(p.Stacks, want) {
				t.Errorf("Stacks = %+v, want %+v", p.Stacks, want)
			}
		})
	}
}

func TestLoadIgnoresDirectoryNamedLikeManifest(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "package.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Stacks) != 0 {
		t.Errorf("Stacks = %+v, want none", p.Stacks)
	}
}

func TestLoadRejectsInvalidPaths(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"missing": filepath.Join(t.TempDir(), "nope"),
		"file":    file,
		"empty":   "",
	} {
		if _, err := Load(path); err == nil {
			t.Errorf("%s: Load(%q) succeeded, want an error", name, path)
		}
	}
}
