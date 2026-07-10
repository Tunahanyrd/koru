# Changelog

All notable changes to Koru are documented here. The stable release line uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

The v1 release candidate establishes the desktop-first, local-first product
line without changing the storage architecture introduced during the v0.x
releases. It has not yet been published as v1.0.0.

### Added

- Cohesive Gio desktop shell with grouped Library, Workspace, and Koru
  navigation.
- Clearer visual hierarchy, first-run and filtered-empty guidance, a wide-screen
  inspector, and compact responsive behavior.
- Visible keyboard focus, contrast-tested controls, and distinct
  hover/pressed/disabled interaction states.
- Koru launcher icon, About view, <code>koru version</code>, and release build
  metadata.
- Deterministic Linux <code>amd64</code> archive within the pinned build
  environment, SHA-256 checksum, user-level XDG installer/uninstaller, desktop
  entry, and generated dependency-license bundle.
- Manual GitHub release workflow with tag/default-branch checks, complete Linux
  verification, and explicit PDFium compliance-input gates.
- GNU GPL v3-only licensing for Koru source code, plus separate all-rights-
  reserved terms for the Koru logo and brand artwork. The terms allow unchanged
  official distributions while prohibiting reuse in another project.

### Changed

- The native desktop application is now the primary product experience; the CLI
  remains available for automation and maintenance.
- Desktop styling now uses a calmer, more restrained accent balance while
  preserving the dark Koru identity.
- CI covers formatting, vet, builds, unit/repository tests, race tests,
  integration tests, and the local Gio fork.

### Fixed

- Overwrite export stages and verifies output before replacing an existing
  destination.
- Backup creation rejects destinations that overlap protected live database,
  blob, or derived-data paths.
- Soft-deleted documents no longer appear in normal search results.
- Stored zstd extraction limits decoder memory and the accepted window size.

### Known limitations

- The candidate binary target is glibc-based Linux on <code>amd64</code>;
  Windows and macOS require a source build.
- Library data, metadata, search rows, OCR output, and backups are not encrypted.
- Tesseract is an optional external executable for image OCR.
- Thumbnails, manual-link authoring, embedding-based similarity, cloud sync,
  accounts, sharing, and mobile clients are not included.
- <code>koru serve</code> remains an unwired placeholder.
- Public binary distribution remains blocked pending the exact PDFium WASM
  transitive notice inventory, source/build provenance bound to the embedded
  payload, and a completed GPL corresponding-source review.

## [0.4.1] - 2026-05-24

- Added shared-tag graph output and graph lifecycle coverage.
- Wrote machine-readable `doctor --json` output to stdout.

## [0.4] - 2026-05-24

- Added doctor, backup, and restore foundations.

## [0.3] - 2026-05-23

- Added derived OCR storage, background jobs, and FTS rebuild support.

## [0.2.6] - 2026-05-18

- Added soft-delete/restore Trash behavior, completed document tags and
  tag-aware list/search, and removed the earlier folder-oriented direction.

## [0.2.0] - 2026-05-15

- Added the MIME-aware compression policy and size fallback.

## [0.1.0] - 2026-05-14

- Introduced the local SQLite and content-addressed blob storage core.

[Unreleased]: https://github.com/Tunahanyrd/koru/compare/v0.4.1...HEAD
[0.4.1]: https://github.com/Tunahanyrd/koru/releases/tag/v0.4.1
[0.4]: https://github.com/Tunahanyrd/koru/releases/tag/v0.4
[0.3]: https://github.com/Tunahanyrd/koru/releases/tag/v0.3
[0.2.6]: https://github.com/Tunahanyrd/koru/releases/tag/v0.2.6
[0.2.0]: https://github.com/Tunahanyrd/koru/releases/tag/v0.2.0
[0.1.0]: https://github.com/Tunahanyrd/koru/releases/tag/v0.1.0
