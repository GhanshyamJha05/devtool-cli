# Contributing to devtool-cli

Thank you for considering contributing to `devtool-cli`!

## Development Setup

1. Ensure you have Go installed (see `go.mod` for the target Go version).
2. Fork and clone the repository:
   ```bash
   git clone https://github.com/<your-username>/devtool-cli.git
   cd devtool-cli
   ```
3. Run the test suite to verify everything passes locally:
   ```bash
   go test ./...
   go vet ./...
   ```

## Code Style & Guidelines

- **Formatting**: Run `gofmt -w .` before committing.
- **Error Handling**: Always wrap underlying errors with `%w` in `fmt.Errorf` so `errors.Is` and `errors.As` chains are preserved.
- **Tests**: Add table-driven unit tests for new commands in `cmd/` and helpers in `internal/utils/`. All PRs must pass `go test -race ./...`, `go vet ./...`, and `go build ./...`.
- **Dependencies**: If you modify dependencies, run `go mod tidy` locally and commit the updated `go.mod` and `go.sum`.
- **Commit Messages & DCO**: Use clear, descriptive commit messages (Conventional Commits recommended, e.g. `fix:`, `feat:`, `docs:`) and sign off your commits (`git commit -s`) to certify the Developer Certificate of Origin (DCO).

## Pull Request Process

1. Create a feature branch from `main` (`git checkout -b feat/my-feature`).
2. Make your changes and add/update tests and documentation as needed.
3. Verify `go test ./...`, `go vet ./...`, and `go build ./...` pass.
4. Open a Pull Request describing what changed and why.
