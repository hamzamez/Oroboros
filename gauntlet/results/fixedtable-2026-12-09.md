# A Go array at a host's boundary: a result in Arrayₙ sliced by its set, no closure

hamza (2026-12-09), asking why twelve Go templates still wrapped a call in a closure, then "research note then build"; and
after the first build, "isn't our type system capable of expressing the constant arrays?", then "go ahead, follow the algebra
where it leads". The note is [fixedtable-research](../../docs/fixedtable-research.md). Arrayₙ(V) is the set of tables of
length n.

## What it is

A Go function returning `[64]byte` returns a table of a fixed length, Array₆₄(B) = {t ∈ Array(0..255) : len(t) = 64}. Go's
array is a representation of that set: d(a) = a[:] is a bijection onto it, and its inverse is Go's conversion `[64]byte(t)`,
total on Array₆₄(B). The templates had written d as a closure, `func(a [64]byte) []byte { return a[:] }(sha512.Sum512(x))`, because Go
slices only an addressable array and a call's result is none. The closure's parameter was the address.

Now the declaration states the host's call as it is, `sha512.Sum512(${data})`, and its result's set,
`(r ∈ Array(0..255)) ensure len(r) == 64`, which it stated already. The printer reads the set (`Prim.ResultLength`) and
converts by it: the call received into a variable and sliced, `vh := sha512.Sum512(x)`, `vh[:]`. That is the same receipt the
printer writes to convert each result of a several-result call (hosttype-2026-11-27), where it reads the declared integer
set. `v[:]` converts either Go representation of Arrayₙ, slicing an array and the identity on a slice, so the set alone
decides it, whatever type the host gives. A parameter's d⁻¹ is an expression already, so
`NewChaCha8`'s template is `rand.NewChaCha8([32]uint8(${seed}))`, and its `where len(seed) == 32` makes the conversion total
at each call.

## What failed first

- **The first build keyed the conversion on a template's text** (44cda93f, replaced the same day). The templates were
  written `sha512.Sum512(${data})[:]`, and the printer bound any call whose template ended in `)[:]`. hamza asked whether
  our type system could not express the constant arrays. It can, and the declarations already did: `ensure len(r) == 64` is
  the claim r ∈ Array₆₄. The pattern broke two rules, a template stating the host's call as the host gives it and a
  conversion decided by the declared set (hosttype), and its fault would be silent, a template that happens to end so
  rewritten. Now the set decides, and the plant reads no length.
- The note's first design was a set constructor `go.array(N, A)` named as the result's set. Reading the plumbing showed it
  would bring a new kind of type into the declarations and the IR only to convert at a boundary, which the template already
  says in the host's language. The note records it under "Why not".
- `NewChaCha8` was refused at first: an impure call taking a table must say what it does to it (ADR 0191). The host copies
  the seed into its array, so `ensure seed' == seed`.

## What was measured

- The crypto and hash acceptance programs, whose digests are compared with Go's: unchanged output.
- The time acceptance program, through `ParseDuration` and `Date` now plain calls: unchanged.
- The witness: the declarations' lengths read (sha256 32, sha512 64, md5 16, `strings.Fields` none) and their templates the
  host's calls; the emitted Go binds the call (`d…h := sha256.Sum256(…)`) and has no closure; SHA-256("abc") handed to
  `hex.EncodeToString` prints ba7816bf…15ad. Under `PlantResultLengthUnread` the array reaches `hex.EncodeToString` and Go
  refuses it; ChaCha8 from the seed 0..31 prints 12537355132343524571 60, Go's own program's line; a seed of 31 bytes is refused,
  `len(seed) == 32` the reason.
- The corpus: emission byte-identical; no program in it calls a digest.
- The survey of Go's API: 87.8% declarable and 60.5% usable before, 88.2% and 61.0% after, every `[N]T` now a table.

## The tooling, two premises gone

- **The survey spelled no array**: "A fixed-size array is not a slice and has no length in our sense." Now `[N]T` is a table
  of its element's set where its element is nameable. A result is declared as the hand files declare it, `(r ∈ Array(E))
  ensure len(r) == N` with the host's call as its template (`jdecl.Fn` gains `Ensure`), and an argument's template is Go's
  conversion `[N]T(…)`. Twelve exemptions ("a fixed-size array result … which the survey cannot spell, declared as its
  slice") became stale, which the checker said, and were removed.
  An argument converted by `[N]T(…)` now carries `where len(x) == N`, the conversion's domain, so the generated
  `rand.NewChaCha8` states what the hand one does. A struct field of array type joins its constructor: `syscall.IPMreq`
  gets one (`[4]uint8` twice). Planting nothing, the first run found a false type. Go's manifest writes `MemStats.BySize`'s
  element, an anonymous struct, as the bare word `struct`. `classify` read that as a named type, and the survey declared
  `set runtime_struct = host "runtime.struct"`. A bare `struct` is now the anonymous struct it is, and the constructor
  leaves `BySize` zero. The published counts moved, each re-pinned: declarable 4,331 → 4,351, usable 2,983 → 3,007,
  constructors 460 → 461, primitives 5,279 → 5,300; the host types a program can obtain stay at 566.
- **A named integer result needed `int(…)` in its template** (`underlyingResult`): true before hosttype-2026-11-27, when the
  closure was the conversion. The printer converts every result declared as an integer range, so the rule now decides the set
  alone, the declared range inside the named type's. Its planted mistake, `Month` declared a string, is still caught.

## Paid and bought

- **Emitted text**: every Go program calling a digest's `Sum…` binds the call and slices it, two lines for the closure's
  one.
- **Run time**: none measured; the closure was one Go inlines, and the two forms are the same work.
- **Compiler lines**: `emit/arraylen.go` +49 (`ResultLength`); `ir/golang` +18; the survey +50 (`arrayType`, its uses,
  the `where` and the `ensure`), `jdecl` +4; the checker −8; declarations: the twelve templates the host's calls (their
  closures removed), `time` two, `math/rand/v2` +12 (ChaCha8).
- **Coverage**: `NewChaCha8`, `ChaCha8.Seed`, `ChaCha8.Uint64` and the type declared, which the file had set aside as "an
  argument the survey cannot spell".
- **Rules made less general**: none.

## Not built

- The language's own set of tables of a fixed length, at a record's component with its zero pointwise (finding 306's
  remainder): still no program asks.
- The floor-mod's closure stays (no program reaches it, ADR 0182), and so does `go.text`'s (owed since golibos).
