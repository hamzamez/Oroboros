# Pictures, time, archives and compression, 2026-12-22

Sixteen packages of Go's library, by hand. Worker image of eight, branch `lib-image`.

## What is declared

Counted by `go run gauntlet/stdlib/coverage.go`. A name is one of Go's exported names.

| package | names | before | now | left |
|---|---|---|---|---|
| image | 211 | 45 | 209 | RegisterFormat; the type YCbCrSubsampleRatio |
| image/color | 47 | 16 | 46 | ModelFunc |
| image/png | 16 | 3 | 13 | EncoderBuffer, EncoderBufferPool; the type CompressionLevel |
| image/draw | 11 | 4 | 10 | the type Op |
| image/jpeg | 9 | 5 | 9 | |
| image/gif | 10 | 9 | 10 | |
| time | 138 | 119 | 124 | ten of a channel, AfterFunc; the types Duration, Month, Weekday |
| index/suffixarray | 7 | 6 | 7 | |
| compress/flate | 22 | 18 | 22 | |
| compress/gzip | 21 | 20 | 20 | the type Header |
| compress/zlib | 19 | 18 | 19 | |
| compress/lzw | 13 | 12 | 12 | the type Order |
| archive/zip | 43 | 20 | 36 | the seven of a registered compressor |
| archive/tar | 39 | 14 | 38 | the type Format |
| uuid | 13 | 9 | 12 | MustParse |

- **A type left is not a wall.** Eight of them are Go's named integers, held here as the integer they are, as time's Duration was before: the check against the host justifies no alias to a named integer.
  gzip's Header is a struct that Reader and Writer hold, and its fields are read and written on those two.
- MustParse panics where Parse answers an error, and is left out as regexp's and netip's are.
- Struct fields are not counted by Go's list. The pictures', the colours', the zip and tar headers', the gzip header's and the GIF's are declared too.

## The algebra of image

A picture is a function from a rectangle to colours. Each of the ten types a program writes is that function through one code: a model rounds a colour to the code, At reads it, Set writes
its rounding, and Pix is the table of the codes at PixOffset. So one template makes the ten modules. `TestAPictureIsItsCode` asks Go the laws, at points and colours of a fresh seed: the model is
idempotent, At after Set is the model's, another point is as it was, a store through a SubImage is the picture's, PixOffset is the place.

## The programs

| program | what needs it | checked against |
|---|---|---|
| `examples/image/avatar.oro` | image, image/draw's DrawMask, png's Encoder | Go's drawing under a mask counted in the test |
| `examples/image/flipbook.oro` | gif's EncodeAll, draw's FloydSteinberg | the frames Go draws, colour by colour |
| `examples/image/levels.oro` | jpeg, the planes of a YCbCr | a count of the lumas Go decodes |
| `examples/os/ziped.oro` | zip's Copy, FileInfoHeader, CreateHeader | the headers and stored bytes Go reads |
| `examples/os/tarls.oro` | tar's header and types | the headers written, three formats |
| `examples/os/zones.oro` | time's LoadLocationFromTZData | Go's Zone asked each half hour |
| `examples/io/objects.oro` | zlib's Resetter | a store written by the test |
| `examples/io/gzkeep.oro` | gzip's header | Go's reader; names that climb |
| `examples/lines/places.oro` | suffixarray's FindAllIndex | regexp's own search |
| `examples/lines/uuids.oro` | uuid's UnmarshalText and AppendText | digits written by the test |

Time's four decoders have no program, only a run of each and a test of what Go leaves in the cell. compress/lzw had nothing left but a type, and has none.

## What failed first

- `image.Rect` stated its sides for ordered ends alone, and the acceptance program gives them the other way round. It now states both orders.
- zones wrote a summer twice: past the file's table Go's ZoneBounds ends a piece at the new year. The program joins pieces of one clock.
- A test expected `EOF` of a reader put to an empty file. Go says `unexpected EOF`. The test was wrong.
- tarls's test was a chance: it cut an archive at 700 bytes and expected a failure, and where the first content was short the cut fell in its padding, which Go forgives. The contents are longer now.
- The cells' receivers were first written in parentheses, which the check refuses and the printer does not need.
- The check against the host had no word for a cell where Go takes a pointer to a value. The coordinator asked for the rule; it is a commit of its own, with a cell of another type, a cell of a
  pointer type and a value without `inout` refused, and a planted fault (`writtenCell`, `TestACellIsThePointerToItsValue`).

## Walls

1. **A function the host keeps**: RegisterFormat, ModelFunc, AfterFunc, and zip's seven, ten names. An arrow parameter is a function called during the call (callbacks-tier1-research.md §2.1, its L), and
   there is no word for a kept one, its E. **The compiler cannot refuse such a declaration: it believes it.** Tried on a copy of the targets, ModelFunc and AfterFunc both load and run, and with
   them two programs are wrong. `var n := 0; time.AfterFunc(1000000, fn() { n := 1 }); time.Sleep(20000000)` prints 0 where Go's closure writes 1. A model that reads `b[0]`, made at 1, answers 7 after the program writes 7. So
   they are not declared. A compressor also answers two values, and the program that gives one is refused: `a tuple of 3 is several values where one is wanted`.
2. **A type of the program's as a host's interface**: EncoderBufferPool and EncoderBuffer. A record given as a draw.Quantizer is refused, `a record where one value is wanted`. The same stops a program's own
   image.Image, draw.Drawer and tar.FileInfoNames, whose names are declared since the host has values of each but Quantizer.
3. **A channel**: Timer, Ticker, NewTimer, NewTicker, After, Tick and their Stop and Reset. A timer is of no use without a receive, which is Go's operator and no package's name (concurrency-research.md, ADR 0081).
   Tried on the copy, `<-${c}` declared as a blocking host operation runs and waits as it should. Whether to declare it is hamza's.
4. **A package imported for its effect**: image.Decode knows a format only where the program calls something of that format's package. Without, a GIF is `image: unknown format`. No name is stopped.

## Compiler faults, reported and not touched

- **A window that is not one**: a table answered by a `pure` call on a host object was read as a value of its own. With image's Pix declared pure, a program that held `p = Gray.Pix(m)` and wrote
  7 by SetGray printed 7 for `p[0]`. The coordinator has it. Here every table that is a field is declared not pure, which is right either way.
- **A choice of a value of an interface and one inside it**: `if c { p[k] } else { color.Transparent() }`, p a table of color.Color, is emitted as a color.Alpha16 and Go refuses the file: `cannot use v0[v3] (variable of interface
  type color.Color) as color.Alpha16 value`. With the Color a call's result, the IR's verifier refuses it: `W5: %2 is go/image/color.Color and flows into (if …)'s result, which is go/image/color.Alpha16`. The arms the
  other way round run. No wrong answer. `flipbook` writes the table's last entry instead.

## Paid and bought

- Bought: 269 more names, and ten programs that check their package.
- Refusals changed: none of the compiler's. One rule of the check against the host is wider, by a cell.
- Proofs: avatar 31 of 31 operations, flipbook 10, levels 38, ziped 19, gzkeep 4, places 11, all proven. The loops of tarls, zones and uuids are not proven to end: each reads until its input does.
- Not measured: compile time, the programs' speed beside Go's, and memory. No file of the compiler changed.

## What was not done

- No whole check was run, and no whole suite: only the tests named here, the hand check, the acceptance programs of these packages, and shrink, unzip and tarc.
- `examples/` has new programs, so the check's emission baseline and the counts the documents quote will move at the merge.
- A FileMode made of an integer is not io/fs's here, so zip's SetMode takes a mode some file has.
