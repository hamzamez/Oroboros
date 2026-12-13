# image/jpeg: a projection, and the flat block computed, 2026-12-13

By golib's method. And a module of declarations that no check had read.

## The algebra

A block of 8 × 8 samples is a vector and the cosine transform T an orthogonal change of its basis. Encode rounds each coordinate of T to a multiple of its step, 64 steps scaled by the quality;
Decode multiplies back and takes T⁻¹. So Decode ∘ Encode = T⁻¹ ∘ Q ∘ T with Q ∘ Q = Q: no identity, and nearly its own square.

**A flat block is its mean alone.** T of the constant c − 128 is (8(c − 128), 0, …, 0), one step s decides it, and what comes back is

    128 + ⌊(s·⌊8(c − 128)/s⌉ + 4)/8⌋,  clamped to [0, 255],  s = clamp(⌊(16·scale + 50)/100⌋)

halves of the first rounding away from zero, where scale is ⌊5000/q⌋ below quality 50 and 200 − 2q above. This is arithmetic, so the program computes it, and the host is asked.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/jpeg.oro` against `jpegReference`. Each of the 256 greys, encoded, decoded, and sent again:

| quality | step | as computed | kept | farthest moved | its own square |
|---|---|---|---|---|---|
| 1 | 255 | 256 | 9 | 16 | 256 |
| 10 | 80 | 256 | 27 | 5 | 256 |
| 25 | 32 | 256 | 65 | 2 | 256 |
| 50 | 16 | 256 | 129 | 1 | 256 |
| 75 | 8 | 256 | **256** | 0 | 256 |
| 90 | 3 | 256 | 256 | 0 | 256 |
| 100 | 1 | 256 | 256 | 0 | 256 |

**The formula is the host's on all 1,792.** At Go's default quality a flat grey comes back exactly, because its step is 8, the transform's own scale.

A textured 64 × 64 image: from quality 1 to 100 the bytes grow at each step, 512 to 2,641, and the squared error falls, 2,647,382 to 382. The header alone gives the size; three bytes of a
JPEG are no image, and a PNG's first four no header.

## What no check had read

The check of hand declarations against the host reads the modules a table names. `Rat` and `AddrPort`, added tonight to files the table has, were in none of its rows, so "agrees with the host"
said nothing of them; **40 declarations**, right as it turned out. `TestEveryHandModuleIsListed` asks it of every file now, and found four older ones: `go/os/Signal`, `go/image/color/Model`
and `go/unicode/SpecialCase`, each listed and agreeing, and `go/hash`, which declares types alone and needs no row.

## Paid and bought

| | |
|---|---|
| compiler, language, emitted text | nothing |
| declarations | image/jpeg, 5 names of 9 and its options; `image.Config` with its size, and gif's and png's `DecodeConfig` |
| the check | one test, 0.02 s, its fault a module no row names |
| coverage | 2,095 of 2,936 → 2,103 of 2,945 in 85 packages, 71.4% |

## Not built

- Colour: a flat colour goes through the luma and chroma transform first, each rounded; its law is the composition, when a program asks.
- FormatError and UnsupportedError as types.
