# Go's numbers, generators, hashes and what is left of images, sort and maps, 2026-12-23

One worker of four that were given Go's standard library to finish. Go is 1.27.5. The compiler was not changed.

| package | names | declared before | declared now | not declared |
|---|---|---|---|---|
| math/big | 171 | 71 | 152 | 19: `Format`, twice, and `Scan`, three times; `Int.Divide`, as `DivideOf`; `Float.Int` and `Rat`, as `IntOf` and `RatOf`; five readers that write the number they are a method of; `Bits`, `SetBits`, `Word`; the types `Int`, `RoundingMode`, `Accuracy` |
| math/rand | 40 | 0 | 38 | `Shuffle`, `Rand.Shuffle` |
| math/rand/v2 | 59 | 45 | 57 | `Shuffle`, `Rand.Shuffle` |
| math/cmplx | 27 | 0 | 27 | |
| hash/maphash | 20 | 15 | 20 | the count says 18: it does not see a set with a parameter, `Hasher(E)` |
| hash | 5 | 4 | 5 | |
| container/heap | 6 | 0 | 0 | all: a wall |
| sort | 37 | 34 | 34 | `Slice`, `SliceStable`, `SliceIsSorted` |
| slices | 40 | 33 | 33 | five take an `iter.Seq`; `Grow`, `Clip` |
| maps | 10 | 6 | 6 | `Collect`, `Insert`, `Copy`, `DeleteFunc` |
| image | 211 | 209 | 209 | `RegisterFormat`; the type `YCbCrSubsampleRatio` |
| image/color | 47 | 46 | 46 | `ModelFunc` |
| image/draw | 11 | 10 | 10 | the type `Op` |
| image/png | 16 | 13 | 13 | `EncoderBuffer`, `EncoderBufferPool`; the type `CompressionLevel` |

The counts are `gauntlet/stdlib/coverage.go`'s. `Int` is declared as the language's integer. A type of Go's that is a named integer (`RoundingMode`, `Op`) is held as its integer, and its constants are declared: no wall.
`N` of math/rand/v2 is generic and is declared at `int`.

## The programs

Each has a test in `cmd/build` that builds it, runs it and compares with Go or with the definition.

- `examples/num/exp.oro`: e^x to any number of digits, every one certain. Each operation is done twice, rounded down and rounded up, and the precision is doubled until both ends print alike (math/big's Float).
- `examples/num/visits.oro`: a load of visits by Zipf's law. The generator's state is kept in a file, and two runs with it are one run (math/rand/v2).
- `examples/lines/shuffle.oro`: the lines of a text through a seed's permutation, or some of them (math/rand).
- `examples/num/response.oro`: a digital filter's gain and phase at each frequency (math/cmplx). The test puts a wave through the filter in Go, with no complex number, and measures what comes out.
- `examples/lines/about.oro`: about how many different lines there are, by 4,096 registers (hash/maphash).

`cmd/build/testdata/golib-math/` has four more that call the other names one after another: `big`, `rand`, `cmplx`, `hash`. The two generators with a seed give Go's own sequences.
No program needed `hash.XOF`, `Comparable` or `WriteComparable`: they are called in `hash.oro` alone.

## Complex numbers

`go.complex128` was already an opaque type of the host's, for strconv, and it suffices for the whole of math/cmplx with no new notation. A program makes one of two doubles, passes it, keeps it as a loop's state, takes it apart,
and does Go's arithmetic by name, ``go.`c*`(z, w)``, four functions added to `targets/go/builtin.oro`. It does not write a complex literal or an operator between two, the compiler folds none, no claim speaks of its parts,
its `==` is not declared, and no other target has the type. A table of them was not tried.

## What failed first

- `Int.Divide` was declared with its two fresh numbers. The check of a fresh receiver reads an out parameter first or last, and here one stands in the middle. It is `DivideOf`, exempt with that reason.
- `Perm`'s first declaration said only its length, so a program had to test what it read before indexing with it. It now promises that every value is a place, on Go's own sentence, in both packages.
- A bare `Rand` in math/rand/v2 became two scopes' name once math/rand was declared, and is written by its path (ADR 0218).
- The survey declares no complex number, so the hand check has no row for math/cmplx. `TestCmplxDeclaresGosFunctions` reads Go's source instead and compares every function's types and its call, with four planted faults.
- `response` first separated its two lists by `/`, which Git Bash rewrites into a path. It is `:`.

## Bugs of the compiler, none mended here

1. **A λ reads the buffer that its own call is writing, and what is proven of it is what was true before.** With the declarations as they were, this is accepted and panics, `index out of range [-2]`:

   ```oro
   use go/fmt
   use go/slices
   use go/cmp
   export fn main() {
       var t := array { 3, 1, 2 }
       u = array { 10 }
       slices.SortFunc(t, fn(a, b) { if u[t[0] - 3] == 10 { cmp.Compare(Int)(a, b) } else { 0 } })
       fmt.Println(t[0], t[1], t[2])
   }
   ```

   `t[0]` is taken to be 3 inside the λ, and by then the host has moved it. Nothing need be out of range for an answer to depend on the host's algorithm: with `if t[0] == 3 { … }` in place of the lookup the program prints `1 3 2`.
   Either such a read is refused, or the λ knows of a lent buffer only what is true of all its states.
2. **A map given to a call that may write it is not refused, where a table is** (ADR 0191). With a declaration `fn Zap(m ∈ Map(String, Word)) () { host stmt "clear(${m})" }`, `m = one("a"); maps.Zap(m); fmt.Println(len(m))`, where
   `one` answers a map, compiles and prints 0; the same of a table is refused, *argument 1 … is a table the call may write*. No declaration in `targets/` was found that reaches it. It is why `maps.Copy` was not declared as a function that takes its map.

Two claims in others' files that Go does not support, seen while reading, with no wrong answer made of them: `MarshalBinary` of `SHA3` and `SHAKE` in `targets/go/crypto/sha3.oro`, and `MarshalText` of `LevelVar` in
`targets/go/log/slog.oro`, are `pure` and read a state that changes.

`TestHandDeclarationsAgreeWithTheHost/go/database/sql` fails: *the survey declares nothing in go/database/sql/Null, so nothing is checked*. The module came with 3f2205f7, before this work, and seems to need an exemption in its row; it was not run on the commit this branch began at.

## Walls

1. **A method the host calls on the program's value.** `heap.Interface`, and so `Init`, `Push`, `Pop`, `Remove` and `Fix`; a program's own `rand.Source`, `maphash.Hasher`, `png.EncoderBufferPool`. A record of functions given as one is
   `a record where one value is wanted`. No type of Go's library that a program could hold is a `heap.Interface`, so the package has no file.
2. **A λ that writes a table, called in an order the host does not state.** `Shuffle`, four names: ``the function given to `go/math/rand`.Shuffle writes a place, and the host does not promise the order of its calls (ADR 0143)``. A
   program shuffles through `Perm`.
3. **A λ that reads the slice its host is permuting.** `sort.Slice` and its two kin. A declaration over `Array(Word) inout` is now accepted, runs, and sorts twenty numbers rightly, but it rests on bug 1, so it is not made. The places of a
   table have no set in an arrow either: `0..n - 1` there is `no set a claim can state`, and the λ would test each place it is given.
4. **A function given to a host that answers two values.** `image.RegisterFormat`, whose functions answer an image or an error. With `result.Result(Image, error)`: `a value of result.Result is several values where one is wanted`. With
   the pair: ``a claim has one result, `(r ∈ R)` ``. No document speaks of it.
5. **A function the host keeps that must be pure.** `color.ModelFunc` can be declared now and runs (ADR 0267). But a Model's `Convert` is pure, and a model of a function that prints printed nothing where its answer was not used. The arrow would be
   `pure`, and ``a claim's marker is `ordered` or `calls K`, not "pure"``.
6. **An `iter.Seq` as a value**, decided (golibseq-2026-11-29): five of slices, two of maps.
7. **A map lent to a host that writes it**: `maps.Copy`, `DeleteFunc`: `an in-place result is argument 1, which is no buffer`.
8. **`fmt.State` and `fmt.ScanState`**, `Format` and `Scan` of math/big's types: only fmt makes one, for a method it calls.
9. **A method that writes the number it is of, and answers an error**: `UnmarshalText`, `UnmarshalJSON`, `GobDecode` of `Int` and `Rat`. A number is a value here, so the call would answer the number beside the error, which the rule of
   a fresh receiver (ADR 0219) cannot read. `SetString` and `Rat.SetString` are what a program calls.

`Bits`, `SetBits` and `Word` share a number's storage, which a value has not. `Grow` and `Clip` are about room past a slice's end, which a table has not.

## Paid and bought

- **Bought**: 164 names, five programs, one compiler bug that a shipped declaration reaches and one that none does.
- **Emitted text**: the programs under `examples/` and `gauntlet/stdlib/acceptance/` that name math/big, math/rand, hash or image/color were emitted for Go with the declarations of e00573a9 and with these. The 25 that emit with both, `about`
  among them as it calls only older names, are byte for byte the same. The rest of the corpus was not compared.
- **Compile time and run time**: not measured.
- **Not done**: a complex table; `Float` against the speed of a program by hand; a program for `hash.XOF`.
