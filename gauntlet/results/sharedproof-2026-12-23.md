# A definition proven once is taken at its copies

2026-12-23, the first step of the plan's item 2 ([modular-research](../../docs/modular-research.md) §4). A definition's body is copied at each call, and every copy's claims were decided again among all the others'. So the proof followed the copies and not the source.

## What it is

A claim proven at the unknowns of a definition's sets is ∀ x ∈ S : φ(x), and a copy at arguments in S is an instance of it: Hoare's rule for a procedure, used by belief. The compiler had both halves, a definition proven whole (`Program.stands`) and a claim taken as a theorem's, and used them only where a claim named the definition. Now (`eval/shared.go`):

- a definition that two or more call paths reach is asked, once, whether all its body's claims hold at the unknowns of its sets, and the answer is kept on disk with what it read;
- where they do, each copy's claims are taken. The caller still sees the copy, so nothing it could prove before is lost, and **no call has to be opened again**, which the design had planned for;
- where they do not, or it cannot stand alone (a parameter of no set, a function's parameter), each copy is proven as before.

**The fits are asked in rounds** (`ir/fit.go`). `AskFits` asked the prover of the first 24 operations left open and no more, so `jget` run three times was refused, 12 of 72, where once it was proven: a verdict that depended on the program's length. A round that proved all it asked is followed by another.

## Measured

`gen` on Go, the least of the runs, one after the other on a quiet machine; "each" is the same compiler with the step switched off. Cold is without the store.

| program | cold, each | cold, once | warm, each | warm, once |
|---|---:|---:|---:|---:|
| `weblog`, 307 lines | 13.30 s | 12.07 s | 11.40 s | 10.27 s |
| `freq` | 4.45 s | 4.23 s | 2.62 s | 2.42 s |
| `cards`, `base32law` | 3.19, 6.74 s | 3.20, 6.73 s | 0.48, 0.88 s | the same |
| `cards`' `main` 12 times | 5.19 s | 4.08 s | 2.58 s | 0.97 s |
| `jget`'s, 4 times | 0.80 s | 0.63 s | 0.85 s | 0.62 s |
| `etag`'s, 32 times | 1.93 s | 1.31 s | 1.93 s | 1.36 s |
| `mkcert`'s, 32 times | 2.24 s | 1.88 s | 2.25 s | 1.92 s |

`cards` 32 times ends, where it did not in 100 s; `jget` 3, 4 and 8 times compiles, where it was refused.

**Asked from one call path or from two** is the same everywhere (within 0.03 s), so it is two: a definition called once has its one copy for its proof.

## What it cost, and what of that was given back

Almost every program now asks the store something, and the first question of a process made a digest of the target: 163 ms for all of Go's 10,538 declarations, 60 ms for what a small program loads. Each declaration was printed whole, some sixty fields of which it states a few. A field at its zero is left out, which says it, a type's fields are listed once, and the hash is written through a buffer: **46 ms** for all of Go, 5 for windows. A small program compiles in 0.21 to 0.28 s, 0.02 s more than with the step off; it had been 0.06.

## What failed first

- **A definition refused for standing alone.** `fn money(cents ∈ 0..10^9) { cents * 0.01 }` has no representation by itself, no double being 0.01, and `money(a) + 0.005 < money(b) * 1.5` is exact and compiled. Its own claim was asked where its header makes none, and that question refuses. Found by the book's programs, two of 877. It is asked where there is a claim (`TestWhatDoesNotStandAloneIsItsCalls`).
- **A binder's ends counted as the program's.** `at ∈ 0..n - 1 = m` computes `n - 1` for its fact alone, and where nothing was left to prove no analysis came to settle it: `cards` 12 times said 9 of 10.

- **The oracle that runs what was proven called two true proofs false** (the night check, its only failure). A definition proven once is copied without the promises of the hosts its body calls, so `order.compare_strings`'s theorem stands with Go's `strings.Compare` before it and Go's promise nowhere, and the oracle answers for a host with any value of its type: 0 for `"a"` and `"x"`. No program was wrong. Now a run in which a host that promises something was answered for asks no theorem, as it asked none after a kept definition's made-up value; a pure host's function asked twice of the same values answers the same; and `utf8_encode` is computed. The three found a second one of the kind on windows, `ReadFile`'s `got <= len(s)`, whose call goes by the host's raw name.

## Witnesses

388 programs on Go, windows and the browser: the text, the notes and the refusals the same. The book's 877 on Go: the same but the two above, fixed since. `TestADefinitionProvenIsTakenAtItsCalls` counts claims and not seconds: ten calls more ask as many claims of a body that asserts three things as of one that asserts one, and a false assertion is refused in a definition called twice; `TestABindersEndsAreNoCodesWhereAllIsTaken`; `TestALongerProgramIsAskedAsAShorterOne`. Each with its fault planted.

## Paid and bought

- **Bought**: the table; four programs that did not compile.
- **Compile time**: 0.02 s of a small program's.
- **Compiler**: 180 lines. **Language, emitted text**: none. **Refusals**: fewer.
- **Not built**: a definition whose header says too little cannot stand alone, and most of `weblog`'s say little. Their sets are the hull of their calls' facts, which is the next step. `weblog`'s time is 58% the search for invariants of its `main`, one function of everything.
