# Go states its realizations (plan item 5, step 1), 2026-12-11

**Status: landed the same night**, after a first full check failed in three steps on paths no plain compile of the corpus takes
(§"What the corpus did not see"). The comparison over the corpus now has three more sweeps, `-checked`, `-big-repr limbs`
and both.

## What was measured

[realize-research](../../docs/realize-research.md). Go's names of the language were found by a search over its spellings
(`Target.lookup`, `opAlias`); `targets/go/realize.oro` now states them, generated from what the search finds and corrected
where the search said something no program used. **No name of the language is found by spelling on Go.**

What stating them needed, each a finding of the tries before:

- **An encoding that holds every name** (51736850): `"A,B|checked"` cut `go.big|` at its own name.
- **A host's ≠** (ADR 0224, da3c84f4): `!=`, ¬ ∘ =, a name a target may realize.
- **A derived operation left to its definition**: `mod` is r + m·[r < 0] over `%` on every target that does not realize it
  (ADR 0182). On a stating target an unstated name was absent ("mod is not bound"), and lowering read an operation's name
  only from the statements; both now give a derived operation its definition and its own name. Go states no `mod`: the
  search had found `go.emod`, a closure no program of the corpus ever printed.
- **A parameter over `Any` holds every operand**: Go's `==` is declared over Any, and the choice by operand sort asked a
  parameter to be F64 exactly where its operand is, refusing a double at it.
- **Comparisons by sort**: `<`, `<=`, `>`, `>=` each state Go's integer form and its F64 one.

`TestGoStatesItsRealizations`: every statement's first declaration and checked form are what the search finds (read again
with `PlantSpellingFault`), at least 60 compared; a double's `==` and a `mod` compile; `PlantAnyNoSort` and
`PlantDerivedUnbound` each bring their refusal back.

**0 of 1,080 compiles differ**, each compiler in its own tree. On the way, 20 differed for one cause, the unbound `mod`, each
read: refused, or its notes gone with the refusal.

**0 of 810 differ** under `-checked`, under `-big-repr limbs` and under both (270 Go compiles each, about 200 emitting).

## What the corpus did not see

The first full check, 2026-12-11, byte-identical on the plain corpus, failed in three steps:

- **A fit on a stating target lost its check.** `big-fit` and `trap-if` are partial identities: the declaration's form is the
  identity, its checked form the restriction, and the checked form is the meaning wherever the IR writes one. The path for a
  target read by spelling took the checked term; the path for a stating target (`RealizeOps`) took the first realization only,
  so on Go a value past its declared set was passed through as if it were in it, **a wrong answer in the making**, caught
  because Go refuses the unused locals it left ("declared and not used"). Windows had never shown it, its `trap-if` being a
  term in both places. One rule now on both paths, `PlantCallCheckUnread` its fault on both.
- **A chosen realization did not read back** where its name holds `=`: the IR's text writes `via "go.f<="`, as it does every
  name a program cannot write, and the reader took an unquoted name only. `viaOf`, `PlantViaUnquoted`,
  `TestAChosenRealizationReadsBack`. Windows' realizations have no such name.
- **Two tests assumed Go was read by spelling**: a `mod` left to its printer is now refused on Go, which states none, and
  still the host's primitive on the JVM; `PlantSpelledTermUnread` now reaches a stated term too.

## Paid and bought

| | |
|---|---|
| run time, code size, emitted text, proofs, refusals | none on the corpus |
| compiler lines | emit: a derived operation's definition on a stating target; ir: `Any` in the sort test, a fit's checked form, a quoted `via` |
| target lines | targets/go/realize.oro |
| a rule made less general | none |

## Not built

The browser's statements (`targets/js`), then the search and `opAlias` deleted once the JVM is archived.
