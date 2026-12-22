package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exec(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func readyProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"README.md": "# Hi\n", "LICENSE": "MIT\n", ".gitignore": "target/\n",
		"Cargo.toml": "[package]\n", ".git/HEAD": "ref: refs/heads/main\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestExitCodes(t *testing.T) {
	ready := readyProject(t)
	warned := readyProject(t)
	if err := os.Remove(filepath.Join(warned, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no arguments", nil, 0},
		{"help", []string{"--help"}, 0},
		{"check help", []string{"check", "--help"}, 0},
		{"version", []string{"--version"}, 0},
		{"ready project", []string{"check", ready}, 0},
		{"warnings only", []string{"check", warned}, 0},
		{"failed checks", []string{"check", t.TempDir()}, 1},
		{"failed checks as JSON", []string{"check", t.TempDir(), "--json"}, 1},
		{"unknown command", []string{"inspect"}, 2},
		{"unknown flag", []string{"check", "--yaml"}, 2},
		{"extra argument after version", []string{"--version", "x"}, 2},
		{"two paths", []string{"check", ready, warned}, 2},
		{"missing path", []string{"check", filepath.Join(ready, "nope")}, 2},
		{"path is a file", []string{"check", filepath.Join(ready, "LICENSE")}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := exec(tt.args...)
			if code != tt.want {
				t.Errorf("exit code = %d, want %d", code, tt.want)
			}
			if tt.want == 2 && (stdout != "" || !strings.HasPrefix(stderr, "pi: ")) {
				t.Errorf("errors belong on stderr only; stdout %q, stderr %q", stdout, stderr)
			}
			if tt.want != 2 && (stdout == "" || stderr != "") {
				t.Errorf("results belong on stdout only; stdout %q, stderr %q", stdout, stderr)
			}
		})
	}
}

func TestCheckDefaultsToCurrentDirectory(t *testing.T) {
	dir := readyProject(t)
	t.Chdir(dir)
	_, stdout, _ := exec("check")
	if !strings.Contains(stdout, filepath.Base(dir)+" / Rust") {
		t.Errorf("unexpected report:\n%s", stdout)
	}
}

func TestJSONFlagWorksBeforeAndAfterPath(t *testing.T) {
	dir := readyProject(t)
	for _, args := range [][]string{{"check", dir, "--json"}, {"check", "--json", dir}} {
		_, stdout, _ := exec(args...)
		var got struct{ SchemaVersion int }
		if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.SchemaVersion != 1 {
			t.Errorf("%v: schemaVersion %d, error %v", args, got.SchemaVersion, err)
		}
	}
}

func TestDoubleDashAllowsPathStartingWithDash(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("-odd", 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := exec("check", "--", "-odd"); code != 1 {
		t.Errorf("exit code = %d, want 1 (%s)", code, stderr)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestWriteFailureIsAnError(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"check", readyProject(t)}, brokenWriter{}, &stderr); code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}
