// Package checks evaluates whether a project has what it needs to ship.
package checks

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/OFabiano1/pi/internal/inspect"
)

// Status is the outcome of a check.
type Status string

const (
	Pass Status = "pass"
	Warn Status = "warn" // worth fixing, does not block shipping
	Fail Status = "fail" // fix before sharing or releasing
)

// Result is the outcome of one check. IDs are part of the JSON contract.
type Result struct {
	ID             string
	Title          string
	Status         Status
	Message        string
	Recommendation string // empty when the check passes
}

// Run performs every check, always in the same order.
func Run(p inspect.Project) []Result {
	return []Result{readme(p), license(p), gitignore(p), manifest(p), git(p)}
}

var (
	readmeName  = regexp.MustCompile(`(?i)^readme(\.(md|markdown|rst|adoc|org|txt))?$`)
	licenseName = regexp.MustCompile(`(?i)^(license|licence|copying|unlicense)(-[a-z0-9-]+(\.[0-9]+)*)?(\.(md|rst|txt))?$`)
)

func readme(p inspect.Project) Result {
	return document(p, readmeName, Result{ID: "readme", Title: "README"},
		"Add a README.md that says what the project does and how to run it.")
}

func license(p inspect.Project) Result {
	return document(p, licenseName, Result{ID: "license", Title: "License"},
		"Add a LICENSE file so others know how they may use the code.")
}

// document fails if no file matches name, and warns if every match is blank.
func document(p inspect.Project, name *regexp.Regexp, r Result, recommendation string) Result {
	blank := ""
	for _, file := range p.Files {
		if !name.MatchString(file) {
			continue
		}
		if hasContent(p, file) {
			r.Status, r.Message = Pass, file
			return r
		}
		blank = file
	}
	if blank != "" {
		r.Status, r.Message = Warn, blank+" is empty or unreadable"
		r.Recommendation = "Write the content of " + blank + "."
		return r
	}
	r.Status, r.Message, r.Recommendation = Fail, "not found", recommendation
	return r
}

// buildOutput lists what each stack generates and Git should ignore.
var buildOutput = map[string]string{
	"node":   "node_modules/",
	"rust":   "target/",
	"gradle": "build/ and .gradle/",
	"python": "__pycache__/ and .venv/",
	"go":     "compiled binaries",
}

func gitignore(p inspect.Project) Result {
	r := Result{ID: "gitignore", Title: "Ignore rules"}
	if hasLine(filepath.Join(p.Path, ".gitignore"), func(line string) bool {
		return line != "" && !strings.HasPrefix(line, "#")
	}) {
		r.Status, r.Message = Pass, ".gitignore"
		return r
	}

	r.Status, r.Message = Warn, "no .gitignore rules found"
	var output []string
	for _, stack := range p.Stacks {
		output = append(output, buildOutput[stack.ID])
	}
	if len(output) == 0 {
		r.Recommendation = "Add a .gitignore that covers build output and local files."
	} else {
		r.Recommendation = "Add a .gitignore that covers " + strings.Join(output, ", ") + "."
	}
	return r
}

func manifest(p inspect.Project) Result {
	r := Result{ID: "manifest", Title: "Build manifest"}
	if len(p.Stacks) == 0 {
		r.Status, r.Message = Warn, "no supported manifest found"
		r.Recommendation = "Add the manifest for your stack, or run pi from the directory that holds it."
		return r
	}
	var found []string
	for _, stack := range p.Stacks {
		usable := ""
		for _, file := range stack.Manifests {
			if hasContent(p, file) {
				usable = file
				break
			}
		}
		if usable == "" {
			file := stack.Manifests[0]
			r.Status, r.Message = Fail, file+" is empty or unreadable"
			r.Recommendation = "Restore the content of " + file + "."
			return r
		}
		found = append(found, usable)
	}
	r.Status, r.Message = Pass, strings.Join(found, ", ")
	return r
}

// git looks for the nearest .git, going up so that packages inside a
// repository count as versioned.
func git(p inspect.Project) Result {
	r := Result{ID: "git", Title: "Git repository"}
	for dir := p.Path; ; dir = filepath.Dir(dir) {
		path := filepath.Join(dir, ".git")
		if info, err := os.Stat(path); err == nil {
			if !validGit(path, info) {
				r.Status, r.Message = Warn, "Git metadata is incomplete"
				r.Recommendation = "Run git status to find out what is wrong with the repository."
				return r
			}
			r.Status, r.Message = Pass, "found"
			if dir != p.Path {
				r.Message = "found in a parent directory"
			}
			return r
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	r.Status, r.Message = Warn, "not found"
	r.Recommendation = "Run git init to start tracking the project."
	return r
}

// validGit accepts a .git directory with a HEAD, or the .git file that
// worktrees and submodules use.
func validGit(path string, info os.FileInfo) bool {
	if info.IsDir() {
		_, err := os.Stat(filepath.Join(path, "HEAD"))
		return err == nil
	}
	return hasLine(path, func(line string) bool { return strings.HasPrefix(line, "gitdir:") })
}

func hasContent(p inspect.Project, file string) bool {
	return hasLine(filepath.Join(p.Path, file), func(line string) bool { return line != "" })
}

// hasLine reports whether a trimmed line of a regular file satisfies match.
// It stops at the first match, so large files are not read whole.
func hasLine(path string, match func(string) bool) bool {
	// Opening a named pipe would block, so check the type first.
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadString('\n')
		if match(strings.TrimSpace(line)) {
			return true
		}
		if err != nil {
			return false
		}
	}
}
