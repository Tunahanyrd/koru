# PDFium WebAssembly Source Provenance

Koru v1.0.0 uses `github.com/klippa-app/go-pdfium v1.19.2` for PDF rendering
and text extraction through the `webassembly` implementation. The selected Go
module contains the embedded PDFium WebAssembly payload at:

```text
webassembly/pdfium.wasm
```

The payload hash recorded for this release input is:

```text
5ffef044d55b547f48388c85bd7d0cf3c1856af23f42d2ffe1ab3ad12caf939d
```

The selected module source is:

```text
module:  github.com/klippa-app/go-pdfium
version: v1.19.2
origin:  https://github.com/klippa-app/go-pdfium
commit:  10e77f6463492ebaf5674623283669b0f9863bfd
ref:     refs/tags/v1.19.2
zip:     https://proxy.golang.org/github.com/klippa-app/go-pdfium/@v/v1.19.2.zip
sha256:  64b397b9ef9d73cb1422bfbdf51a18469d89aea67d805ad3a03e6b00018b00fc
go sum:  h1:Gc/OT7wVO7xStNlDR5o/Qz0T/tsVtODsh7I1vOJXIKU=
```

Koru does not rebuild PDFium from source during release packaging. The release
check therefore binds the binary distribution to the exact Go module version,
the module origin commit, the Go module source archive hash, and the embedded
WASM hash. This is the source provenance available for the release artifact as
shipped by the selected upstream module.

If the embedded WASM hash or `go-pdfium` version changes, this file and
`manifest.json` must be regenerated from the selected module and reviewed again.
