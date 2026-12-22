package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OFabiano1/pi/internal/inspect"
)

// run writes files (a trailing slash makes a directory) into a new directory
// and returns the results of checking it, keyed by ID.
func run(t *testing.T, files map[string]string) map[string]Result {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return runDir(t, dir)
}

func runDir(t *testing.T, dir string) map[string]Result {
	t.Helper()
	p, err := inspect.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Result{}
	for _, r := range Run(p) {
		byID[r.ID] = r
	}
	return byID
}

func TestRunReportsStableIDsInOrder(t *testing.T) {
	p, err := inspect.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range Run(p) {
		ids = append(ids, r.ID)
		if r.Title == "" || r.Message == "" {
			t.Errorf("%s: missing title or message: %+v", r.ID, r)
		}
		if r.Status != Pass && r.Recommendation == "" {
			t.Errorf("%s: %s without a recommendation", r.ID, r.Status)
		}
	}
	if got, want := strings.Join(ids, " "), "readme license gitignore manifest git"; got != want {
		t.Errorf("IDs = %q, want %q", got, want)
	}
}

func TestCheckStatuses(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		id    string
		want  Status
	}{
		{"readme present", map[string]string{"README.md": "# Hi"}, "readme", Pass},
		{"readme in another case and format", map[string]string{"Readme.rst": "Hi"}, "readme", Pass},
		{"readme without extension", map[string]string{"README": "Hi"}, "readme", Pass},
		{"readme missing", nil, "readme", Fail},
		{"readme blank", map[string]string{"README.md": " \n\t"}, "readme", Warn},
		{"blank readme next to a real one", map[string]string{"README": "", "README.md": "Hi"}, "readme", Pass},
		{"readme is code", map[string]string{"readme.go": "package x"}, "readme", Fail},
		{"readme is a directory", map[string]string{"README.md/": ""}, "readme", Fail},

		{"license present", map[string]string{"LICENSE": "MIT"}, "license", Pass},
		{"license british spelling", map[string]string{"LICENCE.txt": "MIT"}, "license", Pass},
		{"license dual", map[string]string{"LICENSE-MIT": "MIT"}, "license", Pass},
		{"license dual with version", map[string]string{"LICENSE-APACHE-2.0": "Apache"}, "license", Pass},
		{"license copying", map[string]string{"COPYING": "GPL"}, "license", Pass},
		{"license missing", nil, "license", Fail},
		{"license blank", map[string]string{"LICENSE": ""}, "license", Warn},
		{"license is code", map[string]string{"license.js": "x", "license-checker.js": "x"}, "license", Fail},

		{"gitignore present", map[string]string{".gitignore": "dist/\n"}, "gitignore", Pass},
		{"gitignore missing", nil, "gitignore", Warn},
		{"gitignore only comments", map[string]string{".gitignore": "# nothing\r\n\r\n"}, "gitignore", Warn},

		{"manifest present", map[string]string{"package.json": "{}"}, "manifest", Pass},
		{"manifest missing", nil, "manifest", Warn},
		{"manifest blank", map[string]string{"Cargo.toml": "\n"}, "manifest", Fail},
		{"one of two manifests blank", map[string]string{"package.json": "{}", "Cargo.toml": ""}, "manifest", Fail},
		{"go workspace without a root module", map[string]string{"go.work": "go 1.24"}, "manifest", Pass},
		// An empty settings.gradle beside a build file is valid Gradle.
		{"blank secondary manifest", map[string]string{"build.gradle": "x", "settings.gradle": ""}, "manifest", Pass},

		{"git repository", map[string]string{".git/HEAD": "ref: refs/heads/main\n"}, "git", Pass},
		{"git worktree", map[string]string{".git": "gitdir: /elsewhere\n"}, "git", Pass},
		{"git missing", nil, "git", Warn},
		{"git directory without HEAD", map[string]string{".git/": ""}, "git", Warn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := run(t, tt.files)[tt.id]; got.Status != tt.want {
				t.Errorf("status = %q, want %q (%s)", got.Status, tt.want, got.Message)
			}
		})
	}
}

func TestGitFindsRepositoryInParentDirectory(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "packages", "app")
	for _, dir := range []string{sub, filepath.Join(root, ".git")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runDir(t, sub)["git"]; got.Status != Pass {
		t.Errorf("status = %q, want pass (%s)", got.Status, got.Message)
	}
}

func TestGitignoreRecommendationNamesStackOutput(t *testing.T) {
	got := run(t, map[string]string{"package.json": "{}", "Cargo.toml": "x", "go.mod": "x"})["gitignore"].Recommendation
	for _, want := range []string{"node_modules/", "target/", "compiled binaries"} {
		if !strings.Contains(got, want) {
			t.Errorf("recommendation %q does not mention %s", got, want)
		}
	}
}
