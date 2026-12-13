# Assessment: a test, a text and a tie (2026-12-13)

Taken because a plan finished, that of [assessment-2026-12-12](assessment-2026-12-12.md) §5, 13 commits after it (01595e2a). Three items of the next had begun by then, hamza having said to carry on: "let the algebra pick what is
next, anything that needs a program you come up with one, recreate a famous program or a famous algorithm".

## 1. What the plans asked for, scored

| item | where it is |
|---|---|
| 1, what is assumed of what is never run | **Done**: a lemma with an endless loop, or one that stops, had proved anything |
| 2, what is not built, asked by programs | **Done**: `gauntlet/notbuilt.txt`; more than a dozen entries were already built |
| 3, a table of integers of any size on windows | **Done** (ADR 0189 item 6), `partitions.oro` |
| 4, a sort promises its table's own elements | **Done** (ADR 0233), `anagram.oro` |
| 5, a refusal's facts | **Done** |
| found by 3: a test narrows how a value is held | **Done** (ADR 0234), `hailstone.oro` |
| Q, compile time on a quiet machine | **Done**: the median 0.62×, the table moved |
| 6, Go's packages | rsa, `math/big`'s Rat, netip's IPv6, jpeg, go/version, two escapers, textproto's keys |
| the next plan's 1, `decimal` by its path | **Done** (ADR 0235) |
| 1b, a text built in a loop on windows | **Done** |
| 2, a sort that keeps ties | **Done** (ADR 0236), `cards.oro`: radix sort, proven |

## 2. What this round established

- **A fact belongs to a name that begins where the fact does.** Three things this round were one. A test's arm renames what it tests, so the arm may hold it otherwise (ADR 0234). A claimed binder names what it claims, so its ends are
  known from there (ADR 0236). And where I gave a fact to the value itself, which has no beginning, the fact proved itself.
- **An owner is a property of a join, not of what flows into it.** A text was freed or not by whether its other source was a constant. The identity c ++ "" = c makes a constant one's own.
- **Stability is an order of positions**, with no ties at all, so it needed no promise of its own.
- **A library's function has a path.** `decimal` had none, and everything that went wrong with it came of that.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 01595e2a HEAD`: **25.4 → 25.3 : 1**.
- The compiler 142,166 → 144,721 lines, `ir` +2,330 of them.
- The language's programs 5,589 → 5,720, and the acceptance programs 3,740 → 4,202.
- The targets 15,466 → 15,791.

Four programs entered the corpus, 233 lines: `partitions`, `anagram`, `hailstone` and `cards`, which is 109, most of them its proof.

### 3.2 Precision and performance

- **Proofs**: 5,786 of 5,788 operations and 1,302 of 1,420 loops. What is left grew from 92 to 118: sixteen a sort's merges in new programs, eight the probes of windows' map in `eq`, which began to compile, four `partitions`' and one `hailstone`'s; three went.
- **Compile time**: judged, 0.62× the table. The first compile that sorts by a comparator waits 3 s more, the first on windows that holds an integer of any size 15; each once a machine.
- **Run time**: three million prices 1.33 → 0.41 s on Go and 6.4 → 1.8 s on windows, and there 2,543 → 3.3 MB. The gauntlet's windows cases within 2% but for the tokenizer, whose code is the same text in another place.

### 3.3 Soundness: the round's findings

**On main before this round, fixed in it**: `m / 2^32` on the browser; a map literal's computed key there; on windows a table of words that freed another's; `==` read from a file beside the program; `decimal(())` printing 0; a lemma that
does not end; `As4` of an IPv6 address, a panic of Go's behind a declaration with no condition; what follows a block in a library file dropped, its private names open; and on windows no text a program made was ever freed, nor one its
loops built.

**Made in it and caught before a commit**: a table asked of one allocator and given back to another, a crash; and `assert i == 5` accepted.

**The first was caught by a test that reads a file of 8,191 bytes, the second by one that expected a refusal**, and that by accident: the claim I wrote as false was true, and the one I replaced it with was accepted.

### 3.4 Process failures

1. **Two accepts gave a false reason.** 8f5b8023 said "byte-identical" where two programs changed, and the timing run put `msort`'s slower compile down to a library it does not use. Both were written from what I expected to see. An accept's
   reason is read off the list of changes, each line of it.
2. **A repair was seen to work while it was switched off.** The binder's ends looked for a former named `..`, which is `int`, and the small program I tried passed by its invariant. The fault is planted before the repair is believed, not after.
3. **`ORO_PLANTS` is read by `gen` and the tests and not by `build`**, so two runs "with the fault on" had none on. It cost an hour and is on the list below.
4. **A test that stops with its fault on fails the ones after it**: six false failures in one run. A fault is turned off by `defer`.
5. **The disk was left to fill**, 39 GB free to 7 in a day of checks, and hamza found it. The build cache is cleared after each round that ends in a commit.
6. **Of the last 15 checks, 7 failed** and one was stopped, five of the seven for tests whose faults the change had made visible another way. After a change to the prover or the evaluator, `cmd/gen`'s and `cmd/build`'s tests are run whole
   first, at ten and twenty minutes.

### 3.5 Direction

The programs asked for in this plan are small and famous, and each found more than it was written for: the partitions two wrong answers, the cards three gaps and a trap. That is the argument for the next plan's shape. What they do not
do is weigh on the language: the largest program is still `trp/window.oro`, 224 lines, since November.

## 4. The decisions

ADR 0233 to 0236. None was reversed. ADR 0236 records one that was built and taken out the same hour.

## 5. The next plan

By dependence, a wrong answer first, each with its program:

1. **A rule is a table in a claim, and a choice in a rule is known.** `before(h, n, v)` with h a rule is refused, and `alloc(array { if a[i] > 5 { 1 } else { 0 } : … })` is a table of nothing known. They complete ADR 0236 item 4's
   consequence, and the program is **the sieve of Eratosthenes, proven**: what is left is prime, and no prime is gone.
2. **K(ℕ\*) on windows, by the digits of π.** Gibbons' unbounded spigot, whose state is four growing integers. The standing measure is that windows is faster than Go, and it is 1.3× slower on the partitions. A profile first. With it the 15
   seconds the first such program waits.
3. **A map's values of any size**, by Catalan's numbers remembered in a map.
4. **A refusal that finds its counterexample**: a sort that is wrong is refused after 36 s, the prover having searched to the end for a proof of what is false.
5. **Go's packages**, between.

And small, when by: `build` reads `ORO_PLANTS`; a constant past the word that nothing asks for and a program returns; `compiletime.txt` keeps the outcome beside the time, so that a program that begins to compile is not called slower.

### Deliberately not next

The plain JVM; a union of two sorts; `float`; concurrency; Android's toolkit; carry chains on Go (one `Add64` of a library function no program is slow by); overloading (ADR 0235).

## 6. For hamza

1. **The plan of §5.** Nothing in it changes the surface.
2. **Push**, when you like: main passes the check at its last commit.
