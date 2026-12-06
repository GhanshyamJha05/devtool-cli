# devtool-cli

[![CI](https://github.com/GhanshyamJha05/devtool-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/GhanshyamJha05/devtool-cli/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)](https://go.dev/)

A fast, modular developer multi-tool CLI built in Go with [Cobra](https://github.com/spf13/cobra), [Viper](https://github.com/spf13/viper), and [Pterm](https://github.com/pterm/pterm). It automates everyday developer workflows—making HTTP requests, serving static files safely, organizing messy directories with rollback/undo, formatting JSON, inspecting JWTs, converting Unix timestamps, hashing, encoding, and generating UUIDs—in a single cross-platform binary.

---

## Table of Contents

- [Highlights](#highlights)
- [Installation](#installation)
- [Global Flags](#global-flags)
- [Command Reference](#command-reference)
  - [Network & API Tools (`get`, `serve`)](#network--api-tools)
  - [File Organization (`clean`, `undo`)](#file-organization)
  - [JSON & Data Utilities (`format`, `jwt`, `time`, `hash`, `base64`, `uuid`)](#json--data-utilities)
  - [CLI Management (`completion`, `version`, `update`)](#cli-management)
- [Configuration](#configuration)
- [Shell Completion](#shell-completion)
- [Security Notes](#security-notes)
- [Project Structure](#project-structure)
- [Development & Testing](#development--testing)
- [Contributing](#contributing)

---

## Highlights

- **Streaming HTTP Client (`get`)**: Supports custom methods, headers, request bodies, `--max-body` stdout limits, and streaming downloads to disk with a live progress bar.
- **Safe Static Server (`serve`)**: Binds to `127.0.0.1` by default to prevent accidental LAN/WAN exposure, with opt-in `--bind 0.0.0.0`.
- **Concurrent File Organizer (`clean` / `undo`)**: Sorts files into categorized folders using a worker pool, performs best-effort rollback on partial errors, and supports idempotent `undo` via `.devtool-undo.json`.
- **Safe In-Place JSON Formatting (`format`)**: Validates JSON before writing and uses atomic temp-file replacement with proper handle cleanup on Windows and Unix.
- **Offline Developer Utilities**: Local JWT inspection, multi-unit Unix timestamp conversion, SHA-256/MD5 hashing, Base64 encode/decode, and RFC 4122 UUID v4 generation.
- **Self-Updating & Shell Completions**: Built-in GitHub release self-updater (`update`) and shell completion generator (`completion`).

---

## Installation

### Using `go install`

```bash
go install github.com/GhanshyamJha05/devtool-cli@latest
```

### Prebuilt Binaries

Download the latest archive for Linux, macOS, or Windows (`amd64` / `arm64`) from the [GitHub Releases](https://github.com/GhanshyamJha05/devtool-cli/releases) page.

### Build from Source

```bash
git clone https://github.com/GhanshyamJha05/devtool-cli.git
cd devtool-cli
go build -o devtool .
```

---

## Global Flags

All commands inherit the following persistent flags:

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--config` | `-c` | `~/.devtool-cli.yaml` | Path to a custom YAML configuration file |
| `--verbose` | `-v` | `false` | Enable detailed debug logging |
| `--help` | `-h` | `false` | Show help for any command |

---

## Command Reference

### Network & API Tools

#### `devtool get <url>`

Send HTTP/HTTPS requests, inspect response status/latency/headers, and stream the body to stdout or a file.

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--method` | `-X` | `GET` | HTTP method (`GET`, `POST`, `PUT`, `DELETE`, `PATCH`, etc.) |
| `--header` | `-H` | `[]` | Custom header in `'Key: Value'` format (repeatable) |
| `--body` | `-d` | `""` | Request body string (mutually exclusive with `--body-file`) |
| `--body-file` | | `""` | Read request body from a file (mutually exclusive with `--body`) |
| `--max-body` | | `10485760` (10 MiB) | Maximum response bytes printed to stdout (`0` for unlimited) |
| `--save` | `-s` | `""` | Stream response directly to a file with progress bar |
| `--force` | `-f` | `false` | Overwrite destination file if it already exists |
| `--fail` | | `false` | Return a non-zero exit code on HTTP status >= 400 (useful in scripts/CI) |

**Examples:**

```bash
# Simple GET request
devtool get https://jsonplaceholder.typicode.com/posts/1

# POST JSON with custom headers
devtool get https://httpbin.org/post -X POST \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer token123" \
  -d '{"hello":"world"}'

# Download a large file with a progress bar
devtool get https://example.com/archive.tar.gz --save archive.tar.gz --force
```

---

#### `devtool serve`

Start a local static HTTP file server for the current working directory.

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--port` | `-p` | `8080` | Port to listen on |
| `--bind` | `-b` | `127.0.0.1` | Bind address (`0.0.0.0` exposes on all network interfaces with a warning) |

**Security notes for `serve`:**
- Binds to `127.0.0.1` by default (localhost only). Use `--bind 0.0.0.0` to expose on all interfaces (a warning is printed).
- Request paths containing traversal segments (`..`) are rejected with `403 Forbidden`, so files outside the serving directory cannot be accessed.
- `WriteTimeout` and `IdleTimeout` are enforced so slow clients cannot hold connections open indefinitely.

**Examples:**

```bash
# Serve locally on http://127.0.0.1:8080/
devtool serve

# Custom port
devtool serve --port 3000

# Expose on LAN (prints a security warning)
devtool serve --bind 0.0.0.0 --port 8080
```

---

### File Organization

#### `devtool clean <folder>`

Scan a directory and concurrently sort files into categorized subfolders based on file extension. Writes a `.devtool-undo.json` manifest in the target folder so the operation can be reverted. If a move fails partway through, `clean` attempts best-effort rollback and preserves any remaining moves in `.devtool-undo.json`.

| Flag | Default | Description |
| --- | --- | --- |
| `--dry-run` | `false` | Preview categories and file counts without moving any files |
| `--exclude` | `[]` | Exclude files matching a glob pattern (repeatable, e.g. `--exclude "*.tmp"`) |

The command never relocates its own `.devtool-undo.json` manifest, so re-running `clean` on an already-organized folder is safe.

**Default Categories:**

| Category | Extensions |
| --- | --- |
| `Images` | `.jpg`, `.jpeg`, `.png`, `.gif`, `.svg`, `.webp`, `.ico`, `.bmp` |
| `Documents` | `.pdf`, `.doc`, `.docx`, `.txt`, `.md`, `.csv`, `.xlsx`, `.pptx` |
| `Videos` | `.mp4`, `.mkv`, `.avi`, `.mov`, `.wmv`, `.flv` |
| `Audio` | `.mp3`, `.wav`, `.flac`, `.aac`, `.ogg` |
| `Archives` | `.zip`, `.tar`, `.gz`, `.rar`, `.7z` |
| `Code` | `.go`, `.js`, `.ts`, `.py`, `.java`, `.json`, `.html`, `.css`, `.cpp`, `.c`, `.rs`, `.rb` |
| `Executables` | `.exe`, `.msi`, `.dmg`, `.deb`, `.rpm` |
| `Others` | Any other file extension |

*(Files without extensions and symlinks are skipped.)*

**Examples:**

```bash
# Preview changes first
devtool clean ~/Downloads --dry-run

# Organize files
devtool clean ~/Downloads
```

---

#### `devtool undo <folder>`

Idempotently revert a previous `clean` operation using `<folder>/.devtool-undo.json`. Already-restored files are detected and skipped cleanly; `.devtool-undo.json` is removed once all entries are restored without errors.

```bash
devtool undo ~/Downloads
```

---

### JSON & Data Utilities

#### `devtool format <file_or_dir>`

Validate and pretty-print a single JSON file or recursively format all `.json` files in a directory.

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--save` | `-s` | `""` | Write formatted output to a new file (single-file mode only) |
| `--force` | `-f` | `false` | Overwrite `--save` target if it already exists |
| `--in-place` | `-i` | `false` | Overwrite the original file(s) atomically |

**Examples:**

```bash
# Print formatted JSON to stdout
devtool format ugly.json

# Save formatted JSON to another file
devtool format ugly.json --save pretty.json

# Batch format all .json files in a directory in place
devtool format ./configs --in-place
```

---

#### `devtool jwt <token>`

Decode and pretty-print the Header, Payload, and `exp` expiration status of a JSON Web Token locally.

> **Note:** `jwt` is **decode-only** for inspection and does **not** cryptographically verify the token signature.

```bash
devtool jwt eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

---

#### `devtool time <timestamp|now>`

Convert Unix epoch timestamps into Local and UTC `RFC1123` timestamps with relative duration, or print the current Unix epoch.

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--unit` | `-u` | `auto` | Timestamp unit: `auto`, `s`, `ms`, `us`, or `ns` |

When `--unit auto` is used, the unit is inferred by magnitude:
- `<= 11` digits: **Seconds**
- `12–14` digits: **Milliseconds**
- `15–18` digits: **Microseconds**
- `19+` digits: **Nanoseconds**

**Examples:**

```bash
devtool time now
devtool time 1700000000
devtool time 1700000000000
devtool time 1700000000000000 --unit us
```

---

#### `devtool hash <file_or_string>`

Compute a cryptographic digest of a file or raw string. Defaults to `SHA-256`.

| Flag | Default | Description |
| --- | --- | --- |
| `--sha256` | `true` | Compute SHA-256 hash (mutually exclusive with `--md5`) |
| `--md5` | `false` | Compute MD5 hash (mutually exclusive with `--sha256`) |
| `--string` | `false` | Treat the argument as a raw string instead of a file path |

**Examples:**

```bash
devtool hash release.zip
devtool hash --md5 release.zip
devtool hash --string "my secret"
```

---

#### `devtool base64 <string>`

Encode a string to standard Base64 or decode a Base64 string back to plaintext.

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--decode` | `-d` | `false` | Decode Base64 input instead of encoding |

**Examples:**

```bash
devtool base64 "hello world"
devtool base64 --decode "aGVsbG8gd29ybGQ="
```

---

#### `devtool uuid`

Generate and print a random RFC 4122 Version 4 UUID.

```bash
devtool uuid
```

---

### CLI Management

#### `devtool completion <shell>`

Generate shell completion scripts for `bash`, `zsh`, `fish`, or `powershell`. See [Shell Completion](#shell-completion) for setup instructions.

#### `devtool version`

Print the CLI version, git commit, and build timestamp.

```bash
devtool version
```

#### `devtool update`

Check GitHub Releases for a newer version of `devtool-cli`, verify its checksum against `checksums.txt`, and replace the current executable in place.

```bash
devtool update
```

---

## Configuration

By default, `devtool-cli` reads `~/.devtool-cli.yaml` (override with `--config /path/to/config.yaml`) and also supports environment variables via Viper.

You can define custom extension-to-folder mappings for `devtool clean`:

```yaml
categories:
  Music:
    - .mp3
    - .wav
    - .flac
  Design:
    - .fig
    - .psd
    - .sketch
```

---

## Shell Completion

```bash
# Bash (Linux)
devtool completion bash | sudo tee /etc/bash_completion.d/devtool > /dev/null

# Zsh
devtool completion zsh > "${fpath[1]}/_devtool"

# Fish
devtool completion fish > ~/.config/fish/completions/devtool.fish

# PowerShell
devtool completion powershell | Out-String | Invoke-Expression
```

---

## Security Notes

- **`serve` binds to `127.0.0.1` by default**: Files in your current directory are not exposed to the network unless you explicitly pass `--bind 0.0.0.0`.
- **Hardened HTTP client (`get`)**: Enforces TLS 1.2 minimum (`tls.VersionTLS12`), caps redirects at 10, respects standard proxy environment variables (`HTTP_PROXY` / `HTTPS_PROXY`), applies a 10s request timeout, and bounds stdout output with `--max-body`.
- **Local JWT inspection (`jwt`)**: Tokens are decoded offline and never sent to any external server; signature verification is intentionally not performed.

---

## Project Structure

```text
devtool-cli/
├── .github/workflows/
│   ├── ci.yml              # PR & main branch CI (test -race, vet, build)
│   └── release.yml         # Tag-triggered GoReleaser workflow
├── cmd/                    # Cobra CLI commands & cmd_test.go
├── internal/utils/         # Core file, HTTP, JSON, and logger helpers + tests
├── docs/                   # Project landing page
├── .goreleaser.yaml        # Cross-platform release configuration
├── CONTRIBUTING.md
├── CODE_OF_CONDUCT.md
├── go.mod
└── main.go
```

---

## Development & Testing

Run the full test suite, static checks, and build locally:

```bash
go test -race ./...
go vet ./...
go build ./...
```

---

## Contributing

Contributions are welcome! Please review [CONTRIBUTING.md](CONTRIBUTING.md) and our [Code of Conduct](CODE_OF_CONDUCT.md) before opening a Pull Request.
