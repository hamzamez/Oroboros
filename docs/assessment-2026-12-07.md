# Assessment: the gauntlet whole on windows, and the reference its own algorithm (2026-12-07)

The plan in force was [assessment-2026-12-06b](assessment-2026-12-06b.md)'s §5, with items 10–14 added on hamza's decisions
(set-aside-2026-12-07) and item 15 on his rule of the day. Fifty-two commits have landed since, the book session's
included; the assessment is due by count, and late: I counted my own commits (26) where the rule counts every one (§3.4).
hamza waits for it before pushing main.

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, ∃ over a join | a correct program refused | **Done** (c82fbf79; joinexists): a join's constant arm read at its indices |
| 2, the six slower compiles | each by a profile first | **Five done, one open** (7ae0cf58, 61965e46; slowcompiles, factor, claimsonce): legality per instance, representation per shape (ADR 0214); twosum 0.29×, find-win 0.42×, wndproc-win 0.55×, horner 0.59×, tree on the JVM 0.83×; **ybc7289 2.14×** still, a kept function over numbers of N owed |
| 3, Win32's agreed four | the search's scope, the global heap, FindTextEx's zero; the dialog | **Three done** (1e272978; winscope); the dialog as a value open, its surface hamza's |
| 4, the book's 300, 303, 309, 307, 305, 306 | | **300, 303, 307, 309 fixed** (the book's README; 61965e46 for 300); 305 and 306 are items 11 and 12 |
| 5, a cell's `x'`, finding 137 | | **Done** (2dad90d1, 53c4c91d; cellprime): both decided by the evaluator, the rule given its fault |
| 6, G4 and G3's tally on windows | the two programs windows lacked | **Done** (0977fea8 … b2d510ff, 043598f6): G4 12.9× → **1.08×**, G3's tally 4.30× at first (against a one-pass C) → **1.25×** the C of its own algorithm (§3.2) |
| 7, the run table, binary search, the merge's `ensure` | | **Binary search done** (the one a person writes, proven: finding 300's fix, chapter 19); the run table and the merge's `ensure` not begun |
| 8, further Go packages | | **Not begun** |
| 9, `cmd/build`'s test time | | **Not begun** (its group 15–31 minutes) |
| 10, `pub` for a target's interface | | **Done** (b8b99f54; targetpub) |
| 11, 12, findings 305 and 306 | | **Not begun** |
| 13, a map as a value | as a table is | **Not begun** |
| 14, a table of Strings' drop glue | | **Done** (cdeb7020; strtab) |
| 15, G4 and G3 to a good programmer's speed | hamza's rule of the day | **Begun** (043598f6; upsert): one probe for a read and its insert |
| Q, 5(c) | proofs counted per definition | **Not begun** (decided 2026-12-06) |

Added on the way: finding 311, a proof the rewrite lost (ff9e4134; quotientbound); the book's branch merged twice (3cd30306).

## 2. What this round established

- **The gauntlet runs whole on windows but G5**, which waits on F64's rendering (a wall). G4, word frequency in the language's
  own map keyed by strings, went 12.9× → 1.08× a person's C in seven steps, each read by the algebra first: a move a loop
  leaves after is an entry of it (leaves); a String is the table it is, released at its death (wordrelease); a map's keys are
  released with it, the containment forest's second container (keysrelease); a word read through its text and copied only
  where kept, utf8(ascii(b, lo, n))[j] = b[lo + j] (wordview); a map's table grows with its contents, its capacity a bound
  (ADR 0215, mapgrow); a table of words of one text the table of their segments, ADR 0189 (segtab); a read and the insert
  after it one probe, its answer injective by the involution σ(x) = −x − 2 (upsert). The working set went from 1.2 GB over
  20 calls to flat.
- **Containment is one forest**: a container owns what is moved into it, a read out of it is a borrow, and its drop glue is
  the fold over what it owns. Three containers now (a map's keys, a table's Strings, a word's bytes), one rule.
- **hamza's rule of the day, applied twice**: as fast as the target written by a good programmer, each gap classified after
  a profile (memory model, not built, compiler); and **the same algorithm compared**. G3's tally had been measured against a
  one-pass C (1.72× after upsert) where the program makes its table of words first, as Go's reference does; against the C of
  its own algorithm it is 1.25×, and the one-pass fusion is an optimization beyond parity.
- **A target module's interface is what it marks `pub`**, one rule for every module; a target's raw calls a program could
  misuse (FindFirstFileA, GlobalFree, FindTextEx) are now the target's own, and its scopes (`fileapi.search`) the program's.
- **A quotient's bound is its operand's**: the preimage of an interval under y ↦ ⌊y / c⌋ and truncation, which restored the
  old compiler's proof of a sum over a table of pairs.
- **Two wrong answers found before any commit**, by a witness's run on windows: the decision's comparisons kept across a
  loop's rounds made a binary search's facts [3, 3] (bookfindings); and growth capped at a constant 2³⁶ slots, which
  windows32 refused and which could stop a large claim's growth early (mapgrow).

## 3. Are we on the right track

### 3.1 The balance of effort

`python gauntlet/balance.py 7b04e96e HEAD`: **24.5 → 25.1 : 1**, the compiler 127,166 → 131,203 lines (`ir` +2,409 the
release pass's containment, segtab, copysink, the quotient's preimage; `eval` +1,365; `core` +170; `emit` +93); the
language's programs 5,193 → 5,228, the largest still TinyRetroPad's window (224); targets 11,041 → 11,252. The last
assessment said the next rounds must turn the balance by programs; this one did not. Its work was the compiler's: two
gauntlet programs made fast, a memory model's containment, an interface rule. The programs it added are small (G3's tally,
G4 on windows, the witnesses).

### 3.2 Precision and performance

- **Proofs**: 15,633 of 15,635 operations; 2,461 of 2,787 loops. The last assessment's 2,564 of 2,885 became 2,374 of
  2,694 when ADR 0214 counted ι's loops once a kept function; G4 and G3's tally on windows, their drop glues and growth
  added the rest, and upsert took nine away. The 326 unproven are the map's probes and the measures size-change termination
  does not read (CLAUDE.md's list).
- **The gauntlet on windows**, each a pair in one binary on a quiet machine: G4 **1.08×** (1.06–1.09); G3's tally **1.25×**
  (1.25–1.26). The other five unchanged since gauntlet-2026-11-16.
- **Compile time**: `-timing` (calibration 718 ms on one P-core, quiet), against its baseline at 0977fea8 (G4 on windows'
  first commit): **0.66×** the baseline's median, 88 compiles faster (merge 0.01–0.02×, bsearch 0.06–0.25×, freq 0.20–0.51×,
  ledger on windows 0.16×), and **four slower, confirmed by a serial pair, every one a map program on windows**: twosum
  2.06×, words 2.08×, wordcount-win 2.65×, generic-win 45× (its tally an entry point added since, so no like for like).
  Timed serially at each of the round's map commits, best of three, each `gen` in its own tree:

  | commit | wordcount-win | twosum |
  |---|---|---|
  | 0977fea8 G4 on windows | 835 ms | 526 ms |
  | fec62441, 5d35b132, bbff6d9e, 66060132 (release, words, keys, wordview) | 916–1,033 | 513–525 |
  | **d4e6966c a map's table grows (ADR 0215)** | **2,267** | **992** |
  | a214c635 … b2d510ff (G3's tally, strtab, segtab) | 2,254–2,313 | 971–995 |
  | 043598f6 upsert | 2,148 | 1,041 |

  The growth alone doubled them. Not profiled yet; the candidate is that each insert's `map-grow` is the growth's term
  inlined (its loop placing every key again), staged and decided at every insert. Not accepted; §5's item 1.
- **G3's and G4's gaps, classified** (upsert-2026-12-07): both compiler. G4's is our map's realization against a person's
  tuning of the same algorithm (a key's length in its slot, the load factor, the start); G3's, the words' segments read back
  out of their table.

### 3.3 Soundness: the round's findings

- Two wrong answers, each caught by a witness's run on windows before its commit (§2): the decision's comparisons kept
  across rounds; growth capped below a claim's slots.
- A proof lost by the rewrite (finding 311), found by the book session rewriting chapter 14, not by the check: the corpus
  had no program asking it. The gate (`TestGate`) compares outcomes, not representations, so a value moved from the word
  to the rung above passes it.
- New rules with planted faults: the release pass's containment (sixteen faults), segtab (three), copysink (three), upsert
  (two), the quotient's preimage, a target's `pub`, a cell's `x'`. Each fault fails its witness.

### 3.4 Process failures

1. **The assessment's count was mine.** The rule counts commits, and the book session's are commits: 52, not 26. The
   assessment is late by 22. The count is now `git log 7b04e96e..HEAD`, everyone's.
2. **I edited `ir/` while a full check ran over the same tree** (finding 311). The check was stopped and run again, half an
   hour lost; since then the work during a check is in a second worktree.
3. **A script's failure inside a chained background command went unseen**: `python …; go run ./cmd/check …` ran the check
   whatever the script did, its assertion failed on a line break, and the findings index's mark was not in the commit that
   claimed it (fixed in the next). A script is run and read before a long job, never chained in front of one.
4. **A ratio against another algorithm, quoted for a day**: G3's tally at 4.30×, 1.96×, 1.72× against a C with no table of
   words. hamza's rule now makes the reference the program's algorithm, and the memory holds it.
5. **A compile time read off the wrong tree**: two `gen` binaries timed in one tree, the newer reading the older's targets,
   8× faster; caught because it was too fast, and timed again each in its own tree.
6. **A cost written as "the check's sweep notes it"**: mapgrow's ledger left its compile time unmeasured, and it was the
   round's one compile-time regression, 2× on every map program on windows (§3.2), found only by this assessment's
   `-timing`. An unmeasured cost is not zero: a step that adds code at every site of an operation times one program serially.
7. Earlier in the round, each caught at once: a Python rewrite turned four CRLF scripts to LF; `roundtrip` given CLAUDE.md
   as its argument overwrote it (restored; examples run on scratch copies since).

## 4. What is left

The rewrite is done; what is open is what programs ask. The gauntlet's two windows gaps (1.08×, 1.25×), compiler work by
the rule. A map as a value (item 13), which G3's tally needs to be written as Go's is. 5(c), decided and owed. The book's
305, 306, 310, 313, 314, and 312 when chosen. ybc7289's compile. The merge's `ensure` and its run table. The dialog as a
value, whose surface is hamza's. Further Go packages. `cmd/build`'s test time.

## 5. The next plan

By hamza's rule (a wrong answer first, then what a program needs), and his rule of the day for the gauntlet:

1. **A map program's compile on windows** (§3.2, 2× since ADR 0215), by a profile first: the growth's term at every
   insert, which ADR 0214's shape rule may keep as one function. Then **G4 and G3 to parity** (item 15): G4's map realization against a person's tuning, each change measured on the pair (a
   key's length in its slot, the load factor, the start); G3's segments read back. Each gap classified again after.
2. **A map as a value** (item 13): read-only where passed plain, written where `linear`, copied into a `var`; then G3's
   tally written as Go's, the map carried by the fold.
3. **5(c)**: proofs counted per definition, the quotient of the staged instances by their syntax node.
4. **Findings 305 and 306** (items 11, 12): an entry point's result typed by its declared set; a set of tables of a fixed
   length.
5. **The book's 310, 313, 314**: a case of a choice's variant as a join point (the commuting conversion, its continuation
   shared, not copied); messages with their subject; a kept callback's `var` refused by its reason. 312 when chosen.
6. **ybc7289's compile**: a kept function over numbers of N.
7. **The merge's `ensure`, its run table.**
8. **The dialog as a value**: its surface, for hamza first.
9. Further Go packages by golib's method; `cmd/build`'s test time.
Q. `-timing` again at the plan's end.

### Deliberately not next

The two passes of G3 fused (deforestation): beyond parity, after item 1. ARM, Linux and macOS. Concurrency. `float` and
G5's F64 rendering (a wall). Formers. A refusal's facts in the program's names (312) before hamza's moment.

## 6. For hamza

1. **Push**: this assessment is the milestone you named; main passes the full check at every commit.
2. **The branch `cell-prime`** (d549d6b4) is the old compiler's draft of item 5, which the evaluator made unnecessary: it
   can be deleted.
3. **The dialog as a value**: its surface is yours to choose when item 8 comes.
