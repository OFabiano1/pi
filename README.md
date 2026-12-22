# pi.

*Know your project. Ship with confidence.*

pi is a small, local-first command-line inspector for software repositories. It
identifies your project's stack, checks that the essential files are there, and
tells you what to fix before you share or release it.

No account. No cloud. No project code executed.

```
$ pi check testdata/rust
π project inspector
rust / Rust

FAIL  README          not found
FAIL  License         not found
WARN  Ignore rules    no .gitignore rules found
PASS  Build manifest  Cargo.toml
PASS  Git repository  found in a parent directory

2 passed · 1 warning · 2 failed

To fix:
  - Add a README.md that says what the project does and how to run it.
  - Add a LICENSE file so others know how they may use the code.
  - Add a .gitignore that covers target/.
```

## Install

With Go 1.24 or later:

```bash
go install github.com/OFabiano1/pi/cmd/pi@latest
```

Or build it from a clone:

```bash
go build ./cmd/pi
```

Tagged versions also ship as standalone binaries for Linux, macOS and Windows on
the [releases page](https://github.com/OFabiano1/pi/releases).

## Usage

```
pi check                 inspect the current directory
pi check ./my-project    inspect another directory
pi check . --json        print the report as JSON
pi --help
pi --version
```

Color is used only in a terminal. Set `NO_COLOR=1` to turn it off.

## What it checks

| ID | Passes when | Otherwise |
| --- | --- | --- |
| `readme` | There is a README with content | Fails if missing, warns if empty |
| `license` | There is a LICENSE, LICENCE, COPYING or UNLICENSE with content | Fails if missing, warns if empty |
| `gitignore` | `.gitignore` has at least one rule | Warns |
| `manifest` | Every detected stack has a manifest with content | Fails if empty, warns if no stack is detected |
| `git` | The directory is inside a Git repository | Warns |

pi looks at the root of the directory you give it. For a package in a monorepo,
point pi at that package.

### Supported stacks

| Stack | Detected by |
| --- | --- |
| Node.js | `package.json` |
| Rust | `Cargo.toml` |
| Gradle/Kotlin | `build.gradle(.kts)`, `settings.gradle(.kts)` |
| Python | `pyproject.toml`, `setup.py`, `setup.cfg`, `requirements.txt`, `Pipfile` |
| Go | `go.mod`, `go.work` |

A project can have more than one. Other projects still get the remaining checks.

## Automation

| Exit code | Meaning |
| --- | --- |
| `0` | No check failed. There may be warnings. |
| `1` | At least one check failed. |
| `2` | The inspection could not run: bad arguments or an unreadable path. |

`--json` prints one object:

```json
{
  "schemaVersion": 1,
  "project": {
    "name": "comet",
    "path": "/projects/comet",
    "stacks": [{ "id": "rust", "name": "Rust", "manifests": ["Cargo.toml"] }]
  },
  "checks": [
    {
      "id": "license",
      "title": "License",
      "status": "fail",
      "message": "not found",
      "recommendation": "Add a LICENSE file so others know how they may use the code."
    }
  ],
  "summary": { "passed": 0, "warnings": 0, "failed": 1 }
}
```

`status` is `pass`, `warn` or `fail`. Check IDs, stack IDs and field names stay
the same within a `schemaVersion`. Titles, messages and recommendations are for
people and may change. `path` is an absolute path on your machine, so look
before posting a report in public.

## Scope

pi reads files and prints a report. It does not change your project, run its
code, use the network or scan for vulnerabilities.

## Development

```bash
go test ./...
```

pi uses only the Go standard library. After an intended change to the report
format, refresh the snapshots with `go test ./internal/report -update`.

To prepare a release, push a tag such as `v0.1.0`. GitHub Actions builds the
binaries and opens a draft release for review.

## License

[MIT](LICENSE)
