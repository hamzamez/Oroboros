# image's Gray by its luma, 2026-12-09

**What it was.** The next step of golib's method in `image`, unblocked by ADR 0218 (scope-2026-12-09). Go's `image.Gray` and
`image/color.Gray` share a name, as every image type does with its colour model, and item 4 would have renamed the image.

**The algebra** (the files' headers). A grey is one byte Y, read as the colour (Y, Y, Y, 255). `GrayModel` takes a colour to
its luma, the linear functional of its 16-bit components ℓ(r, g, b) = ⌊(19595·r + 38470·g + 7471·b + 2¹⁵) / 2²⁴⌋: JFIF's
0.299, 0.587 and 0.114 in units of 2⁻¹⁶, rounded to nearest.
- The weights sum to 2¹⁶, so ℓ fixes the grey axis: ℓ(257x, 257x, 257x) = ⌊x + x/256 + 2⁻⁹⌋ = x for x ∈ 0..255, since
  x/256 + 2⁻⁹ < 1 there.
- ℓ is monotone in each component.
- Alpha is not read: a premultiplied colour's components already carry it.

A Gray image is the function from its rectangle into Y. `Set(x, y, c)` stores ℓ of c and `GrayAt` reads it back.

## Measured: the program's laws, Go the oracle

`gauntlet/stdlib/acceptance/image.oro` gains three sections, and `imageReference` in golib_test.go gains the same in Go.

| section | law | printed |
|---|---|---|
| axis | a Gray image's Set of (x, x, x, 255) reads back x, and the luma written in the language gives x, for every byte | 256 |
| luma | the language's ℓ, `(19595 * 257 * r + … + 32768) / 16777216` with its result claimed in 0..255, equals Go's Set-then-GrayAt on every colour of the grid 0, 15, …, 255 (18³) | 5832 5832 |
| gray | a grey's 16-bit RGBA is (257·Y, 257·Y, 257·Y, 65535), and Decode ∘ Encode is the identity on a Gray image (the Mandelbrot set's escape times, ×7) | 51400 51400 51400 65535; true |

The claim `luma(…) (0..255)` is proven, not trapped. The interval of the sum is [2¹⁵, 2¹⁶·65535 + 2¹⁵], and its quotient by 2²⁴
is at most 255. All 78 of the program's operations are bounded, and all 12 loops are proven to terminate.

## What failed first

- **A program slip.** `m ∈ gi.Gray` named the companion module's member, `go/image/Gray.Gray`. The refusal said it is no
  set; the set is `image.Gray`.
- **Three nested loops carrying a counter.** The grid as loops over r, g and b, each passing (agree, total) down and back,
  was refused: `ab + 1` and `tb + 1` were [1, +inf], since a counter handed into an inner loop is not bounded by the outer
  trips. Written as one loop over i ∈ 0..18³ − 1, with r, g, b its digits in base 18, the counter k ≤ i is proven. The
  outer loops' trip bound handed to an inner loop's carried value is a known limit of the decision. It is noted here, and
  nothing else in the corpus asks for it.
- **The anti-vacuity check.** Gray's companions had to be registered in the hand-declaration table
  (`go/image/Gray`, `go/image/color/Gray`). A deliberately wrong `Opaque (Word)` was then refused by
  `TestHandDeclarationsAgreeWithTheHost`. The acceptance harness failed on the old reference before the Go sections were
  written.

## Paid and bought

| | |
|---|---|
| compile time | image.oro 280 → 390 ms (serial, warm, 6 runs: the three sections' 2 loops and 8 calls); the target's load unchanged |
| run time | none measured: an acceptance program, its output the law |
| code size | the emitted Go 121 → 243 lines |
| proofs, refusals | the program's 78 operations and 12 loops all proven; no count of the check's corpus changed (acceptance programs are not in it) |
| compiler, language lines | none |
| declarations | image: `Gray`, `NewGray`, the companion's Set, SetGray, GrayAt, Bounds, Opaque, At, `Gray ⊆ Image`; color: `Gray`, new, Y, RGBA, `Gray ⊆ Color` |
| coverage | 1,695 → 1,705 of 2,285 names (image 14 → 22, color 3 → 5) |
| rule made less general | none |

## Not built

- `color.Model` and `Convert` (an interface value of a model, then `c.(color.Gray)`, a type assertion), NRGBA, Alpha,
  YCbCr and CMYK. Each waits for a program, the next by the same method.
- The decision's bound for a counter handed through nested loops.
