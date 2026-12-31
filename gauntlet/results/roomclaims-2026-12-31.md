# A group of tests is granted what it is expected to hold

2026-12-31. The last merge check took 49 minutes, used 62% of the processors' time, and its processes waited 52 hours for memory, added together, while they never held more than 8.9 GB of the 13.0 to 14.3 it might use
([gatefirst](gatefirst-2026-12-31.md)). This says why, and what was changed. **The gain is computed and not run.**

## What a claim is an estimate of

A group claims 1.35 times the most its heaviest test was seen to hold. That bounds the group's **peak**. The pool added the claims, so it bounded the sum of the peaks. What must stay under the budget is the peak of the sum, and a dozen groups do not
come to their peaks at once.

Eleven groups of that check were run by hand, their linked test programs under the check's own settings, and the memory of each one's job was read ten times a second. In parts of its peak:

| group | seconds | processors | peak, MB | mean | deviation | most that lives in it, MB | middle |
|---|---|---|---|---|---|---|---|
| `cmd/build`, 44 tests, 6 at once | 196 | 4.9 | 2,863 | 0.60 | 0.14 | 510 | 226 |
| `cmd/build`, 106, 6 at once | 105 | 3.4 | 2,465 | 0.48 | 0.13 | 249 | 133 |
| `cmd/build`, 28, 6 at once | 42 | 4.3 | 1,418 | 0.63 | 0.14 | 182 | 117 |
| `cmd/build`, 110 short ones, 6 at once | 33 | 3.6 | 1,262 | 0.61 | 0.15 | 93 | 65 |
| `cmd/build`, 47, one at a time | 309 | 0.9 | 1,426 | 0.59 | 0.19 | 212 | 100 |
| `cmd/gen`, 19, 6 at once | 121 | 3.6 | 2,558 | 0.79 | 0.10 | 840 | 280 |
| `cmd/gen`, 23, one at a time | 113 | 1.0 | 1,084 | 0.64 | 0.19 | 181 | 66 |
| `emit`, 18, 6 at once | 47 | 5.8 | 2,716 | 0.79 | 0.14 | 1,745 | 1,077 |
| `ir`, 23, one at a time | 303 | 1.1 | 1,714 | 0.68 | 0.18 | 874 | 372 |
| `ir`, 26, one at a time | 69 | 0.9 | 1,387 | 0.76 | 0.26 | 430 | 164 |
| `ir`, 2, one at a time | 81 | 1.2 | 2,154 | 0.56 | 0.25 | 1,116 | 391 |

So a group's mean is about 0.65 of its peak, 0.48 of its claim. Most of what it holds is what the collector has not yet collected.

## The rule

The groups running are independent, or nearly, so their means add and their deviations add as squares do. With cᵢ the claim of a group and hᵢ what it holds now, the groups are counted together as

    Σ max(hᵢ, cᵢ/2) + 0.35 √(Σ cᵢ²)

which is the means and about 2.7 deviations of the sum. It is the usual rule for sharing a line or a machine among sources that vary (the effective bandwidth of Guérin, Ahmadi and Naghshineh, 1991; the N-sigma predictor by which clusters are
over-committed, Bashir and others, EuroSys 2021).

**What bounds the risk is who can be stopped.** A group can: it runs again, and that costs time and no verdict. A step or a gate cannot, so it is granted its claim whole, beside the groups. Then whatever the steps grow to within their claims, stopping
groups makes the room. Granting the steps by halves too was computed: 1.5 minutes better if they hold 0.6 of their claims, 1 worse if they hold 0.9. It was not taken.

**A wager lost is not made again.** After each stop every group is counted for a tenth more of its claim, and after five for all of it.

What did not change: at nine tenths of the budget the group that began last is stopped, and it runs again on twice its claim; past nine tenths with nothing to stop the check ends itself; past the budget the guard ends it.

## Computed

The schedule of the last check's 165 groups, with the claims of its other steps, was computed second by second, each group following one of the runs above, stretched to its time and its memory. The processors are shared where more are asked than there
are. One number was fitted: with claims of 0.8 of what was then held, which is what a claim taken from the run before may well be, the rule as it was gives 37.3 minutes, and the check took 37.2 (held at most 9.6 GB computed, 8.9 seen).
Means of twelve runs, in steps of a quarter of a second:

| budget | claims, of what was held | before: minutes, most held | now: minutes, most held, groups stopped |
|---|---|---|---|
| 14.3 GB | 0.8 | 37.3, 9.6 GB | **31.8**, 12.1 GB, 0 |
| 14.3 | 0.65 | 34.2, 10.5 | 31.3, 12.9, 1 |
| 14.3 | 0.5 | 30.6, 13.0 | 32.4, 13.1, 4 |
| 10 | 0.8 | 57.9, 6.8 | **46.1**, 8.5, 0 |
| 10 | 0.5 | 43.1, 9.3 | 44.0, 9.3, 4 |
| 7 | 0.8 | 92.6, 5.2 | **72.4**, 6.1, 0.1 |
| 7 | 0.5 | 66.7, 6.6 | 71.2, 6.5, 4 |

So the part of the check after its emission is to take 32 minutes for 37, and the whole about 43 for 49; more where the machine gives less. Where the claims are of half what is held, as after a change that makes the compiler hold twice as much, it is
1 to 5 minutes longer than before. No run computed came to its budget with the rule as built. Without the raise after each stop, 2 of 12 did at 10 GB and 5 of 12 at 7, both with claims of half.

**Memory is then nearly out of the way.** With no bound on memory and only as many groups as sixteen processors serve, the same groups take 28 minutes. What is left is work.

What the computation leaves out: the four gates' lengths and what each step holds are guessed from the log; no step's memory was followed; the groups' processors are those of runs made nearly alone, times 0.78 so that the whole comes to what the check used;
a test slowed by its neighbours is slowed evenly; the group a trace stands for is of its package, and not itself; linking and starting are three seconds each.

## Not taken

- **The claims without their margin**, still added whole: the plainest change, and where the claims are right it is as quick, 32.3 minutes for 31.8 at 14.3 GB, 46.3 for 46.1 at 10, 69 for 72 at 7. Where they are of half what is held it stops 48 to 66 groups in
  a run, and the check ends itself in 6 runs of 12 at 14.3 GB, in all 12 at 10 and in 11 at 7. What the rule built adds is that it counts what is held, and learns: 4 groups stopped, and no run ended.
- **A bound on the groups by the processors they use.** Computed at 14, 16, 20 and 24 processors: within half a minute of none, or worse.
- **A collector that runs twice as often**, `GOGC` 200 for 400. Three groups held 15 to 35% less at the mean, `ir`'s two 2 to 3% less. The processor time was 918 s for 830 and 957, 382 for 343, 70 for 66 and 49, 235 for 265: about a tenth more, within what the
  machine varied. Memory less by 15% is 1.4 minutes, by the computation, and a tenth more work costs as much.

## What `emit`'s tests hold

A heap profile was written at each new most, in the group of `emit` that holds the most. 99% of what lives there is targets as loaded (`emit.memoLoad`), and most of it is **the same target loaded several times at once**. A process keeps a load for whoever
asks again (`emit/loadmemo.go`), but nothing says that a load has begun: six tests that go through every target side by side each load the whole of windows, 285 MB kept and more while it is read.

One load of a key at a time, whoever asks while it runs waiting for it, was tried, ten lines in `memoLoad`:

| that group | as it is | one load at a time |
|---|---|---|
| processor time | 270 and 248 s | 110 s |
| most that lives | 1,745 and 1,816 MB | 1,090 |
| most held | 2,730 and 2,773 MB | 2,061 |

**Built the same day** (`TestATargetIsLoadedByOne`): it is less work too, wherever tests run six at once. The 4.7 GB of 2026-12-28 was not seen again. Then `emit`'s tests were all in one class and any six of them met; by the room's rule 3.7 GB lived in it,
some thirteen whole windows, and this is the only cause found that makes so many.

    mine := make(chan struct{})
    for {
        was, busy := loading.LoadOrStore(key, mine) // a sync.Map
        if !busy {
            break
        }
        <-was.(chan struct{})
    }
    defer func() { loading.Delete(key); close(mine) }()

## Found beside it

- `TestTheEvidenceIsTheSurveysAlone` failed on the tree this began from (`d61b05581`): `TestARegionIsGivenBackAsItWasAsked` runs programs of `gauntlet/library/oro/`, and the key of its package left them out, so an edit of one left the test's verdict
  standing. The key has them now.
- In the group of 106 tests two failed on that same tree, before anything of this step was written: `TestTheEvaluatorsSizeIsHeld` (`caret-win.oro` 9,728 bytes for its bound of 9,216, `note-win.oro` 6,144 for 5,632), and
  `TestAMessageHoldsATableOfNumbersPastTheWord` ("508931 lost 1344128" on windows32 and "6964 lost 17664" on windows, where "kept none" is wanted). Both came after the last check. That the dead regions now kept by class (ADR 0324) are their cause is
  likely and was not looked at.

## Paid and bought

| | |
|---|---|
| bought | 5 minutes of 37 at 14.3 GB, 12 of 58 at 10 GB, computed and not run |
| paid | the check holds 12 GB at its most for 9.6, of the same budget; a group stopped now and then where the claims are too low, its tests not yet ended run again |
| made less general | the pool's promise: it was that the claims fit, and is now that they are expected to, for what can be stopped |
| the check's code | about 90 lines, 45 of them comment; 130 of tests |
| compiler, language, emitted text, proofs, refusals | none |
| witnesses | `TestAGroupIsGrantedWhatItIsExpectedToHold` (`PlantClaimsWhole`), `TestAGroupPastItsHalfIsCountedAsItIs` (`PlantGroupsHoldHalf`), `TestAStopMakesThePoolWary` (`PlantStopsTeachNothing`), `TestWhatIsGrantedCoversTheGroupsLookedAt`, which holds the two numbers to the table above |
| the next merge check | 52 min 56 s, 9 h 29 min of work at 67% of the processors; the one before 48 min 52 s, 8 h 7 min at 62%, of a smaller batch: the two are no comparison. No group was stopped for memory |
| owed | its most held: past the machine's limit the check says what is held at the end |
