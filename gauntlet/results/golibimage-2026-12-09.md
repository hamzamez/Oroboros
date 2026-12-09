# image, image/color and image/png: a Mandelbrot set written as a PNG

Assessment-2026-12-08b's item 2, further Go packages by golib's method: a program that needs a package first, the package's
algebra, exactly the declarations the program calls, written by hand and checked against the host, and an acceptance program
whose sections are the laws, Go's own program for them the oracle. The package was chosen by a program. The coverage tool's
remaining L names in the packages already begun are residue (state serialization, `unicode`'s tables, JSON's reflection),
and the first package with no file a real program needs is the image: draw something and write it.

## The algebra (each file's header)

- **image/color**: a colour of RGBA is an element of B⁴, B = 0..255, its components the projections and Go's composite
  literal the pairing (`color.Of`). Color reads any colour as four 16-bit premultiplied components, and on RGBA that is the
  embedding x ↦ 257·x, injective.
- **image**: an image is a function from a rectangle of ℤ² to colours. `Rect` is a box's canonical form, its corners ordered.
  An RGBA image is that function as a table, its pixel at 4·((y − y₀)·Dx + (x − x₀)). SetRGBA and RGBAAt are a store and a
  read, McCarthy's read over write, and outside the box the function is extended by 0.
- **image/png**: a code E from images to bytes, and Decode its left inverse on E's image up to the colour model.

## What was built

- `targets/go/image/color.oro`: `RGBA` and `Color`, `Of`, the four projections, `RGBA()` on both, `RGBA ⊆ Color`.
- `targets/go/image.oro`: `Rectangle` (`Rect`, `Dx`, `Dy`, `Empty`, `Eq`), `RGBAImage` (`NewRGBA`, `SetRGBA`, `RGBAAt`,
  `Bounds`, `Opaque`, `At`), `Image` (`Bounds`, `At`), `RGBAImage ⊆ Image`.
- `targets/go/image/png.oro`: `Encode` and `Decode`.
- `gauntlet/stdlib/acceptance/image.oro`, its four sections the laws: rect, store, embed, png. The last draws a 48 × 32
  Mandelbrot set in integer fixed point (s = 4096), encodes it, decodes it, and compares every pixel by its colour. Its oracle
  is `imageReference` in golib_test.go, and it is registered in the acceptance table.

## What failed first

- **A name the module tree forbids**: `image/color` is `image`'s child (ADR 0166), and its `RGBA`, the colour, may not
  shadow a type `image` names (theories.md §3.4). Go's `*image.RGBA` is `RGBAImage` here, and the colour keeps the host's
  name. Every image type of Go's shares its name with a colour model (`Alpha`, `Gray`, `NRGBA`, `RGBA64` …), so the rule
  will meet each one.
- **An axiom is a view, checked**: `RGBAImage ⊆ Image` was refused until `RGBAImage` declared `At`, Image's method.
- **A header's range takes literal ends**: `cx ∈ -2 * s..s` was "not a type"; written `-8192..4096`.

## What was measured

- The acceptance program on Go: every law holds. Its output and the host's agree: `3 2 true true`, `10 20 30 255 0 0 0
  false`, `257 32896 65535 0`, `true 48 32 true`. Its compile proves all 29 integer operations and its 5 loops, the escape
  time's among them.
- Coverage: the three packages enter the tool's universe at 13 of 274 names (image 8 of 211, image/color 3 of 47, image/png 2
  of 16). The whole is 1,675 of 2,257 names in 55 packages, 74.2%, where it was 1,662 of 1,983 in 52, 83.8%. The fall is the
  universe's growth, not a loss.

## Paid and bought

- **Language and compiler**: nothing changed; declarations only.
- **Declarations**: three files, 13 names, each checked against Go by the tooling step.
- **Programs**: one acceptance program, 80 lines, the language's first image.
- **Compile time, run time, proofs, emitted text**: none changed for any other program.
- **Rules made less general**: none.

## Not built

- The other image types and their models (`Alpha`, `Gray`, `NRGBA`, `RGBA64`, `Paletted`, `YCbCr` …): each the same algebra
  over its colour model, and each to be named past the shadowing rule. Waiting for a program that asks.
- `Pix`, `Stride` and `PixOffset` as a table the program reads, which would draw an image without a call a pixel. That is a
  borrow of the host's buffer (cause C).
- `draw`, `gif` and `jpeg`; the Encoder's compression level; `DecodeConfig`.
- The coverage tool credits a declaration by its Go name, so `RGBAImage`'s methods are not counted as `RGBA`'s. Owed: the
  tool reading a module's host type.
