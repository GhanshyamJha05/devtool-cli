# Devtool CLI 🚀

`devtool-cli` is an elite, high-performance, modular command-line interface built in Go. It acts as a multi-tool for developers, automating the most common (and annoying) daily tasks like fetching APIs, formatting JSON, sorting messy folders, decoding JWTs, converting Unix timestamps, and much more.

It features **interactive UI components** (spinners and progress bars), stream-based processing for massive files, and extreme concurrency for blazing-fast execution.

## 📦 Installation

*(Assuming you have GoReleaser set up, binary downloads will appear in the Releases tab. For now, you can install via `go install`)*

```bash
go install github.com/GhanshyamJha05/devtool-cli@latest
```

## 🛠️ Features & Commands

### 1. Network & API Tools
*   **`devtool get <url>`**: Fetch data from any HTTP/HTTPS URL and stream the response, status code, and latency.
    *   `--method` (`-X`): Specify HTTP method (`GET`, `POST`, `PUT`, `DELETE`, etc.).
    *   `--header` (`-H`): Add custom headers in `'Key: Value'` format (repeatable).
    *   `--body` (`-d`) / `--body-file`: Send a request body string or file.
    *   `--max-body`: Limit stdout response size in bytes (default 10 MiB; `0` for unlimited).
    *   `--save` (`-s`): Stream massive files directly to disk without buffering in memory, complete with a real-time visual progress bar.
*   **`devtool serve`**: Start a local static HTTP server in your current directory.
    *   `--port` (`-p`): Specify a custom port (default `8080`).
    *   `--bind` (`-b`): Specify the bind address (default `127.0.0.1` for localhost-only; use `0.0.0.0` to expose on all interfaces).

### 2. File Organization
*   **`devtool clean <folder>`**: Scan a chaotic directory (like your Downloads folder) and automatically sort files into categorized subfolders (`Images`, `Code`, `Documents`, etc.) concurrently, with best-effort rollback on errors.
    *   `--dry-run`: Preview what will happen without actually moving any files.
*   **`devtool undo <folder>`**: Idempotently revert a previous `clean` operation using the `.devtool-undo.json` mapping.

### 3. Developer Utilities
*   **`devtool jwt <token>`**: Decode and inspect a JSON Web Token locally (decode-only inspection; does **not** verify cryptographic signatures). Pretty-prints Header, Payload, and expiration status.
*   **`devtool time <timestamp|now>`**: Convert Unix epoch timestamps (auto-detecting seconds, milliseconds, microseconds, or nanoseconds) to human-readable Local and UTC time, or pass `now`.
    *   `--unit` (`-u`): Explicitly specify `auto`, `s`, `ms`, `us`, or `ns`.
*   **`devtool format <file_or_dir>`**: Read a minified or ugly JSON file and print a beautifully indented, human-readable version.
    *   `--in-place` (`-i`): Format a file or batch-format an entire directory of JSON files in place.
*   **`devtool uuid`**: Generate and print a random UUID (Version 4).
*   **`devtool hash <file_or_string>`**: Compute the cryptographic hash of a file (defaults to `SHA-256`).
    *   `--md5` / `--sha256`: Choose hash algorithm (mutually exclusive).
    *   `--string`: Hash raw text instead of a file.
*   **`devtool base64 <string>`**: Encode raw text into a Base64 string.
    *   `--decode` (`-d`): Decode a Base64 string back into readable text.

### 4. CLI Management & Shell Completion
*   **`devtool completion <bash|zsh|fish|powershell>`**: Generate shell completion scripts (e.g., `devtool completion bash > /etc/bash_completion.d/devtool`).
*   **`devtool version`**: Print the CLI version, commit, and build date.
*   **`devtool update`**: Automatically check GitHub releases and update your executable to the latest version.

## ⚙️ Configuration

`devtool-cli` supports a YAML configuration file! By default, it looks for `~/.devtool-cli.yaml`, or you can pass a custom path with `--config` (`-c`).
You can use this to customize the CLI's behavior. For example, you can define custom file categories for the `clean` command:

```yaml
categories:
  Music:
    - .mp3
    - .wav
    - .flac
  Design:
    - .fig
    - .psd
```

## 🐛 Debugging
Every single command supports a global `--verbose` (`-v`) flag. If something isn't working right, tack on `-v` to get highly detailed, step-by-step debug logs.

## 🤝 Contributing
Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) and our [Code of Conduct](CODE_OF_CONDUCT.md) before opening a Pull Request.
