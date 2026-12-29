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

## Paid and bought

| | |
|---|---|
| bought | a false claim refused again, four kinds of right program accepted, half the attempts on the law of base64 |
| language | nothing |
| rules less general | a range without 0 says nothing of an index not proven inside |
| the check | its compiler step 50 min 43 s, short, with failures; the last full one's whole run was past two hours |
