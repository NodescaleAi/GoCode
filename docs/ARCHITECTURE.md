# GoCode architecture

GoCode uses a hybrid Go + Rust architecture.

- **Rust / GPUI:** desktop workbench, editor surface, tabs, panels, command UI and native windowing. The UI base is the pinned RSCode source in `native/rscode`.
- **Go:** application services and backend logic such as workspace operations, project metadata, future indexing, task execution and service APIs.
- **Process boundary:** Go starts the Rust workbench and passes the workspace path as the initial argument. Backend capabilities will be exposed to the native UI through a versioned local IPC protocol in a later integration milestone.

## Native UI build

The RSCode native application is not a standalone Cargo crate. Its build also needs the matching VS Code source checkout, Bun, Node.js, Zig and cargo-gc. Run:

```bash
git submodule update --init --recursive
./scripts/build-rscode.sh
```

The script checks out VS Code 1.151.0 into `upstream/` and builds the RSCode `app` package. RSCode source and its upstream notices remain in the submodule; GoCode does not claim authorship of that code.

## Run

After building the Rust workbench:

```bash
go run ./cmd/gocode -workspace .
```

Set `GOCODE_NATIVE_UI=/absolute/path/to/rscode` to use a separately built binary.

For temporary access to the old Fyne prototype only:

```bash
go run ./cmd/gocode -legacy-ui -workspace .
```

The Fyne prototype is transitional and is not the target UI.
