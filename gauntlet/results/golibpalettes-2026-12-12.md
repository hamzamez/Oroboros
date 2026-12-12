# image/color/palette: a product, and a bijection of four digits, each table its formula, 2026-12-12

**What it was.** Go's two fixed palettes, declared whole (two variables), so that a program quantizes by them as golibpalette's
`color.Palette` does.

**The algebra** (palette.oro's header).
- **WebSafe is a product**, {0, 51, …, 255}³, its n-th colour n's digits in base 6. **The nearest colour of a product is found
  channel by channel**: the distance is a sum over the channels, and the least of a sum of terms of independent variables is the sum
  of their least. So Index is 36·near(r) + 6·near(g) + near(b), near(x) = ⌊(x + 25) / 51⌋, unique because 51 is odd.
- **Plan9 is a bijection of {0..3}⁴ with 0..255**, a hue of 4×4×4 and one of 4 shades, at 16·(4r + v) + (4g + b + v − r) mod 16.
  Its inverse is arithmetic on the index, so the table is a formula, and the colour is the cube's point scaled to its shade.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/palette.oro`, and `paletteReference` in golib_test.go, which checks Go's tables against the loops that
generated them.

| law | printed |
|---|---|
| **definition**: WebSafe's 216 colours and Plan9's 256, each its formula's | 216 216 256 256 |
| **retraction**: each colour of either is its own nearest, at its own index, so neither repeats one | 216 256 |
| **product**: Index over 16³ colours is the three channels' nearest | 4096 |

46 of 46 integer operations are proven, and 3 of 3 loops. It compiled and printed its lines the first time.

## What failed first

- **The hand check had no host file to read.** The survey generates functions and no variables, so a package of variables alone has
  no file, and the check failed on it. Every name of such a package is checked against Go's manifest, as any package's variable is;
  the check knows the package by that manifest (variables, no function, type or constant). `TestAPackageOfVariablesIsChecked`: the
  declaration as written passes, another variable's template and another type are caught.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program alone; no corpus program changed |
| compiler, language lines | none; the hand check 80 lines, its test among them |
| declarations | Plan9, WebSafe, each a table of `color.Color` |
| coverage | 1,959 of 2,789 → 1,961 of 2,791 (image/color/palette joins, 2 of 2) |

## Not built

- Nothing of the package.
