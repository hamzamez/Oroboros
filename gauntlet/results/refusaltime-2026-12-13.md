# A refusal asks one claim: 2026-12-13

**What it was.** A merge sort with one line left out, `assert alike(a, t, n)`, was refused after **252 seconds** (permutation-2026-12-13 recorded it). The correct one takes seven.

**What a profile said.** Nothing was slow once: everything was done again. A claim that does not follow is worded by asking more of it, which of its conjuncts fails, whether that one is
false, whether the whole is (ADR 0049), and each question was put by changing the claim and **proving the whole function**, every claim of it and the search of every loop's invariants, to
look at one answer. The claim that failed there has nine conjuncts.

**The repair** is to ask what is asked: `proves(tg, f, s)`, the proof of one claim under the same facts (`ir/prove.go`). What the others are does not enter: a claim's proof reads the others as facts
whether they are proven or not, and did. So the answers, and the words, are the same.

| | before | now |
|---|---|---|
| the line left out | 252.7 s | 7.4 s |
| the wrong element written | (not timed) | 36.5 s |
| the tail's last repeated | (not timed) | 13.2 s |
| a correct sort, the first time | 7.4 s | 7.4 s |

| paid and bought | |
|---|---|
| bought | a refusal of a program with a large proof in the time of the proof |
| emitted text, refusals' words | none changed |
| compiler | 20 lines, three loops over the answers gone |
| faults | one, counted: `TestARefusalAsksOneClaim` |

**Not built**: the 36 seconds, where the invariants' search itself runs to its end for a claim that is false. A counterexample found early would stop it.
