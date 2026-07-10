# Third-Party Notices

Koru's Linux bundle includes compiled third-party software. The packaging
script derives the Go dependency set used by the Linux command, recursively
collects files named for licenses, copying, notices, and patent grants while
preserving their module-relative paths, and places them under
<code>third-party-licenses/</code>. It also includes the Go toolchain
<code>LICENSE</code> and <code>PATENTS</code> files. The generated
<code>DEPENDENCY_LICENSES.txt</code> maps component versions to those files.

That automated collection is a distribution aid, not a substitute for review
of embedded precompiled payloads or corresponding-source obligations.

## Embedded PDFium WebAssembly payload

The OCR pipeline uses
[go-pdfium](https://github.com/klippa-app/go-pdfium), which embeds a PDFium
WebAssembly binary. PDFium is copyright 2014 The PDFium Authors. Its source tree
contains its combined license and the notices for native components, but the Go
module does not include the exact transitive notice inventory or the source and
build provenance for its precompiled WASM payload.

Public binary publication therefore remains blocked until all of these inputs
exist for the exact selected module and embedded WASM bytes:

1. `third_party/notices/pdfium/THIRD_PARTY_NOTICES.txt` — the audited matching
   license and notice inventory;
2. `third_party/notices/pdfium/SOURCE_PROVENANCE.md` — the exact PDFium source
   revision, source archive location and hash, build configuration/toolchain,
   patches, and reproducible build instructions;
3. `third_party/notices/pdfium/CORRESPONDING_SOURCE_REVIEW.md` — the completed
   review of GPL corresponding-source delivery for the complete binary; and
4. `third_party/notices/pdfium/manifest.json` — a release approval record that
   binds the selected `go-pdfium` module version, embedded WASM path and SHA-256,
   PDFium source revision/archive URL/archive SHA-256, and SHA-256 values of the
   three reviewed documents above.

The manifest schema and content are enforced by
<code>scripts/verify-pdfium-release-inputs.sh</code>. Its release review section
must contain an affirmative approval, reviewer identity, and review date. These
files are intentionally absent until real matching inputs have been obtained
and reviewed; placeholders must not be added to bypass the gate.

## Project and brand terms

These notices cover third-party components only. Koru source code is licensed
separately under `GPL-3.0-only`; see [LICENSE](LICENSE). The Koru name treatment,
logo, app icon, brand artwork, and encoded vector path data derived from that
artwork are not covered by the GPL and remain all rights reserved by `@btdrws`.
The [brand asset terms](assets/brand/REDISTRIBUTION.md) permit installation,
use, backup, and unchanged redistribution of an official Koru distribution
with the terms intact, but prohibit extracting or reusing the artwork in
another project without prior written permission.
