# What the first short check found, and the mends (2026-12-29)

The batch of the library's design was checked by the first run of the short check ([short](short-2026-12-28.md)). Emission, the IR, the differential cases, one chapter, the surveys and eleven tests failed. This is what each was.
None of it had reached main but the words of §4.

## 1. A false claim accepted

`base64.encode_by` with any table of letters was proven to give a text below 128, whatever the letters.

- A table that a loop writes whole holds what was stored, and no longer its first zeros ([kernel](kernel-2026-12-29.md)'s `writtenWhole`). So its entries' range was `[65, 122]`, and the prover said that range **at every index**.
- A table in the prover is a function on ℤ. The frame of a store and the zeros of a new table speak of indices past its end too, where it holds 0.
- So 0 was in `[65, 122]`, and from that anything follows.

**A range of a table's entries is of its entries.** With 0 past the end of every table, each frame and every range that has 0 in it is true at every index. That is the model; a range without 0 is true only inside, so it is stated only under `0 <= i < len(t)`
(`entryIn`, `ir/prove.go`). `TestARangeIsOfATablesEntries`.

## 2. Right programs refused

| what | the rule now |
|---|---|
| a choice whose test is proven is taken out, and the states its arms gave their places were left to readers (three examples of Windows, one of Go) | a state read after it is the taken arm's last, or the state before where that arm changed nothing (`restate`). `TestAChoiceTakenOutLeavesItsArmsStates` |
| `sort.by#[int]` in the name of a block made a function of its own, which the reader of the IR's text refuses (two differential cases, fifteen texts of the IR step) | named by the family; the text's digest tells members apart. `TestAMembersFunctionIsNamed` |
| `sort.by(all, …)` of a table given by a rule in one arm of a choice: "its set S is left out" | a table not made yet says what its entries are. `TestASetLeftOutIsTheSort` |
| a loop over a number of any size on Go: `BitLen()`, a `Nat` with no end said, taken for a number past the word | what a host's function answers is held as its declaration says. `TestALoopOfLargeNumbersEnds` |

## 3. A proof that asked more

A chain of `case` arms counts as one choice since [chains](chains-2026-12-29.md), so the exits of a long one were each asked before the join that has the claim whole. They are asked after it now. The law of base64 makes 88 attempts at its hard claims, and 168 with a
long chain's exits first.

## 4. A refusal in numbers nobody wrote

`fn f(x ∈ D(2, 0..10)) (D(1, 0..10)) { x }` was refused with "a value in it is in [0, 1000]", which is hundredths. It says now that a number off that grid, or past its ends, is not in it, and to round it. A call's requirement, `g requires x ∈ D(1, 0..1)`, still says
what is known in hundredths.

## 5. Tests that a newer rule had hidden

Five tests plant an old fault that a rule of this batch covers: `TestACrashLeavesTheOpenArmsFacts` and `TestWhatIsKnownAfterAnArmThatEnds` (what an `if`'s arms learned), `TestAJoinedTableOfWordsIsOneClass` (a proven test is no choice), `TestATableFilledHasItsClaimedSet` (a table
written whole), `TestARefusedClaimIsSaidOnce` (a claim found false is false to whoever asks again). Each plants both now, so each still shows that its own rule works.

## 6. What the process missed

The sweeps before the check ran the examples **without the two judges** that the check's emission step has, `ORO_STATES` and `ORO_RUN`. The four examples of §2 fail only under them. A sweep before a check has both on from now on.

## 7. A wrong answer of the condition on a set

`if S ⊆ Tenths` (`set Tenths = D(1, 0..10)`) was false at S = `0..9`. The rule compared integers with integers and refused two sets with a point, and answered "no" for one of each, as two kinds of value with none in common. Every one is a part of ℚ
([ADR 0188](../../docs/decisions/0188-the-numeric-sort-is-the-field-q.md)), so they are asked by one rule (`eval/numberset.go`): the ends of S must be in T, and then the step of the one be a multiple of the step of the other, a format's being the step at its number nearest 0.
Against listing every number of small sets, 49,219 random pairs agree and 9 are said not to be known, each of two formats; with integers taken for no numbers the same search finds a wrong one. Found by reading the rule for its next use, by no test and no program.

## 8. A table of rows is one table to the body that is given it

The merge's check refused `examples/json/fleet.oro` on Go and Windows, by its second judge: a run of `value` read place 1 of a table of 1. The body is given `Array(Thing)`, held as a table for each of Thing's four parts. `i < len(t)` is proven against the first, and the run had drawn the second shorter.
No program could: every caller hands over the parts of one table. The proof was right and rested on something its text did not say. An exported function's says it (`sameLen`, eval/entry.go), and now a body compiled apart does too (`oneLength`, eval/bodies.go).
Nothing emitted changes in 14 compiles of eight of the larger programs on Go and Windows; `num/unitless` on Windows was stopped at 110 s, unread. `TestABodysRowsAreOneTable`, with its fault.

The same program showed the next fault before the check reached it: `fits#[option(string)]`, one of its bodies, was taken in the IR's text for a target's declaration applied to sets, for the brackets in its name, and the text could not be read back. A function of the program's own is in the text (`TestAMemberIsReadBackFromItsText`).

**Ranges whose text gives no reason: 9,979 where 9,331 were allowed**, and `fleet` 18 more. The rule of §1 is the cause of nearly all: what a table filled whole holds is narrower, and the text does not say why. The bound is raised to 9,997; `ir/judge` learning the rule would take it down again.

## Paid and bought

| | |
|---|---|
| bought | a false claim refused again, four kinds of right program accepted, half the attempts on the law of base64 |
| language | nothing |
| rules less general | a range without 0 says nothing of an index not proven inside |
| the check | its compiler step 50 min 43 s, short, with failures; the last full one's whole run was past two hours |
