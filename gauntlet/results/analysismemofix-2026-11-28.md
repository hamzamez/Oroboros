# The analysis memo's key was unsound

Date: 2026-11-28. hamza: "yes, go ahead with 1 to 4", item 2: make the committed analysis memo
([analysismemo](analysismemo-2026-11-28.md), 648d9864) safe, and off until it is.

## The fault

The memo keyed a target by its address and its number of declarations, on the premise that after its
load a target changes only by additions under fresh names. Both parts are false:

- **An address is reused.** The key held it as a number, which keeps nothing alive, so a later target
  can have an earlier one's.
- **A declaration is overwritten.** `Keep` registers a kept definition and then states its
  postcondition, at the same count (`ir/keep.go`); its retry deletes kept definitions and registers
  others of the same name; `registerProgramFunc` replaces another program's. The analysis reads those
  declarations: a callee's `ensure`, its sets, its purity.

`TestACalleesPostconditionReplacedIsSeen`, on the committed code: a callee's `ensure` replaced, from
result ≤ 9 to result ≤ 1000, and the analysis still answered **[−∞, 9]**. A stale bound can prove an
operation that leaves the word. Whether any program's compile met it is not known: the emission is
byte-identical with the memo and without it, so none of the 924 runs shows it, which does not say none
can.

## The algebra

The target is a mutable store, and A(T, f, π) is a function of the store's state, so the key is a name
of the state. Each write takes the next number of one process-wide counter, and so does the load's seal
(`emit/version.go`). A number is given once: equal versions are one target with no write between. Every
write goes through `SetPrim` or `DeletePrim`.

Two premises, each checked:
- **every write takes a version**, read off the source: no assignment through a `Prims` map, no delete
  and no second name for one, in the compiler or its tests (`TestEveryWriteOfADeclarationTakesAVersion`,
  six planted forms found; 67 writes moved);
- **nothing else of the target changes at one version**: three programs built as the driver builds them,
  `Keep` included, the whole target digested by value at each of 469 analyses, 47 versions, each one
  value (`TestAVersionIsOneValueOfItsTargetWhichIsFreed`; with writes that take no version, some has
  two). Two fields are out of the digest: `BigRepr`, which a build sets after its load (`ir/limbs.go`)
  and the key holds by value, and `Defs`, which ir does not read (below).

**The memo is off** (`analysisMemoOn`), in every compile. A check from scratch has passed with it so
([targetleak](targetleak-2026-11-28.md)), which says nothing of the memo on: turning it on is its own step,
with its own check. Its witnesses turn it on: 17 answers, each its recomputation.

## What failed first

- **The first version witness ignored a compile's error**, and one of its programs did not exist, so
  part of its corpus never ran; and its helper does not run `Keep`, the pass it was for. It is now over
  the driver's own builds, an error is fatal, and no kept definition is a failure.
- **Over those builds it found two versions with two values**: a compile writes a library definition's
  result sets in place (`os/host.ReadAt`'s `error` becomes its alias, `0..4294967295`, in
  `Target.Defs`). No code of ir reads `Defs`, so no analysis is wrong; natmemo's digest does read it, so
  its claim that a compile leaves T|dom(T₀) as it was is false there, and the cost is a missed hit.
- **A run from scratch failed on `TestSplittingAFileChangesNothing`**, which compares two loads field by
  field, the version among them. A version names a load's state and is no part of its value, so the
  comparison leaves it out, requires the two to differ, and is checked to see one declaration more.

## Paid and bought

| | |
|---|---|
| soundness | a wrong bound, answerable since 648d9864 (a day's commits, not pushed) |
| compile time | the memo's gain (render 1.28–1.33×, interleaved) given up until it is on again |
| run time, code size, emitted text, proofs, refusals | none: emission byte-identical, 14,575 of 14,627 and 1,936 of 2,239 |
| compiler lines | `emit/version.go` 53; 67 writes by a setter |
| a rule made less general | none |
| owed | the memo on, with its check from scratch; `Target.Defs` written in place; Go's 2.20× sweep median (analysismemo, corrected) |
