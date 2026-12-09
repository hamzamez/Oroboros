# A Go array at a host's boundary: a table of a fixed length (2026-12-09)

hamza (2026-12-09), on the question why twelve Go templates still wrap a call in a closure: "Yes, research note then build".
The closures are `func(a [64]byte) []byte { return a[:] }(sha512.Sum512(${data}))` and its kind, in md5, sha1, sha256 (2),
sha3 (4) and sha512 (4). The set of tables of a fixed length was set to wait for a trigger on 2026-12-08
(set-aside-2026-12-08 §2), and this is the trigger, at a host's boundary.

## 1. The set and its representation

F_n(V) = {t ∈ Array(V) : len(t) = n} = [0, n) → V, ADR 0061's separation. Go has a type whose values are exactly its
elements: the array `[n]E`, with E representing V. The abstraction d : [n]E → F_n(V), d(a) = a[:], the table whose entry k is
a[k], is a bijection. Its inverse is Go's conversion from a slice, `[n]E(t)`, total on F_n(V) and a panic on a shorter table.
So `[n]E` is a representation (H, d) of F_n(V) (ADR 0083), and at a boundary the declaration fixes H, because the host was
compiled against it (hosttype-2026-11-27). Where the boundary meets the interior, whose carrier is the slice `[]E` ρ gives
every table, the value is converted by d or d⁻¹.

## 2. Why the closure, and what replaces it

Go slices only an addressable array, and a call's result is not one: `sha512.Sum512(x)[:]` does not compile. The closure binds
the result to a parameter, which has an address. The printer already does that work for a call of several results: it
receives each component in the host's type, `vh := f(x)`, and converts it after, `v := int(vh)`, since Go converts no
component of such a call (hosttype). An array result is the same pattern, `vh := sha512.Sum512(x); v := vh[:]`, the binding
giving the array its address. No closure, and the conversion is the printer's, written once.

**A parameter needs no new mechanism.** d⁻¹ is a Go expression, so the template writes `[32]uint8(${seed})`. The declaration
owes `where len(seed) == 32`, the claim that makes d⁻¹ total, decided at each call as any `where` is (ADR 0028).

## 3. How a declaration states it: in its template, in Go's own words

The template is a term over the host's operations (ADR 0089), and d is one of them: `[:]`. So the declaration writes what the
call means, `sha512.Sum512(${data})[:]`, the table the array is. This is Go's own expression, invalid only because a call's
result has no address. The printer realizes it in Go's grammar: for an array-valued call e, `e[:]` is `v := e; v[:]`, received
and sliced (`ir/golang`, the call's single-result case). d⁻¹ at a parameter is Go's `[n]E(${t})`, an expression already. The
declaration keeps its result's set as the table it is, `(r ∈ Array(0..255)) ensure len(r) == 64`, the fact the prover reads.

**Why not a set constructor** `set array(N, A) = host "[${N}]${A}"` beside `Array(A)` and `Map(K, V)`, named as the result's
set: it would have brought a new kind of type into the declarations and the IR, only for the printer to convert at a boundary.
The template already says the conversion, in the host's language, where ADR 0190 asks a representation to be stated once.

On the other hosts the question does not arise. JavaScript's typed arrays and the JVM's arrays carry their lengths, so a
declaration there states `ensure len(r) == n`, as today. C's fixed array in a struct is ADR 0136's inline array `f[N]`,
already built.

## 4. What it is not

- **Not finding 306's remainder.** A set of tables of a fixed length as a record's component, with its zero pointwise, is the
  language's own set at a record. No program has asked for it, and it waits (set-aside-2026-12-08 §2). This note gives the
  set a host representation at a boundary only. The program never holds an array; it holds the table.
- **Not a new kind of value.** On Go the interior's carrier is the slice, as for every table. An array lives only between
  the call and its conversion.

## 5. The build (2026-12-09)

1. `ir/golang`: a call whose template ends in `)[:]` is received into a variable and sliced there. Planted:
   `PlantArraySliceUnbound`, the slice of the call printed as written, which Go refuses.
2. The twelve templates written as what they mean, `sha512.Sum512(${data})[:]`: md5, sha1, sha256 (2), sha3 (4),
   sha512 (4).
3. `rand.NewChaCha8` and `ChaCha8.Seed` declared, each converting its seed by `[32]uint8(${seed})` and owing
   `len(seed) == 32`. The host copies the bytes, so `ensure seed' == seed` (ADR 0191).
4. Two closures the compiler expresses already became plain calls, `time.ParseDuration(${s})` and `${self}.Date()`, their
   components converted by the printer (hosttype). The floor-mod's closure stays: no program reaches it (ADR 0182), and its
   expression form would overflow past 2⁶².
5. The witness, `cmd/build`'s `TestAnArrayResultIsSlicedWhereBound`: the call bound and sliced with no closure, SHA-256("abc")
   32 bytes from 0xba, ChaCha8 from the seed 0..31 printing what Go's own program prints (12537355132343524571 60), and a
   seed of 31 bytes refused for its length.
