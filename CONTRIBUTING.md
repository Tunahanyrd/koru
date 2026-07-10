# Contributing to Koru

Koru is a desktop-first, local-first document board written in Go and Gio.
Changes should preserve the core promise: original document bytes remain
recoverable and no maintenance action may silently discard user data.

## Development setup

Install Go using the version declared in `go.mod`. Linux builds also need the
Gio X11, Wayland, EGL, and Vulkan development libraries listed in the README.
Tesseract is optional unless you are working on real OCR behavior.

Before opening a pull request, run:

```bash
gofmt -w ./cmd ./internal
go vet ./...
go test ./... -count=1
go test -race ./... -count=1
bash integration/run_all.sh
(cd third_party/gio && go test ./... -count=1)
```

Keep the local Gio fork focused on upstreamable desktop integration changes.
When its behavior changes, include tests in the nested module as well as an
end-to-end Koru test when practical.

## Pull requests

- Keep a change scoped around one user-visible outcome.
- Add a regression test for every data-integrity fix.
- Describe migrations and compatibility consequences explicitly.
- Never commit `.koru/`, generated archives, binaries, or personal documents.
- Update `CHANGELOG.md` for user-visible changes.

## Contribution licensing and brand assets

Koru source code is licensed under GNU GPL version 3 only
(`GPL-3.0-only`). By submitting a source-code contribution, you agree that it
may be distributed under that license. Submit only work that you have the
right to contribute, and preserve applicable third-party notices.

The Koru logo, app icon, and other brand artwork—including encoded vector path
data embedded in source—are not GPL-licensed. They are all rights reserved by
`@btdrws` and have separate
[brand asset terms](assets/brand/REDISTRIBUTION.md). Those terms allow an
unmodified official Koru distribution to be installed, run, backed up, and
redistributed with its terms and attribution intact. They do not allow the
assets to be extracted, modified, rebranded, or incorporated into another
project. A distributed fork or derivative must remove the Koru logo and icon,
the embedded vector coordinates, and other protected artwork and use its own
name and visual identity unless `@btdrws` gives prior written permission.
