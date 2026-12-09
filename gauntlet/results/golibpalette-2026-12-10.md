# color.Palette: the nearest point, a retraction onto a finite set, 2026-12-10

**What it was.** The next of image's models by its algebra (assessment-2026-12-09 §5 item 1), after image/draw.

**The algebra** (image/color's `Palette`).
- **The nearest point.** A palette P is a finite set of colours with a projection onto it. Index(c) is the first i
  minimizing Go's distance Σ sqDiff over the four 16-bit channels, sqDiff(x, y) = ⌊(x − y)²/4⌋, on bytes Σ ⌊(257·Δ)²/4⌋.
- **A retraction.** Convert(c) = P[Index(c)], so Convert ∘ Convert = Convert: an idempotent whose image is P, which makes a
  palette a colour Model (`Palette ⊆ Model`, golibmodel's idempotent).
- **Its fixed points.** A palette of distinct colours fixes each of its own: Index(P[i]) = i.

## Measured: the program's laws, Go the oracle

`gauntlet/stdlib/acceptance/image.oro` gains `palette`, and `imageReference` gains the same in Go. The palette has 8 colours:
black, white, red, green, blue, grey, a half-transparent red premultiplied (100, 0, 0, 128), and the transparent colour. The
argmin is written in the language over the palette's columns.

| law | printed |
|---|---|
| Go's Index equals the language's first strict argmin of Σ ⌊(257·Δ)²/4⌋, on 216 opaque and 216 half-transparent premultiplied colours | 432 |
| Index(Convert(c)) = Index(c), the retraction's idempotence | 432 |
| each of the 8 colours is its own nearest | 8 |

The program's 260 operations and 21 loops are all proven. Go's early return on a distance of 0 changes no answer: the first
strict minimum of 0 is the argmin.

## What failed first

- **Nothing in the compiler.** A table literal of `RGBA`s passes where `Array(Color)` is wanted (the subsumption elementwise),
  and Go compiles it as `[]color.Color`.
- **A registration missed.** The hand table's entry for image/color first lacked `go/image/color/Palette`, because the script
  stopped at its assertion, so the check passed without reading Palette. Registered, it was checked with a planted wrong
  declaration (`Index` answering Bool), which was refused, and then restored.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | image/color: `Palette`, `PaletteOf` (Go's conversion of a `[]Color`, exempted: the survey generates no conversion), `Index`, `Convert`, `Palette ⊆ Model` |
| coverage | image/color 13 → 16 |
| rule made less general | none |

## Not built

- image.Paletted, the image over a palette's indices (SetColorIndex, ColorIndexAt), and image/color/palette's Plan9 and
  WebSafe palettes: each waits for a program.
