# Security policy

## Supported versions

Security and data-integrity fixes target the latest published Koru release and
the current development branch. The v1 desktop work remains a release
candidate until the public binary distribution gates documented in the README
are satisfied.

## Reporting a vulnerability

Please do not open a public issue for a vulnerability that could expose local
documents, overwrite files, bypass archive path checks, or corrupt a Koru
library. Use the repository's private security advisory form:

https://github.com/Tunahanyrd/koru/security/advisories/new

Include the affected version, operating system, reproduction steps, and the
expected impact. Avoid attaching real personal documents; use a minimal test
fixture instead.

Koru stores documents locally and does not currently encrypt the library.
Anyone who can read the selected data directory may be able to inspect document
metadata and content. This limitation is separate from vulnerability reports
about unintended access or unsafe file handling.

## Licensing and brand reports

Koru source code is distributed under `GPL-3.0-only`. The Koru logo and brand
artwork are separately all rights reserved by `@btdrws`; they are not covered
by the source-code license. Questions about source-code licensing, third-party
notices, or unauthorized brand use are not security vulnerabilities. Report
them through a normal repository issue, without posting private or sensitive
material, and consult [LICENSE](LICENSE) and
[the brand terms](assets/brand/REDISTRIBUTION.md).
