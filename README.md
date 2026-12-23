# GoCode

GoCode is an open-source desktop code editor project built with Go and Fyne.

> **Status:** Milestone 2 workbench layout is in progress. The desktop shell now includes a dark theme, title/command row, activity bar, Explorer sidebar, editor tabs, editable text area, bottom panel, and status bar. The layout is inspired by the VS Code workbench and RSCode; it is an independent Go/Fyne implementation, not a port of RSCode. Syntax highlighting, a real integrated terminal, workspace search, language servers, and extensions are not implemented yet.

## Milestone 2 features

- Dark desktop workbench.
- Activity bar with Explorer, Search, and Source Control entry points.
- Workspace Explorer with folder navigation.
- Multiple editor tabs.
- Multiline text editor for editing source files.
- Save action writes the active editor buffer to the workspace.
- In-memory document model with undo/redo operations and unit tests.

## Requirements

- Go 1.22 or newer.
- Fyne desktop dependencies for your operating system. On Linux, install the GTK 3 development packages and a C compiler before building.

## Run

Open the current directory:

```bash
go run ./cmd/gocode
```

Open a specific workspace:

```bash
go run ./cmd/gocode -workspace /path/to/project
```

Print version:

```bash
go run ./cmd/gocode -version
```

Run tests:

```bash
go test ./...
```

Format source:

```bash
gofmt -w .
```

## Build

Build for the current desktop OS:

```bash
go build -o gocode ./cmd/gocode
```

Fyne uses native desktop dependencies. Cross-compiling a GUI release requires the appropriate target toolchain and libraries; setting GOOS alone is not sufficient.

## Project layout

```text
cmd/gocode/              Desktop application entry point
internal/app/            Application metadata
internal/config/         Configuration handling
internal/editor/         Text document model and history
internal/ui/             Desktop workbench interface
internal/workspace/      Workspace and file operations
docs/                    Project documentation
```

## Roadmap

See [docs/ROADMAP.md](docs/ROADMAP.md).

## Contributing

Issues and pull requests are welcome. Include reproduction steps for bugs and tests for new core behavior.

## License

MIT. See [LICENSE](LICENSE).
