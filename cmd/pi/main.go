// Command pi inspects a software project and reports what is missing before
// it is ready to ship.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/OFabiano1/pi/internal/checks"
	"github.com/OFabiano1/pi/internal/inspect"
	"github.com/OFabiano1/pi/internal/report"
)

// Exit codes are documented in the README and are part of the interface.
const (
	exitOK     = 0 // no check failed; there may be warnings
	exitFailed = 1 // at least one check failed
	exitError  = 2 // the inspection could not run
)

const usage = `pi - project inspector

Usage:
  pi check [path] [--json]

Inspects the project at path (default: current directory) and reports what is
missing before it is ready to ship. Read-only and offline.

Options:
  --json         Print the report as JSON
  -h, --help     Show this help
  -v, --version  Show the version

Exit codes:
  0  No check failed (warnings are allowed)
  1  At least one check failed
  2  The inspection could not run
`

// version is set by scripts/build.sh for release binaries.
var version string

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	code, err := dispatch(args, stdout)
	if err != nil {
		fmt.Fprintf(stderr, "pi: %v\n", err)
		return exitError
	}
	return code
}

func dispatch(args []string, stdout io.Writer) (int, error) {
	if len(args) == 0 {
		return printText(stdout, usage)
	}
	switch args[0] {
	case "check":
		return check(args[1:], stdout)
	case "-h", "--help", "help":
		if len(args) == 1 {
			return printText(stdout, usage)
		}
	case "-v", "--version", "version":
		if len(args) == 1 {
			return printText(stdout, "pi "+currentVersion()+"\n")
		}
	default:
		return 0, fmt.Errorf("unknown command %q; run pi --help", args[0])
	}
	return 0, fmt.Errorf("%s takes no arguments", args[0])
}

// check parses by hand because package flag stops at the first path, and
// "pi check . --json" must work.
func check(args []string, stdout io.Writer) (int, error) {
	var paths []string
	asJSON := false
	for i, arg := range args {
		if arg == "--" {
			paths = append(paths, args[i+1:]...)
			break
		}
		switch {
		case arg == "--json":
			asJSON = true
		case arg == "-h" || arg == "--help":
			return printText(stdout, usage)
		case strings.HasPrefix(arg, "-"):
			return 0, fmt.Errorf("unknown option %q; run pi --help", arg)
		default:
			paths = append(paths, arg)
		}
	}
	if len(paths) > 1 {
		return 0, errors.New("check takes a single path")
	}
	path := "."
	if len(paths) == 1 {
		path = paths[0]
	}

	project, err := inspect.Load(path)
	if err != nil {
		return 0, err
	}
	r := report.New(project, checks.Run(project))
	if asJSON {
		err = r.WriteJSON(stdout)
	} else {
		err = r.WriteText(stdout, useColor(stdout))
	}
	if err != nil {
		return 0, err
	}
	if r.Summary.Failed > 0 {
		return exitFailed, nil
	}
	return exitOK, nil
}

func printText(w io.Writer, text string) (int, error) {
	_, err := io.WriteString(w, text)
	return exitOK, err
}

// useColor reports whether w is a terminal that shows ANSI colors and the
// user has not opted out (https://no-color.org).
func useColor(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	// The legacy Windows console prints escape codes literally.
	if runtime.GOOS == "windows" && os.Getenv("WT_SESSION") == "" && os.Getenv("TERM") == "" {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func currentVersion() string {
	if version != "" {
		return version
	}
	// Set when installed with "go install ...@version".
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
