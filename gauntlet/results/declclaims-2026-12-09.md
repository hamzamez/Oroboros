# A declaration's claim is a formula of its sets, checked once a target

2026-12-09. The plan's item from [golibcipher](golibcipher-2026-12-09.md): `crypto/rand.Text`'s `ensure len(s) >= 26`, a
String's length, which the language does not have, loaded without a word. Its census found two wrong answers first
([appendlen](appendlen-2026-12-09.md), [namedset](namedset-2026-12-09.md)). Time limit: an hour for the census, met.

## What it is

A declaration's `where` and `ensure` are assumed or owed at each call, and `holds` drops silently an assumed formula it cannot
evaluate. That is right for a formula outside the logic's fragment, since assuming less is sound. It hides a formula that is
wrong: an ill-sorted one is dropped at every call, a claim no program gets and no one sees. The algebra: a declaration's claim
is a proposition over its sets, so evaluated at unknowns of its parameters' and results' sets, as a definition's claim is
(ADR 0204), it is one of three things:
- **a formula**, which the logic reads;
- **outside the logic** (`undecided`: a rounding onto F64, a term of the logic as a value), assumed by no one, which is sound;
- **a refusal**: the declaration names something its sets do not have, an error of its writer.

## What was built

`eval`'s `TestEveryDeclarationsClaimIsAFormula`: every declaration of go, java, browser, windows and windows32 with a formula
(438) evaluated at its unknowns, 0.5 s for all five. A refusal fails the test, except six pinned with their reasons, each read
by the IR and not the logic:
- `llvm.sdiv-natk` and `srem-natk`, whose `point(b) && !pow2(b)` is a realization's condition (ADR 0088, 0138);
- `alloc`, `build`, `insert`, `set`, the structural constructs, whose results are no declared set.

A pin no longer refused is stale. The check refuses something false before it is trusted: a layer of go in its testdata
declares `bad.text() (s ∈ String) ensure len(s) >= 1`, which it refuses as "a String is text". With `rand.Text`'s claim put back
as `len(s) >= 26`, the census named it.

## The census, before the test

1,139 compiles under `ORO_DEF=1` named 23 silently dropped claims of programs' calls. Twenty-one were the appends', whose
result was unbound, and the prover's false length beside them (appendlen). The other two were a target definition's named set,
an opaque unknown (namedset). The 438 declarations at their unknowns named none ill-sorted once `rand.Text` was fixed.

## Paid and bought

- **Test time**: 0.5 s in the compiler step.
- **Lines**: the test 150, its two layers written to a temporary directory, since a directory named for a target is not reliably a layer (`examples/browser/counter.oro` was a program, and four programs beside it were refused for the browser by it: [pagelayer](pagelayer-2026-12-09.md)) and the J corpus reads every committed file as a program or a model. No compiler line changed.
- **Not built**: the check at load. A target is data loaded by every compile, and 0.1 s a target each time is paid for
  nothing the test does not already decide once.
