# Brand Assets

The Koru mark is vector artwork by Instagram `@btdrws`.
The artwork is not covered by Koru's source-code license. It is all rights
reserved and is governed by [the Koru brand asset terms](REDISTRIBUTION.md).
Those terms permit installing, running, backing up, and redistributing an
unmodified official Koru distribution with the terms and attribution intact.
They do not permit standalone use, modification, rebranding, or incorporation
into another project. A distributed fork must remove the protected assets and
the encoded vector data used to draw the mark from `internal/frontend/logo.go`.

Files in this folder should keep transparent backgrounds unless a specific
export target requires a filled preview canvas. The current desktop shell uses a
white version of the logo on the dark sidebar.

- `koru-logo.svg` is the transparent, monochrome master mark.
- `koru-app-icon.svg` is the square launcher source for desktop packaging. Its
  dark tile, bright perimeter, and protected logo area remain legible on both
  light and dark system backgrounds.

The v1 desktop palette uses `#0d1015` for the neutral brand ground, `#eff3f8`
for the mark, and `#46b177` for the restrained Koru accent. Exports made for an
official Koru distribution must keep the original paths and attribution.
