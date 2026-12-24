# Assessment: processes on every target, objects the host calls, and a world built closed (2026-12-24, second)

236 commits since [assessment-2026-12-24](assessment-2026-12-24.md), in two batches. Late by the rule of 30: the workers' branches again. The full check passed on `a46d131e`, and main is there with the baseline it accepted (`4076cfc3`). A second branch, `methods3`, holds what was built after; what is only there is said so.

## 1. The plan, scored

| item | where it is |
|---|---|
| 1, processes | **Built** on Go, the browser and windows, with the supervisor, the clock and Go's own channels. Left: what they cost, measured on a quiet machine; a dead process's tables on windows; **the outside** (§2) |
| 2, a type whose objects never change | not begun: no program asked |
| 3, the browser as its readers want it | **Built**: a list and a shorter call where the standard has one function (ADR 0280), JavaScript's own strings (0281), a plain value where an `Option` is taken (0282), a dictionary a record (0285). Left: saying of each function whether it throws |
| 4, the Go target's review | **Done**, wrong answers and style; what 6,052 declarations say of Go's functions is asked of those functions in each check |
| 5, methods the host calls | **Built on Go** for five interfaces (ADR 0284), two more on `methods3`. The method that answers an object waits for hamza |
| 6, one resolution of names | not begun |
| 7, the hosts whole | Windows' third stage: 43.3% of Win32 can be used |
| 8, the book's findings | 360 to 364 and the ones before, but for what is listed |

## 2. What this round established

- **Three wrong answers are in main, and are mended on `methods3` only**: a table given whole to one lent to a host's function; a message sent from a function the host keeps; an object of everybody's changed inside a handler. They are the next batch's first reason.
- **The language's world was built closed.** A process hears only processes. A timer, a click and a request are senders too, and a program could already hand one an address: it compiled, lost its messages on Go, and could stop with "nothing can happen" while a timer was due. hamza found the thread by asking why the clock's library has a word nobody else may use. *A private name is a sign that an operation is missing.* [outside-research](outside-research.md).
- **An object of the host's is a record of functions over one cell**, and each function is held to the header the host's callers read. No word was added for it.
- **A permission is had from somewhere.** What a call changes alone must be the program's own, and a host's answer is so only where its declaration says it is new. Until this was asked (on `methods3`), a handler could change what every request reads.
- **A cell with no stated set has one**: the least that holds of its stores. A count kept between a host's calls needs no range by hand.
- **The wrong answers of the round come of two causes**: something kept past the moment it was true of, and something shared by two that each took it for its own.

## 3. The measures

- **The balance**, `python gauntlet/balance.py 13dad333 HEAD`: **9.9 → 9.1 : 1**. The compiler 180,425 to 190,523 lines, the language's programs 18,274 to 21,039. The declarations of hosts 57,475 to 127,341 lines, counted in neither.
- **Proofs**: 12,044 of 12,046 operations and 2,937 of 3,019 loops, from 11,691 of 11,693 and 2,696 of 2,777.
- **Emitted text**: 382 runs changed or new, 26 by a renaming alone, accepted.
- **Compile time**: not judged. The emission step's median reads 1.17 times the baseline, on a machine in use: a reason to measure, and no measurement.

## 4. Process

- **The check ran four times to pass once.** The first, an hour and a half, failed 20 tests, nearly all because a message, a count or a list had changed and the test that quotes it had not been run. The second was ended by the check's own memory guard: I had run tests beside it while it compiled. The third found
  a chapter that quoted names a later mend had changed, and a program with two texts. The fourth passed. Each continued the one before, so no test ran twice on what it reads. *What a step changes in words is looked for in the tests before the check, as what it changes in meaning is.*
- **The two sweeps of an accept earned their time**: the order two tables were given back in was a map's order in Go, so `examples/win/drivers.oro` had two texts, both right. No other of 268 programs did, asked three times each.
- **ADR 0277 cited a design and built another.** It was marked "by derivation" and nobody compared the two. *An ADR that says it builds a document's section quotes the sentence it builds.*

## 5. The next plan

By dependence, a wrong answer first:

1. **The next batch into main**: the three wrong answers above, the library's `time` with a message for later and `idle` gone (ADR 0286), a message from outside on Go and the page (ADR 0287), and `remove(m, k)` as a function (ADR 0288). Built; its emission and its full check are left.
2. **The outside on windows**, which keeps no function yet.
3. **What an edit proves again**, counted, before any store of proofs is changed.
4. **What is owed a quiet machine**: processes against programs by hand, and the compile time of this round.
5. Methods that answer objects, by hamza's answer; COM after.
6. One resolution of names. What throws, on the page. The hosts, by workers. The book's findings.

**Deliberately not next**: CLAUDE.md's list.

## 6. For hamza

1. **The push of main.**
2. [answered-objects-research](answered-objects-research.md) §6, two questions.
3. To read when there is time: ADR 0278 and 0280 to 0285, and on the next batch 0286 to 0288.
