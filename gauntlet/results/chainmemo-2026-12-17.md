# A point's chain, computed once (2026-12-17)

The plan's second item: `examples/io/roundtrip.oro`'s windows compile, confirmed by `cmd/check -timing` (timing-2026-12-17) at 3.18
times its baseline's. The baseline is b2aba38, 2026-11-23, 711 commits back and before December's rewrite of the compiler. The day's
copy rule had added 0.9 s, fixed that day. The rest was owed, and a bisection over the rewrite was planned.

## What the profile said first

Before bisecting, HEAD's compile was profiled (3.9 s, ORO_NOCACHE). Half was the collector. Of the compiler's part, 1.6 s of
3.4 was `relCtx.chain`, under `mayFollow`, `moveOK`, `ownership` and `Contract`. `chain(at)` is a point's path from the
function's body: each region, and the index of the statement it is nested in. It was rebuilt at every call, a fresh slice
reversed. `mayFollow` asks it twice for each pair of a value's uses, and ownership asks `mayFollow` for every move against
every use. No bisection was needed: the cost was the algorithm's shape, not a commit's.

## What changed

**`chain` is memoized on its context** (`ir/release.go`, `relCtx.chains`). A context fixes the regions' nesting when it is made:
`parent` is written in `newRelCtx` alone. So the chain is a function of the point for the context's life, computed once a point,
and its callers read it and never write into it (all seven checked: `loopBetween`, `mayFollow`, `mentions`, `movedAt`, `under`,
and `window.go`'s two).

## Measured

roundtrip's windows compile, ORO_NOCACHE, the same IR and LLVM text:

| | unpinned, best of 5 | one core, best / median of 5 |
|---|---|---|
| b2aba38 (the baseline) | | 2.17 / 2.19 s |
| HEAD before | 3.68 s | 5.60 / 5.72 s |
| HEAD after | 2.13 s | 2.94 / 2.96 s |

`Contract` 1.42 → 0.22 s. The compile is equal to the baseline unpinned. At one core it is 1.36 times the baseline, below the
check's line for review (1.5 times and 250 ms). What is left is the collector's work, which the one core does alone; the
compiler's own part is now the interval analysis, spread with no outlier. Other windows compiles: wc 1.03 → 0.87 s; π (pi6),
collatz and Catalan unchanged. Their ownership is small.

## Witness

`TestAChainIsItsPoints` compiles roundtrip and Catalan's numbers in a map on windows twice: chains memoized, and computed at every
call (`PlantChainUnmemoized`, the old way). Every function, as ownership leaves it with its copies, releases and reuses placed,
must be the same text. The library's numeral functions are compared where both sides built them (the instance store off, the
plant in the in-process memo's key). The first version of the test failed with a cold instance store. That was the test's own
fault, not the memo's: one side captured the library's functions and the other took them from a memo. The plant is not a fault
in the usual sense. It is the comparison's other side, and that it changes nothing is what is asked.

## Paid and bought

- **Compile time:** roundtrip 5.60 → 2.94 s at one core, 3.68 → 2.13 s unpinned; wc −16%; nothing slower.
- **Memory:** one slice per point asked, kept for the context's life (a context is a function's, per round).
- **Run time, code size, proofs, refusals, emitted text:** unchanged.
- **Compiler lines:** +22 `ir/release.go`. Test: +90.
- **Owed:** the collector's share at one core (not-built.md), only if a measurement names it.
