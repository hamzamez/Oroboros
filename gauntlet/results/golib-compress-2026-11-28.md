# golib-compress: flate, gzip, zlib, lzw, bzip2

2026-11-28. The Go library's seventeenth batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

| package | names | declared |
|---|---:|---:|
| `compress/flate` | 22 | 18 |
| `compress/gzip` | 21 | 20 |
| `compress/zlib` | 19 | 18 |
| `compress/lzw` | 13 | 4 |
| `compress/bzip2` | 3 | 3 |

**The algebra.**
- **A compressor is an injective code C : B* → B*, and its decompressor D a left inverse,
  D ∘ C = id.** The level changes C, never D ∘ C; a level outside [−2, 9] is an error, not a panic.
- **The Writer is lazy**: nothing is complete until Close writes the trailer.
- **The trailers are this library's own checksums**: gzip's is hash/crc32's IEEE checksum, zlib's
  hash/adler32's.
- **lzw's Order and literal width** must agree between the two ends; the width's domain [2, 8] is a
  `where`.
- **bzip2 is D alone**, since Go has no compressor for it; its empty stream, 14 bytes, decodes to
  nothing.

**The program** checks D ∘ C = id at four levels and through each codec, and that a bad level, a
non-gzip header and a corrupt bzip2 stream are refused.

Not declared:
- **gzip's Header fields**: a struct embedded in Reader and Writer.
- **The error types' struct literals**.
- **lzw's Reader and Writer types' Reset**: their values come back as io interfaces, so the
  concrete types are not reached.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `targets/go/compress/` five files, 210 lines |
| programs | `acceptance/compress.oro`; its reference in `golib_test.go` |
| emitted text changed | none |
| rules made less general | none |
| coverage | 59 packages, 1,893 names, 1,569 declared, 82.9% |
| owed | the Header's fields |
