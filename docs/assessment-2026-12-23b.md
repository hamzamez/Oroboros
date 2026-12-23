# Assessment: Go's library to 95%, what a constructor carries, and a program told all its mistakes (2026-12-23, evening)

49 commits since [assessment-2026-12-23](assessment-2026-12-23.md), 15 results, 30 programs, one decision (ADR 0271). All of it is on branch `next`. Main has none of it.

## 1. The plan, scored

| item | where it is |
|---|---|
| a search for a value of the wrong set (the last assessment's first) | **Done**, and it found one: a definition answering a table of pairs as a table of integers ([onekind](../gauntlet/results/onekind-2026-12-23.md)) |
| 1, what a message holds | **Built but its last part**: a constructor carries a pair, a record, a table and several arguments ([payloadparts](../gauntlet/results/payloadparts-2026-12-23.md), [consargs](../gauntlet/results/consargs-2026-12-23.md)); ADR 0271, accepted the same evening; left, a set that names itself through an address |
| 2, three programs on paper | **Written** ([concurrency-programs](concurrency-programs.md)); its §4 is for hamza |
| 3, what is not known, measured by hand | not begun: it wants a quiet machine |
| 4, 5, 6: the pass, the supervisor, Go's own | not begun, and rest on 1 to 3 |
| 7, the book's findings, and every refusal at once | **Done** to 353; a refused program is told all it can be ([others](../gauntlet/results/others-2026-12-23.md)); a loop not proven to end is named |
| asked by hamza meanwhile: Go's library, by workers | **8,979 of 9,429 names**, from 7,381 of 9,134 ([golib2](../gauntlet/results/golib2-2026-12-23.md), [handshake](../gauntlet/results/handshake-2026-12-23.md)). Of what is left, `reflect` is a third |

**Concurrency itself has not begun.** What was done is what it needs first, and the library. Every item left of it waits for one of two things: a decision of hamza's, or a quiet machine.

## 2. What this round established

- **The library is the best search for faults there is.** Four workers wrote 26 programs against packages nobody had used from here, and with what the join asked they gave most of this round's six entries: a race and wrong answers, on code as shipped. All are in [wrong-answers](wrong-answers.md), each with its cause.
- **They are of two causes.** *A claim assumed and asked of no one*: a record's table, an `out` cell's set, a definition's own answer. And *who owns what is written*: a comparator that reads the table being sorted, a Buffer inside a shared map. The first was the last assessment's finding too. The mend that held was not a check more, but one function where there had been two: membership in a set is one now, over the
  set's structure.
- **Mistakes that do not depend on each other can be told together, and what depends is silent.** 410 planted mistakes, each told once.
- **A stronger fact already proven is to be used, not asked again more weakly**: an index proven inside its table was refused for the size of its sum ([indexword](../gauntlet/results/indexword-2026-12-23.md)).

## 3. The measures

- **The balance**, `python gauntlet/balance.py 38b701e4 next`: **13.9 → 12.1 : 1**, the largest fall in several rounds. The compiler 177,377 to 179,499 lines, the language's programs 12,760 to 14,826: 2,100 lines of compiler for 2,100 of programs. The library's programs did it.
- **Proofs**: 8,854 of 8,856 operations and 1,833 of 1,893 loops, of 1,005 emitted programs, from 8,658 of 8,660 and 1,793 of 1,842. The ranges the text gives with no reason rose from 1,855 to 1,873 with one program, a number read digit by digit.
- **Emitted text**: nothing newly refused; the text of 12 runs of seven programs differs from the accepted one, one of them a renaming, all known before this evening; 434 compiler messages changed, every one a refused program's that now lists more.
- **Compile time**: with nothing stored, `weblog` 4.8 s and `freq` 8.2 s, as main's. `hello` is owed: a worker measured 15 to 20 ms more, from one package's constants, on a busy machine.

## 4. Process

- **A result document said "no cost" and there was one.** [secondoperand](../gauntlet/results/secondoperand-2026-12-23.md)'s rule made the library's sort 2.7 times as long to prove, and its ledger said nothing changed: it had been timed on a program whose sort was already proven and stored. It stood for some hours and was found by accident, timing something else. **A compile time is measured with nothing stored** (`ORO_NOCACHE=1`), or it measures the store.
- **Two tests written this evening passed for the wrong reason or expected the wrong answer**, and were caught by the false case beside the true one: a refusal asked of calls with known numbers, which are right, and a certificate's names expected not critical, where the standard says they are.
- **Workers in parallel worked where they changed no compiler**: four trees, no conflict of meaning, and what stopped them written down rather than worked round. The work of the join was the compiler's, where the faults they found were.
- **`next` is long**: 75 commits past main. The longer it is, the more a failure in its one check costs.

## 5. The next plan

The one in force, unchanged: concurrency, in CLAUDE.md's order. What can be done before hamza's decisions and a quiet machine is little: a set that names itself through an address, and `expvar`, `big.Int.Bits` and the like, which are work and no question. **Deliberately not next**: the list of CLAUDE.md's plan; `reflect`, which describes Go's types and not a program's values, until a program asks.

## 6. For hamza

1. **The merge of `next`** and its check, about 40 minutes going by earlier runs.
2. **ADR 0271**, what a constructor may carry and how it is written: built, and used by the library; accepted 2026-12-23.
3. **[concurrency-programs](concurrency-programs.md) §4**: how a process gets its starting values, how it says its own address, what a send to a dead process is, and a message wrapped for another's inbox.
4. **A quiet machine** for the measurements of item 3, after the merge.
5. **The push of main**, ready at 18edf26f; TinyRetroPad's tutorial after `next` is in it.
