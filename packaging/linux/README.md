# Koru for Linux

The packaging tools can produce local release-candidate bundles. The existence
of an archive does not by itself mean that it has been cleared or published as
an official public release. Obtain official binaries only from the canonical
Koru Releases page.

Run `./install.sh` to install Koru for the current user. The installer places
the binary in `~/.local/bin` and registers the desktop launcher and scalable
icon under the XDG data directory.

Koru keeps its existing data-directory behavior: the default is `.koru`
relative to the process working directory. Select a stable explicit library
with `koru desktop --data-dir <path>` when needed.

The installed desktop entry uses `Terminal=false`, so launching Koru from the
application menu does not open a terminal window. Running `koru` without a
subcommand also launches the desktop interface; explicit CLI commands retain
their existing behavior.

The prebuilt `amd64` binary targets glibc-based Linux and requires glibc 2.34 or
newer, an X11 or Wayland session, and working OpenGL/EGL or Vulkan desktop
libraries. OCR additionally uses the optional `tesseract` executable and the
installed language packs.

Koru source code is licensed under GNU GPL version 3 only. The bundle includes
that license as `LICENSE`. An official public release must also provide complete
corresponding-source access in the manner recorded by its reviewed release
inputs; a repository tag alone is not represented here as completing that
review.

The Koru logo and brand artwork are not GPL-licensed. They are all rights
reserved by `@btdrws`. `BRAND_REDISTRIBUTION.md` permits anyone to install, run,
back up, and redistribute an unmodified official Koru distribution with the
terms and attribution intact. It does not permit extracting, modifying,
rebranding, or incorporating the assets into another project. A distributed
fork must remove the protected assets and embedded vector coordinates.

The bundle includes recursively collected license, notice, and patent files for
its Go dependencies, together with the Go toolchain license and patent grant.
That collection does not clear the embedded PDFium WebAssembly payload. Public
binary publication still requires matching PDFium transitive notices, exact
source/build provenance bound to the embedded WASM hash, and a completed GPL
corresponding-source review. A cleared official bundle also includes
`PDFIUM_MANIFEST.json`, `PDFIUM_THIRD_PARTY_NOTICES.txt`,
`PDFIUM_SOURCE_PROVENANCE.md`, and
`PDFIUM_CORRESPONDING_SOURCE_REVIEW.md`.

Run `./uninstall.sh` to remove the application files. Uninstall never removes
the Koru document library.
