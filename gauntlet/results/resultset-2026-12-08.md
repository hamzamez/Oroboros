# An entry point's result is ρ of its declared set; a table has no zero (2026-12-08)

[assessment-2026-12-07](../../docs/assessment-2026-12-07.md) item 4, the book's findings 305 and 306.

## 305: the algebra

An entry point is a boundary: its callers are compiled against its signature, and ADR 0079 fixes a representation there,
and only there, as ρ of what the header states. The signature of `fn f(x̄ ∈ S̄) (R̄)` is therefore the image of the header
under one map,

    sig(f) = (ρ_T(S₁), …, ρ_T(Sₙ)) → (ρ_T(R₁), …, ρ_T(Rₘ))

the same ρ_T for a parameter and a result. The JVM broke the equation on one side: `export fn half(x ∈ I32) (I32)` printed
`public static long xHalf(int v0)`, ρ applied to the parameter (`int`, the jvmint minimum cut's boundary) and not to the
result, which the IR carried as the bare kind `int` and the printer typed as the word "as the term backend declares it", a
reason deleted with the term backends (irstep4j). Go's ρ of a range inside its word is `int` on both sides and LLVM's is C's
`int64_t` on both (wideparam-2026-12-03), so neither moved.

A result's declared set is a claim decided at its definition (ADR 0072), so on LLVM it is also a fact the printer may state:
`define range(i64 lo, hi+1) i64 @f(…)`, as a parameter's range already was, true because the claim was proven, or trapped
under `-checked`, before the function is printed.

## 305: what was built

- **`ir.Builder.Finish`** keeps a declared range inside the target's word as the result's type, `(results (int lo hi))` in
  the IR's text, beside the tables, U and the decimals it kept before; an unstated result stays the body's (ADR 0062 item 8).
- **`ir/java`'s `resultTy`** is `jty` of the result's type, ρ of its set: `int` for a range inside 32 bits, the word
  otherwise. Two results are the record of their own types, `record(int f0, long f1)`.
- **LLVM** reads the range it was given: the result's `range` attribute.
- **The witness**, `cmd/gen/resultset_test.go`: `int` in, `long` past 32 bits and unstated, a record of `int` and `long`, the
  `range` on windows and windows32. **The planted faults**: `ir.PlantResultSetUnstated` (the IR forgets the declared range;
  the JVM's `long` and LLVM's bare `i64` again) and `java.PlantResultWord` (the printer types every integer result as the
  word whatever the IR says).

## 306: the refusal that was lost

data.md §4.6 (X11): a zero exists only where it is derived, 0 in an integer set, `none` in an Option, a record's every
component's; a `String` and a `Bool` have none, because `""` and `false` are real answers. A table's empty value is a real
answer as `""` is. The evaluator had `zero` return the empty table for any table, a line written for a C struct, so the
book's `set Page = record { used ∈ 0..4096, payload ∈ Array(0..255) }` and `zero(Page)` compiled and answered 0 where the
book says it is refused.

The C struct's case is a derivation of its own: C's `T x = {0}` is the struct's bytes all zero, and a table field there is a
(pointer, count), whose zero bytes decode to the empty table. So the empty table is the zero of **a C struct's table field**
and of nothing else; `zero` now gives it only inside a C struct's zero, and a program's record with a table component is
refused naming the component, as chapter 12 says. Witness `cmd/gen/tablezero_test.go`; planted fault `eval.PlantTableZero`.
data.md §4.6 says it.

What 306 asked for is still open: **a set of tables of a fixed length**, `{t ∈ Array(V) : len(t) = n}` = [0, n) → V, whose
zero is the constant function λk. zero(V), pointwise as a record's is componentwise (a record being a function on its
labels). Its spelling is decided, ADR 0061's separation `set { t ∈ Array(0..255) : len(t) == 4096 }`, built today at a
binder's whole set only; as a record component's set it is a claim on that part. No program has asked for it; it waits for one.

## Paid and bought

- **Emitted text**: the JVM's signatures of entry points with a declared range inside 32 bits (`long` → `int`, the return's
  cast gone); windows' and windows32's `define` of such a function, a `range` attribute on the return. Counted by the accept
  (`gauntlet/check/ACCEPTED.md`).
- **Run time**: the two gauntlet files that moved are G3's tally and G4's wordcount on windows, each a `range` on its
  export's return; timed three times interleaved with the base (bench-build.sh at both), G3 1.96–1.99 ms against 1.96–1.98,
  G4 1.65–1.68 ms against 1.66–1.67: equal within 1.5%. On the JVM a narrower return is a widening the caller no longer pays.
- **Compile time, proofs, refusals**: no proof count changed; one refusal restored (306's), none lost.
- **Compiler lines**: about 25 in `ir/builder.go`, `ir/java/java.go`, `eval/claim.go`, `eval/eval.go`; two tests, 104 lines.
- **Language**: none; the IR's text states a result's range where a header states one.
- **Made less general**: a Java caller written against `long` for such an export compiles still (Java widens `int` at
  assignment) but not where it named the type exactly (a method reference of type `ToLongFunction`).
