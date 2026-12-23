# GoCode

GoCode is a hybrid Go + Rust desktop code editor.

**Rust + GPUI** provides the native workbench and editor UI, based on the pinned [RSCode](https://github.com/rokartur/rscode) source. **Go** remains the application backend for workspace services and future editor integrations.

> **Status:** Hybrid architecture integration is underway. The repository currently pins RSCode as a Git submodule. The Go launcher now starts the compiled Rust workbench; the former Fyne interface is retained only as a temporary prototype behind `-legacy-ui`. The Rust workbench requires the matching VS Code source checkout and its build toolchain.

## Build the Rust workbench

Requirements: Go 1.22+, Rust stable, Cargo, Bun 1.4.5, Node.js 24, Zig 0.17, Git and the native desktop development libraries required by GPUI.

```bash
git submodule update --init --recursive
./scripts/build-rscode.sh
```

The build script checks out the matching VS Code 1.151.0 source into `upstream/`, compiles its required assets and builds RSCode's Rust `app` package.

## Run

```bash
go run ./cmd/gocode -workspace /path/to/project
```

To launch a separately built Rust UI binary:

```bash
GOCODE_NATIVE_UI=/absolute/path/to/rscode go run ./cmd/gocode -workspace .
```

The legacy Fyne prototype is available temporarily:

```bash
go run ./cmd/gocode -legacy-ui -workspace .
```

Run Go backend tests:

```bash
go test ./...
```

## Architecture

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and [docs/ROADMAP.md](docs/ROADMAP.md).

## License

GoCode-authored code is MIT licensed; see [LICENSE](LICENSE). RSCode remains under its upstream Apache-2.0 license and notices inside the submodule. See [RSCode LICENSE](https://github.com/rokartur/rscode/blob/main/LICENSE.txt) and [RSCode NOTICE](https://github.com/rokartur/rscode/blob/main/NOTICE.txt).
