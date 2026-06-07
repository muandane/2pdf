# 2pdf

Convert Markdown or HTML files to PDF. Zero flags — pass file paths, get sibling `.pdf` outputs.

## Usage

```bash
2pdf doc.md              # → doc.pdf
2pdf notes.md report.html # → notes.pdf + report.pdf
```

Output files are written next to each source file with the same basename and a `.pdf` extension.

## Supported input

| Extension | Format | Features |
|---|---|---|
| `.md`, `.markdown` | Markdown | GFM (tables, lists), KaTeX math (`$...$`, `$$...$$`) |
| `.html`, `.htm` | HTML | Passed to the layout engine; fragments are wrapped with default styles |

## Architecture

```text
[Markdown / HTML] → [goldmark + extensions] → [HTML + embedded CSS] → [folio] → [PDF]
                         ↑
                  [Blueprint pipeline]
```

- **Markdown**: parsed with goldmark (GFM) and KaTeX (server-side math).
- **HTML**: wrapped when needed, then converted by folio's HTML layout engine.
- **PDF**: generated in-process via [folio](https://github.com/carlos7ags/folio) — no browser required.

## Development (TDD)

This project is built with **test-driven development**. No production code without a failing test first.

### Red-green-refactor cycle

1. Write one failing test for one behavior.
2. Run `go test ./...` — confirm **FAIL** (missing feature, not a typo).
3. Write minimal code to pass.
4. Run `go test ./...` — confirm **PASS**.
5. Refactor if needed; stay green.
6. Repeat.

### Test layout

| Package | Test file | Production file |
|---|---|---|
| `internal/format` | `format_test.go` | `format.go` |
| `internal/blueprint` | `blueprint_test.go` | `blueprint.go`, `assets/` |
| root | `main_test.go` | `main.go` |

### Adding a feature

1. Add a table-driven test case in the relevant `_test.go` file.
2. Watch it fail for the right reason.
3. Implement the smallest change to pass.
4. Run the full suite before committing.

## Building

```bash
make build              # dev binary -> ./2pdf
make build-prod         # stripped release -> dist/2pdf (ldflags + trimpath)
make install            # install release binary to $GOPATH/bin
make run FILE=doc.md    # build and convert
```

Or directly:

```bash
go build -o 2pdf .
```

## Testing

```bash
make test               # go test ./...
make test-v             # verbose
make test-race          # with race detector
make vet                # go vet ./...
make fix                # go fix ./...
make check              # fmt + vet + fix + test
```

```bash
go test ./...
go test ./... -v
go test ./internal/... -run TestName
```

See `make help` for all targets.
