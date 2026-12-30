# Assessment: what a second reading finds (2026-12-30)

Three batches since [assessment-2026-12-29](assessment-2026-12-29.md), eleven new ADRs ([0310 to 0320](decisions/README.md)), 225 commits. The short check decides a merge now (hamza, 2026-12-29); the night's check ran whole on the second batch and found no wrong answer.

## 1. The plan, scored

| item | where it is |
|---|---|
| 1, the check asks less | The short check decided its first two merges. This one took four starts, the first three stopped by what §2 says of the merge check; the fourth asked everything again in 1 hour 15 minutes, 8 hours 14 minutes of work, with 159 tests left to the night |
| 2, a definition decided once | A body's header says what its caller must know of its parts, and all six of raylib's games open nothing but one body of Roundelay. They still compile 2 to 34% slower with bodies apart than in place |
| 3, the library | A definition over a set, its own argument (ADR 0311); a definition by the cases of its set, so `show` and `json` are the library's (0317); a list by `cons`; `next/compare`, an order of any set by its parts; `heap` and `fenwick` over any set and operation. Left: the other containers' headers, rows of CSV by their record everywhere, and the names out of `next` |
| 3, a target of its own | A target's printer is a program of the language (0315), and one exists outside this repository, GLSL's, written without touching the compiler (raylib's session) |
| 4, a quiet machine | nothing: owed as before |
| 5, beside it | a target is loaded once, by what the program reaches, and no second time whole (hamza); numbers with a point in tables, JSON and text; 164 more of Win32 by hand and by draft |
| **asked by hamza**: a book of the compiler | written from the code, in `oroboros-data`; reading it all found six faults, 14 empty files and some 40 functions nobody calls ([pairsjoined](../gauntlet/results/pairsjoined-2026-12-30.md), [bookfindings](../gauntlet/results/bookfindings-2026-12-30.md)) |

## 2. What this round established

- **Wrong answers are still there to be found, and other people's programs find them.** Fifteen went into [wrong-answers](wrong-answers.md) in two days, among them false claims proven: a quantifier's variable that a parameter's name captured, an order of texts, a claim about every element that outlived what it spoke of. Most came
  from the library's own programs and raylib's, few from a random search.
- **A rule that proves more hides older faults.** Each batch, tests that plant a fault stopped seeing it, for the program was now right or folded away. The list of tests that watch the files changed is what finds them, before the check.
- **A second load hid a gap.** Asking the whole target again when the part failed made four programs compile that should have said what was missing. A fallback is where faults go to live.
- **A term shared in memory is a tree when written out.** Twice a compile did not end, or took 7 GB, on 2⁶⁴ parts nobody had counted. What is written out is asked its size first.
- **The merge check found what my own rounds did not**: a compile of the library's columns that took 4 GB, because a loop of unknown length was opened 64 times in each of the 64 rounds of the loop around it. It was the batch's own fault, and it had passed every test named by hand. The check now puts a compile aside when memory runs short, as it did a test, instead of ending itself.
- **The solver is not what is slow** ([solvers-research](solvers-research.md)): on some 3,200 of its questions it is about as fast as Z3 and never contradicts it. What is slow is how much is asked, and running a claim that is false.
- **The judge can be wrong too.** It stopped a right program by taking a host's word for the program's proof, the name of the call being cut at the wrong letter.

## 3. The measures

- **The balance**, `python gauntlet/balance.py`: **7.1 → 7.2 : 1**. The compiler 237,630 lines, 48,906 of them tests; the language's programs 32,882; the declarations of hosts 140,018. It grew by 9,900 lines and the programs by 850.
- **Proofs**: 32,627 of 32,629 operations inside their word, from 32,555 of 32,557; 10,701 of 10,957 loops proven to end, from 10,724 of 10,980: 23 loops fewer, each of them a proven one, and the 256 unproven the same in number
- **Languages against their references**: the gauntlet not run this round.

## 4. Process

- **An old executable was timed**, for the third time in three rounds: the build had failed on a list of faults not written anew. The build and what uses it are chained, and the list is written first.
- **Programs outside the corpus were asked last**, and found the batch's one real regression. They belong before the long runs: 84 programs take four minutes.
- **The round before a merge now takes longer than the check.** It asks what the check does not (other people's programs, bodies apart, claims run whole), and some of what it does.

## 5. The next plan

The plan in force stands. By dependence:

1. **A loop is solved, computed or said, and not guessed** ([solve-research](solve-research.md), hamza): first a count of the loops whose proofs rest on a guess. Then the facts a proof needed are kept, and the models.
2. **Reading a variant from JSON** by `case` of a text whose arms are the constructors (hamza, 2026-12-30).
3. **The library's names leave `next`**: the other containers over any set, then the examples of the study written anew in the new forms.
4. **The check's memory**, which is what it waits for: the largest test process, and the check's own.
5. **A definition decided once**: what is left of bodies apart, so that a large program compiles faster so than in place; then windows' factoring taken out.
6. **A target told which loops are folds** (ADR 0316), when the GLSL target asks.

**Deliberately not next**: CLAUDE.md's list.

## 6. For hamza

1. The push of main, and `go -C C:\d\oroboros install ./cmd/oro` for the new compiler.
2. A table of C's `float` given to C: the question written with examples, owed by me.
