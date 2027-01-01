# What a judge says, read

2027-01-01. Two things this compiler said of itself, or should have, and nobody was told.

## 1. A judge's complaint was part of the baseline

`check -timing` was run on main at 7f826f072, a tree whose emission had been accepted an hour before, and found 32 outcomes changed: eight programs on four targets. The code was the same. What differed was a line beside it,

```
treecompare: Request: term [], tree [go/net/netip.Addr], <nil>
```

which the check has each compile print where a definition's names resolve one way on its tree and another on its term ([frontresolve](frontresolve-2026-12-10.md)), and which `-timing`, that measures the compile alone, does not ask for. So the baseline held 40 such lines. They had come with two batches, of 2026-12-29 and 2026-12-30, each among thousands of changes of emission accepted with a reason of its own.

**The compiler was right and the judge was behind it**, on two forms made since it was written:

- **the value of a set** (`set Request = record { from ∈ netip.Addr, … }` has one since a definition may be given a set): its parts are texts, whose names are looked up among sets. Of its tree the judge looked for a definition `netip.Addr`, and for `web.Fault` in a module that has a set of that name and no definition;
- **what is made of a lifted function**: `fn by(S) { fn(u ∈ S, v ∈ S) (Int) { values(S, u, v) } }` lifts its inner function, `by#λ34`, and a claim's condition of it, `by#λ34#where`, is its body again. The names in it were counted twice.

Both are known to it now, and no program of the corpus differs.

**And a complaint is a refusal.** A line beside the code is one change more to be accepted. A program newly refused fails the emission step whatever the reason given, unless it is listed in `gauntlet/check/refused.txt`, which is how the other two judges speak (`ORO_STATES`, `ORO_RUN`).

## 2. A text that does not verify

[not-built.md](../../docs/decisions/not-built.md) had it owed: *what the verifier refuses of a body apart is compiled another way in silence, so a fault of the compiler that only it sees is seen by nobody.*

A program has up to four ways to be compiled: each definition's body once, all of them at their calls, on Windows its blocks as functions or not, and each definition asked whether it stands alone. A way that refuses gives place to the next, which is right of a claim, since the next may know more. The verifier's refusal is not of that kind: **it is of a text that two of our passes disagree on, and is false of every program.** It was treated alike.

`ir.Unverified` keeps each on the target, whose life is one compile's. Where the program is then taken, its user is told in a note that it is a fault of this compiler, and the check, which judges, is refused.

**Nothing was hidden**: 488 programs on Go, Windows and the browser, 1,464 compiles, and no text that does not verify. The planted faults of the IR were tried one by one for one that a later way stands without, twice, and each run was stopped at its time limit with none found and how far it had come not recorded: it says nothing. So the witness gives the verifier a text that is wrong by hand, in the first of two ways.

## Paid and bought

| | |
|---|---|
| wrong answers found | none |
| lines of the compiler | `ir/unverified.go`, 60 with its comments; 20 in `eval/compile.go` |
| emitted code | none changed; 32 outcomes lose a line |
| compile time | nothing where every text verifies |
| planted faults | `ir.PlantUnverifiedUntold`, `eval.PlantJudgedUnverifiedTaken`, `core.PlantSetsAreCompared`, `core.PlantMadeOfLiftedCounted`, `gen.PlantTreeDiffsSaidAlone` |
| refusals changed | none of a user's |

**What it says of the check**: a reason given for 2,824 changes covers what nobody saw among them. What is always wrong must not be something that can be accepted.
