# A Go array at a host's boundary: a table of a fixed length (2026-12-09)

hamza (2026-12-09), on the question why twelve Go templates still wrap a call in a closure: "Yes, research note then build".
The closures are `func(a [64]byte) []byte { return a[:] }(sha512.Sum512(${data}))` and its kind, in md5, sha1, sha256 (2),
sha3 (4) and sha512 (4). The set of tables of a fixed length was set to wait for a trigger on 2026-12-08
(set-aside-2026-12-08 §2), and this is the trigger, at a host's boundary.

Notation: Arrayₙ(V) is the set of tables of length n. (A first draft wrote it Fₙ, which reads as the floating-point set `F64`.)

## 1. The set and its representation

Arrayₙ(V) = {t ∈ Array(V) : len(t) = n} = [0, n) → V, ADR 0061's separation, and Array(V) = ⋃ₙ Arrayₙ(V). A table's
length is a value, not part of its set unless a claim says so: a declaration's `ensure len(r) == 64` is the claim r ∈
Array₆₄(V), and a parameter's `where len(t) == 32` the claim t ∈ Array₃₂(V).

Go represents the two sets by two types. The slice `[]E` carries its length at run time and represents Array(V), so it is the
carrier ρ gives every table. The array `[n]E` has its length in its type and represents Arrayₙ(V) alone. The abstraction
d : [n]E → Arrayₙ(V), d(a) = a[:], the table whose entry k is a[k], is a bijection. Its inverse is Go's conversion from a
slice, `[n]E(t)`, total on Arrayₙ(V) and a panic on a shorter table. So `[n]E` is a representation (H, d) of Arrayₙ(V)
(ADR 0083), and at a boundary the declaration fixes H, because the host was compiled against it (hosttype-2026-11-27). Where
the boundary meets the interior, the value is converted by d or d⁻¹.

## 2. Why the closure, and what replaces it

Go slices only an addressable array, and a call's result is not one: `sha512.Sum512(x)[:]` does not compile. The closure binds
the result to a parameter, which has an address. The printer already does that work for a call of several results: it
receives each component in the host's type, `vh := f(x)`, and converts it after, `v := int(vh)`, since Go converts no
component of such a call (hosttype). An array result is the same pattern, `vh := sha512.Sum512(x); v := vh[:]`, the binding
giving the array its address. No closure, and the conversion is the printer's, written once.

**A parameter needs no new mechanism.** d⁻¹ is a Go expression, so the template writes `[32]uint8(${seed})`. The declaration
owes `where len(seed) == 32`, the claim that makes d⁻¹ total, decided at each call as any `where` is (ADR 0028). An integer
parameter's conversion, `uint64(${x})`, is written in its template the same way.

## 3. What decides the conversion: the declaration's set

The declaration states the host's call as the host gives it, `sha512.Sum512(${data})`, and its result's set,
`(r ∈ Array(0..255)) ensure len(r) == 64`, Array₆₄(B). The printer reads that set (`Prim.ResultLength`, a conjunct
`len(result) = n` of the ensure with n a constant) and converts by it, as it reads `q.Results[i]` to convert an integer
component. It need not know which Go type the host gives. Go has two representations of Arrayₙ(V), `[n]E` and a slice of
length n, and `v[:]` converts either to the table: it slices an array and is the identity on a slice. So the set alone decides
the conversion, and the rule is sound whatever H is.

**The first build had it wrong**, and hamza asked: "isn't our type system capable of expressing the constant arrays?" It
wrote `[:]` into the template, `sha512.Sum512(${data})[:]`, and the printer looked for a template ending in `)[:]`. That
broke two things. The template no longer stated the host's call as the host gives it, and a pattern in a template's text stood
in for the set the declaration already claims. The fault of such a rule is silent: a template that happens to end so is
rewritten, and one written otherwise is not. It shipped as 44cda93f and was replaced the same day.

**Why not a set constructor** `set array(N, A) = host "[${N}]${A}"` beside `Array(A)` and `Map(K, V)`, named as the result's
set: it would name Go's type, a host's representation, where the declaration's set is the language's. Arrayₙ(V) is already
stated, by the claim, and the language need not name a host's array to decide the conversion.

On the other hosts the question does not arise. JavaScript's typed arrays and the JVM's arrays carry their lengths, so a
declaration there states `ensure len(r) == n`, as today. C's fixed array in a struct is ADR 0136's inline array `f[N]`,
already built.

## 4. What it is not

- **Not finding 306's remainder.** A set of tables of a fixed length as a record's component, with its zero pointwise, is the
  language's own set at a record. No program has asked for it, and it waits (set-aside-2026-12-08 §2). This note gives the
  set a host representation at a boundary only. The program never holds an array; it holds the table.
- **Not a new kind of value.** On Go the interior's carrier is the slice, as for every table. An array lives only between
  the call and its conversion. Whether ρ should hold a table proven of a constant length as `[n]E` inside a program is a
  representation's choice, to be measured (ADR 0008): an array cannot escape and reads at constant indices need no check,
  but Go copies it at every assignment and call.
- **Not the parameters' conversions moved.** By the same algebra d⁻¹ at a parameter is the printer's too, and about 80
  integer conversions in `targets/go`'s templates write it there. In Go a conversion of an argument is an expression, and the
  generated and hand declarations agree, so nothing is wrong. Moving them waits until the printer needs a parameter's host type.

## 5. The build (2026-12-09)

1. `emit`: `Prim.ResultLength`, n where the declaration's ensure states `len(result) = n`. Planted: `PlantResultLengthUnread`,
   no length read, so the array reaches a host that takes a slice and Go refuses it.
2. `ir/golang`: a call whose single result is in Arrayₙ is received into a variable and sliced there.
3. The twelve templates the host's calls as they are, `sha512.Sum512(${data})`: md5, sha1, sha256 (2), sha3 (4), sha512 (4).
4. `rand.NewChaCha8` and `ChaCha8.Seed` declared, each converting its seed by `[32]uint8(${seed})` and owing
   `len(seed) == 32`. The host copies the bytes, so `ensure seed' == seed` (ADR 0191).
5. Two closures the compiler expresses already became plain calls, `time.ParseDuration(${s})` and `${self}.Date()`, their
   components converted by the printer (hosttype). The floor-mod's closure stays: no program reaches it (ADR 0182), and its
   expression form would overflow past 2⁶².
6. The survey states what the hand files state: an array result `(r ∈ Array(E)) ensure len(r) == n`, the template the host's
   call, an array argument `[n]E(x)` with `where len(x) == n`.
7. The witness, `cmd/build`'s `TestAnArrayResultIsSlicedByItsSet`. It checks the declarations' lengths (sha256 32, sha512 64,
   md5 16, `strings.Fields` none) and their templates, the host's calls. The call is bound and sliced with no closure, and
   SHA-256("abc") handed to `hex.EncodeToString` prints its hex. ChaCha8 from the seed 0..31 prints what Go's own program
   prints (12537355132343524571 60), and a seed of 31 bytes is refused for its length.
