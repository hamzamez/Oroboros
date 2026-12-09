# An append's length is its claim: a false assertion proven after an append, fixed

2026-12-09. Found by the census the previous step owed ([golibcipher](golibcipher-2026-12-09.md): a target declaration's
formulas are sorted nowhere at load). A wrong answer, so ahead of the plan (assessment-2026-11-16 §3.4). Time limit: the
census 20 minutes, the fix a working session; both met.

## The census

`holds` drops an assumed formula it cannot evaluate, silently: right for a formula outside the logic, since assuming less
is sound, but it hides a formula that is wrong. With `ORO_DEF=1` it names each drop. Every program of the corpus and of the
acceptance programs was compiled on its targets (1,139 compiles), and 23 distinct drops were found:
- **21, every append-and-return declaration** (`hash.Hash.Sum`, `strconv.Append…`, `binary.Append…`, `hex.AppendEncode`,
  `utf8.AppendRune`, `utf16.AppendRune`, `fmt.Append`, `fmt.Appendln`, `regexp.ExpandString`, `cipher.AEAD.Seal`): "result
  is not bound". The declaration hands the lent buffer back, `(dst' ∈ Array(0..255) linear) ensure len(dst') > len(dst)`.
  It is an expression, so its value goes into the place the buffer is, and the evaluator bound `result` only for a host
  statement's buffer (`PlantStmtResultUnbound`'s rule). Every append's claim was dropped.
- **6, a field read in a claim** of windows' dialog and font definitions (`.style`, `.lfFaceName` "of a value"), below.

## The wrong answer

Asking what the dropped claim cost found a false one believed. The claims' prover's `lengths` gave a call's buffer result
its buffer argument's length, `len(r) = len(a)`. That is true where the call writes the buffer in place: a program's
lending call, a host statement and a declaration's in-place result all hand back the buffer's next version. It is false of an
append, whose host answers a new, longer table. So:

```oro
var b := utf8_encode("")
strconv.AppendInt(b, 42, 10)
assert len(b) == 0      // proven, and the program printed 2
```

The assertion was proven: a false claim accepted, since the prover's step 2 (7b05d13c, 2026-12-01). `b[0]` after it, which
the declaration's claim proves, was refused as false. The emitted code was right: no corpus program asserted a length after
an append, and the intervals, which the printers read, never held the wrong length. The fault was confined to the logic, but
a claim the logic proves is a claim the language makes.

## The fix

1. **The prover** (`ir/prove.go`, `keepsLength`): a call's buffer result has its argument's length unless the call is a host
   expression answering a buffer, a table the host made, whose declaration writes no buffer in place. Its length is then what
   the declaration claims. Planted: `PlantCallKeepsLength`, the rule as it shipped, which accepts the false assertion.
2. **The evaluator** (`eval/claim.go`, `ensured`): a host expression handing a lent buffer back binds `result` to what the
   call left in the place, as a statement's does. Its parameter's own name stays what was given, `dst` before and `dst'`
   after. Marking the buffer `lent` would have bound `dst` to the new version and turned `len(dst') > len(dst)` into
   `len(x) > len(x)`, a false assumption from which everything follows. Planted: `PlantAppendResultUnbound`, which drops the
   claim, so `b[0]` does not follow.

The witness, `cmd/build`'s `TestAnAppendsLengthIsItsClaim`, compiles in its own process so that the plants reach it: the
false assertion refused as false, `b[0]` printing 52 with the length 2, each plant failing as described.

## What failed first

- **The witness first compiled through `go run ../gen`**, another process, which no planted fault reaches. So a plant
  "passed" or "failed" by accident. I took one accidental pass for evidence that the evaluator's binding was redundant
  (a second path, `ensures`, binding the call's value) and reverted the binding. The unplanted refusal said otherwise.
  The witness now compiles in its own process (`runOn`).

## The census after

23 drops → 6, all the field reads: `windows/dialog.box` and `template` (`.style`, 4 compiles each), `font.format-of` and
`set-font` (`.lfFaceName`). They are the next item.

## Paid and bought

- **Proofs**: 5,285 of 5,287 operations, 1,212 of 1,296 loops, unchanged. Emission byte-identical on every target.
- **Compile time**: 0.38× the baseline in the plain check, noted and not judged.
- **Compiler lines**: `ir/prove.go` +18, `eval/claim.go` +24; the witness 45.
- **Rules made less general**: the length rule now holds of fewer calls, the in-place ones, where it is true.

## Not built

- A target declaration's formulas sorted at load (golibcipher's finding): the census shows that silent drops hide real
  defects, so a drop of a host's claim should name its reason where it is declared, not only under `ORO_DEF`. The plan's next
  item, after the field reads.
