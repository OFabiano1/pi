// Package inspect reads a project directory and identifies its stacks.
//
// It only looks at file names. It never runs project code or writes files.
package inspect

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// Stack is a supported ecosystem found in a project.
type Stack struct {
	ID        string
	Name      string
	Manifests []string // manifest files found, most significant first
}

// Project is the root of an inspected directory.
type Project struct {
	Name   string
	Path   string   // absolute
	Files  []string // regular files in the root, sorted by name
	Stacks []Stack  // never nil
}

// known lists the supported stacks and the files that identify them.
var known = []Stack{
	{"node", "Node.js", []string{"package.json"}},
	{"rust", "Rust", []string{"Cargo.toml"}},
	{"gradle", "Gradle/Kotlin", []string{"build.gradle.kts", "build.gradle", "settings.gradle.kts", "settings.gradle"}},
	{"python", "Python", []string{"pyproject.toml", "setup.py", "setup.cfg", "requirements.txt", "Pipfile"}},
	{"go", "Go", []string{"go.mod", "go.work"}},
}

// Load reads the root of the project at dir.
func Load(dir string) (Project, error) {
	if dir == "" {
		return Project{}, errors.New("path is empty")
	}
	path, err := filepath.Abs(dir)
	if err != nil {
		return Project{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Project{}, err
	}
	if !info.IsDir() {
		return Project{}, fmt.Errorf("%s is not a directory", dir)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return Project{}, err
	}

	p := Project{Name: filepath.Base(path), Path: path, Stacks: []Stack{}}
	for _, entry := range entries {
		// Stat rather than entry.Info, so that a symlinked README counts.
		info, err := os.Stat(filepath.Join(path, entry.Name()))
		if err == nil && info.Mode().IsRegular() {
			p.Files = append(p.Files, entry.Name())
		}
	}
	for _, stack := range known {
		var found []string
		for _, name := range stack.Manifests {
			if slices.Contains(p.Files, name) {
				found = append(found, name)
			}
		}
		if len(found) > 0 {
			p.Stacks = append(p.Stacks, Stack{stack.ID, stack.Name, found})
		}
	}
	return p, nil
}
