# GoCode

GoCode is an open-source, cross-platform desktop code editor project built with Go.

> **Status:** Early foundation (Milestone 1). This repository currently contains the Go application core and workspace/file operations. A graphical editor interface, tabs, syntax highlighting, terminal, extensions, and release packages are planned milestones—not implemented features yet.

## Goals

- Cross-platform desktop support: Windows, Linux, and macOS.
- A clean, fast editor experience with a native-feeling interface.
- Workspace and file management.
- Extensible architecture so editor features can be added without coupling them to the UI.
- Keep the core testable and portable.

## Current foundation

- Application metadata and version command.
- JSON configuration defaults, loading, and saving.
- Workspace opening and basic file operations.
- Unit tests for workspace operations.

## Requirements

- Go 1.22 or newer.

## Run

```bash
go run ./cmd/gocode
```

Print version:

```bash
go run ./cmd/gocode -version
```

Open a workspace:

```bash
go run ./cmd/gocode -workspace .
```

Run tests:

```bash
go test ./...
```

Format source:

```bash
gofmt -w .
```

## Project layout

```text
cmd/gocode/              Application entry point
internal/app/            Application metadata and setup
internal/config/         Configuration handling
internal/workspace/      Workspace and file operations
docs/                    Project documentation
```

## Roadmap

1. **Foundation:** application core, config, workspace operations, tests.
2. **Editor core:** document model, buffers, cursor and selection, undo/redo.
3. **Desktop UI:** editor window, file explorer, tabs, themes, and menus.
4. **Developer tools:** syntax highlighting, search, terminal, diagnostics.
5. **Extensibility:** settings, language-server integration, and extensions.
6. **Quality and releases:** accessibility, automated tests, packaging, and signed builds where available.

Roadmap items are planned and should not be considered available until implemented and tested.

## Contributing

Issues and pull requests are welcome. Please include reproduction steps for bugs and tests for new core behavior.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).
