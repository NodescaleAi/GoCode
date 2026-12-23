# Rust UI base: RSCode

GoCode is adopting the upstream RSCode native workbench as its Rust desktop UI base.
The upstream source is pinned as a Git submodule at `native/rscode`, rather than
re-created as a visually similar mock UI.

## Pinned upstream

- Repository: https://github.com/rokartur/rscode
- Revision: `07f5e845fe9b7c897e044dbe90bd4624041479b8`
- Upstream app: Rust + GPUI; the app crate is `native/crates/app`.
- Upstream workspace: `native/Cargo.toml`.

## License and attribution

RSCode is licensed under Apache-2.0. Its `LICENSE.txt` and `NOTICE.txt`
remain in the submodule and must be retained with any redistributed source or
build. The upstream NOTICE also records the Visual Studio Code MIT attribution
and other notices. GoCode must preserve those notices when integrating or
redistributing the upstream-derived UI.

This submodule pin is source integration only. It does not yet mean GoCode's
launcher, product branding, Go services, or packaging have been wired into the
RSCode workbench. The previous Fyne UI remains legacy until the Rust app is
integrated and verified.

## Build prerequisites

The upstream build uses more than a standalone Cargo crate: its documented
workflow also requires a matching VS Code upstream checkout, Bun, Node.js,
Zig, and cargo-gc. Follow the pinned upstream README and build scripts rather
than assuming `cargo build` alone is sufficient.

## Next integration work

1. Add GoCode product identity and icons without changing the upstream UI layout.
2. Wire GoCode workspace and project services to the Rust workbench.
3. Retire the legacy Fyne entrypoint after the Rust app launches successfully.
4. Run upstream and GoCode tests, then verify packaged builds on supported desktop OSes.
