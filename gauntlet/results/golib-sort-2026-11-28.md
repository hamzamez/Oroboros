# golib-sort: sort, math/rand/v2, and a callback's claim at a call of several results

2026-11-28. The Go library's eleventh batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

| package | names | declared | its algebra |
|---|---:|---:|---|
| `sort` | 37 | 11 | Ints, Strings and Float64s sort a table in place, the unique sorted permutation; SearchInts is the insertion point, 0 ≤ r ≤ len; Search is binary search for a monotone predicate, Find for a non-increasing comparison |
| `math/rand/v2` | 59 | 41 | a source is a state machine whose outputs pass for uniform draws; a seeded PCG is deterministic, so the program is checked against Go; IntN(n) uniform on [0, n), `where n > 0` and `ensure r < n`; Perm(n) a permutation of [0, n) |

Not declared:
- **sort's Interface family** (Sort, Stable, IsSorted, Reverse, the Slice types): the host calls the
  program's methods (cause B).
- **Slice and its kin**: an `any` table indexed by the λ.
- **rand's N**: type parameters.
- **Shuffle**: a swap λ writing the program's table.
- **ChaCha8's [32]byte seed.**
- **NewZipf**: F64 parameters with a domain.

## Two defects found, one fixed

**A λ at a callback parameter of a host call of several results was not checked under its claim.**
`callArgs` (emit/check.go) walked it against the callback type, as the one-result path does not.
So `sort.Find(10, fn(i) { 7 - i })` was refused, the λ seen as "`-`". A λ whose body is a bare
name passed with its claim (purity, the result's set) checked by nothing.

It is now checked as ADR 0143 decides, at a call of any number of results, and the claim bites:
`7 - i` for every word i can leave the word, so it is refused naming the claim. The program guards
its comparison.

`TestACallbacksClaimIsCheckedAtACallOfSeveralResults` covers three cases:
- a guarded comparison prints `7 true`;
- an unguarded one is refused;
- under `PlantMultiCallbackUnchecked`, the old path, the correct program is refused again.

**The survey names a major version's package by its version.** `math/rand/v2`'s calls and types
come out as `v2.IntN` and `*v2.Rand`; Go names that package `rand`. I first changed the survey to
name it as Go does. That made the survey nondeterministic: math/rand is also `rand`, so the two
packages' types spelled alike (`ptr_rand_Rand`), and map order chose between them, which
`TestSurveysAreFunctionsOfTheirInput` caught on the next full check. The survey's spelling is unique
where Go's name is not, so it is kept. The hand check now reads a `/vN` package's `vN.` as Go names
it, in the templates and the types. **Owed**: the survey qualifying a type by its package's path and
spelling the Go separately.

## What failed first

- **A sort is a statement whose one argument is the buffer.** Its value, argument 0, was then both
  handed back and consumed, which the IR verifier caught (W7). The form is a primed result,
  `(x' ∈ Array(Int) linear)` (ADR 0140).
- **The arrows said `i ∈ Int`, ℤ**, where the host passes its word, so `i * 2` was unbounded.
  They now say `Word`.
- **A host's F64 compared by the program is refused** (numbers.md §6.3: a host's double is not an
  element of F64 until decoded, not built). The draw is printed, not compared.
- **`sort.Find(10, fn(i) { i })` printed `10 false`.** It looked like a wrong answer and was not:
  Go's Find requires a non-increasing comparison, and that answer is Go's own.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none; the emission sweep's one change is golib-regexp's |
| proofs, refusals changed | a host call of several results with a λ: its claim checked, a correct program built (none in the corpus) |
| compiler lines | `emit/check.go` +14; the test 34 |
| language lines | `sort.oro` 70, `math/rand/v2.oro` 100 |
| programs | `acceptance/sort-rand.oro`; its reference in `golib_test.go` |
| check lines | `tooling_test.go`: a major version's package read as Go names it |
| emitted text changed | none |
| rules made less general | none |
| owed | sort.Interface (cause B); Shuffle (a λ writing a lent table) |
