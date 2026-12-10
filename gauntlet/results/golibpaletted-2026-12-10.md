# image.Paletted: an image over a palette's indices, its Set the palette's retraction, 2026-12-10

**What it was.** The image of golibpalette-2026-12-10's palette.

**The algebra.** A Paletted image stores each pixel as an index into its palette P. `Set(x, y, c)` stores Index(c), so:
- `At` after `Set` is P[Index(c)] = Convert(c), the palette's retraction;
- `ColorIndexAt` after `Set` is Index(c).

The image's colours are P's alone: Set factors through the nearest-point projection.

## Measured: Go the oracle, on the palette program's 432 colours

| law | printed |
|---|---|
| At after Set has Convert(c)'s 16-bit RGBA; ColorIndexAt after Set is Index(c) | 432 432 |

The program's 274 operations and 22 loops are all proven. Nothing failed first.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | image: `Paletted`, `NewPaletted`, Set, SetColorIndex, ColorIndexAt, At, Bounds, Opaque, `Paletted ⊆ Image` |
| coverage | 1,758 → 1,766 of 2,307 (image 36 → 44) |

## Not built

- PalettedImage, the interface; SubImage, PixOffset, the 64-bit accessors.
