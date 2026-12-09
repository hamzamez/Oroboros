# image's NRGBA: premultiplication and the colours its retraction loses, 2026-12-09

**What it was.** The next step of golib's method in `image`, after golibgray-2026-12-09: the non-premultiplied colour and
image, `color.NRGBA`, `image.NRGBA`, and `color.RGBA64`, the premultiplied colour of 16-bit components.

**The algebra** (image/color's header).
- An NRGBA is (x, a) per component, unpremultiplied. `RGBA()` premultiplies it into 16 bits:
  π(x, a) = ⌊257·x·a / 255⌋, with alpha 257·a.
- `NRGBAModel` retracts a premultiplied colour: ν(p, A) = ⌊⌊p·65535 / A⌋ / 256⌋ for 0 < A < 65535. At A = 65535 it takes
  the high byte, and at A = 0 it gives the colour 0.

**ν ∘ π is not the identity, and the law says exactly where.**
- Since π ≤ 257·x·a/255, the quotient π·255/a is at most 257·x < 256·(x + 1), so ν reads back at most x.
- It reads back at least x exactly when π·255/a ≥ 256·x, that is, when π ≥ 256·x·a/255.
- π is the floor of 257·x·a/255, so the condition says that **x survives (x, a) iff the interval [256·x·a/255, 257·x·a/255]
  holds an integer**, which is 255·⌊257·x·a/255⌋ ≥ 256·x·a.
- The interval is x·a/255 long, so x survives whenever x·a ≥ 255, and always at a = 255.

The obvious guess, "x survives iff x = 0 or x·a ≥ 255", is wrong: x = 128 at a = 1 survives, because π = 129 and
ν = ⌊129·255⌋ / 256 = 128. An exhaustive run in Go, in the scratchpad, found the guess disagreeing with Go on 812 pairs and
the derived predicate on none.

## Measured: the program's laws, Go the oracle

`gauntlet/stdlib/acceptance/image.oro` gains three sections, and `imageReference` gains the same in Go. All of them run as
one loop over i ∈ 0..65535, with x = i mod 256 and a = ⌊i/256⌋: 65,536 calls of Go's `RGBA()`, `Set` and `NRGBAAt`.

| section | law | printed |
|---|---|---|
| premul | Go's `NRGBA.RGBA()` equals the language's `premul(x, a) = 257 * x * a / 255`, claimed in 0..65535 and proven | 65536 |
| retract | x read back after Go's retraction of Go's premultiplied value: the survivors, the derived predicate agreeing with Go on every pair with a ≥ 1, every survivor at a = 255 | 64643 65280 256 |
| clear | a model's Convert is the identity on its own type: an NRGBA (200, 100, 50, 0) set as itself keeps its components. The same colour premultiplied is 0, read back (0, 0, 0, 0) | 200 100 50 0 0 0 0 0 |

So 637 of the 65,280 pairs are lost. The program's 93 operations are all bounded and its 13 loops all proven to
terminate. The four counters carried by one loop are each bounded by its trips.

## What failed first

- **Measuring nothing.** The first exhaustive run converted an NRGBA by `NRGBAModel.Convert`, and every pair survived,
  65,280 of 65,280. A model's Convert returns its own type unchanged, so nothing was computed. The program's `clear` section
  now states that as a law. The run that measures goes through the premultiplied RGBA64, as an image's Set of another
  colour does.
- **The guess.** x·a ≥ 255 disagreed on 812 pairs. The derivation gave the interval.

## Paid and bought

| | |
|---|---|
| compile time | image.oro 390 → 430 ms (serial, warm, 6 runs) |
| run time | none measured: an acceptance program |
| code size | the emitted Go 243 → 314 lines |
| proofs, refusals | the program's 93 operations and 13 loops all proven; no corpus count changed |
| compiler, language lines | none |
| declarations | image: `NRGBA`, `NewNRGBA`, the companion's Set, SetNRGBA, NRGBAAt, Bounds, Opaque, At, `NRGBA ⊆ Image`; color: `NRGBA` and `RGBA64` (new, the four projections, RGBA), each `⊆ Color`; under image/color the colour NRGBA written by its path (ADR 0218), RGBA64 bare (no image RGBA64 is declared) |
| coverage | 1,705 → 1,717 of 2,285 (image 22 → 30, color 5 → 9) |
| rule made less general | none |

## Not built

- `Model` and `Convert` as values: their answer is a Color read back as its own type, a type assertion. NRGBA64, Alpha,
  YCbCr, CMYK and Paletted. Each waits for a program, by the same method.
- RGBA64 is bare under image/color. When `image.RGBA64` is declared, ADR 0218 refuses that bare use, and it is then written
  by its path: the rule's stability, a refusal and not a rebinding.
