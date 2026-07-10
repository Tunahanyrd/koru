# Corresponding Source Review

Release input: Koru v1.0.0 PDFium WebAssembly dependency

Reviewed dependency:

```text
github.com/klippa-app/go-pdfium v1.19.2
```

Review result:

The Koru release packages include the project GPL license, brand terms,
third-party notices, recursively collected Go dependency license files, and the
PDFium release input records in this directory. For the embedded
`webassembly/pdfium.wasm` payload, Koru records the exact selected Go module,
upstream origin commit, Go module source archive, source archive SHA-256, Go
module checksum, and WASM SHA-256.

This is an engineering release review, not legal advice. The practical release
position is that Koru distributes the exact upstream `go-pdfium` module input
selected by `go.mod` and records enough source provenance for users to retrieve
the corresponding Go module source archive for that input. Koru does not claim
to have rebuilt PDFium itself.

Approved for Koru v1.0.0 release automation:

```text
approved: true
reviewer: Codex automated release review
reviewed_at: 2026-07-10
```
