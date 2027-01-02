# Assessment: what the redesign gave, and what it did not (2027-01-02)

Everything since [assessment-2027-01-01b](assessment-2027-01-01b.md): 96 commits, six decisions ([0331](decisions/0331-a-set-may-have-one-case.md) to [0336](decisions/0336-a-body-answers-what-it-leaves.md)), three merges and the batch this is written in. That one promised two things: that the steps of the redesign would be judged by right answers and by less code, and that if the compiler was not smaller at their end, a redesign of the analysis alone would be discussed with hamza.

## 1. The plan, scored

| item | where it is |
|---|---|
| ownership, step 5 | **built**: one row, `Prim.Left`, is read by every place that asks who has a thing after a call ([fate](../gauntlet/results/fate-2027-01-01.md)), and two paths that leave a thing alike are one ([meet](../gauntlet/results/meet-2027-01-01.md)) |
| speed where it was found | the solver makes less garbage ([solvergarbage](../gauntlet/results/solvergarbage-2027-01-01.md)); the first typing made for a second is gone ([again](../gauntlet/results/again-2027-01-01.md)); the differences known are found by their values ([zone](../gauntlet/results/zone-2027-01-02.md)). The store's small files, and the first loading of a target: nothing |
| step 7, a fact carried | **closed by a count**: it would save under 7% of a first compile ([carriedcount](../gauntlet/results/carriedcount-2027-01-01.md)) |
| step 8, a definition decided once | a definition lent a place or a table is compiled once ([ADR 0336](decisions/0336-a-body-answers-what-it-leaves.md)). The printed functions on disk: not measured |
| objects whose methods the system calls | a kept function may hold a table on every target, a loop over its state's table is written in place, six COM interfaces are taken off the headers |
| Android | the prototype is built: a printer in the language writes class files, and the nine programs of the gauntlet that Java has answer as javac's do ([classfile](../gauntlet/results/classfile-2027-01-01.md)). Not run on ART; no application |
| DirectX, by workers | DXGI, Direct3D 11, Direct2D with DirectWrite and WIC, each with a program that runs |
| the library | nothing: `show`, `json` and `csv` wait for their week |
| **not planned** | the book in five parts, 83 chapters, in main; the findings of its writing, and the raylib session's walls 60 to 65, mended; five answers of hamza's built (a set of one case, a false invariant refused, `2^-21`, `receive M` of a given set, an exported place answered) |

## 2. Right answers

Eight wrong answers were found, all in main, and mended. Seven passed the check: one was found by the raylib session, two came from what the DirectX declarations ran into, and four from trying a new thing beside its older sibling. The eighth was found by the check before this merge, by a test that runs a program and asks Windows whether it is right.

**Five of the eight are one fault**: a rule asked where a thing is made and not at another place where it begins, or is given.

| | asked at | not asked at |
|---|---|---|
| [fieldtable](../gauntlet/results/fieldtable-2027-01-01.md) | a table as an argument | a table as a field |
| [readtag](../gauntlet/results/readtag-2027-01-02.md) | a variant made here | one read out of a table, a map, a loop's variable |
| [pairs](../gauntlet/results/pairs-2027-01-01.md) | each value of a relation | the two together, through a loop |
| [filledparam](../gauntlet/results/filledparam-2027-01-02.md) | a table made here | one lent by a caller, or handed back by a call |
| [zerohanded](../gauntlet/results/zerohanded-2027-01-02.md) | an answer made here, or the empty table answered here | one that another function answered and this one hands on |

Step 5 was this fault's mend for one question, who has a thing after a call, and the fifth shows where it ends: who made what a call answers was asked apart, at two places.

## 3. Has it shrunk

**No.** 190,701 → 192,717 lines without tests and generated tables (`core`, `eval`, `ir`, `emit`, `presburger`): 2,511 added and 416 taken away. What was added is what programs asked for. What was to be taken away by step 5 was mostly conditions inside functions that stay.

So the promise of the last assessment is due, and my view has changed in writing this. The size is a poor measure of the fault: a rule that is missing at one of three places makes a compiler shorter, and wrong. What the five above share is that **a value is given its fact in many places**: in the analysis of ranges alone 25 assignments and 73 uses of a helper, in the functions for a parameter, a call's answer, a join, a loop's variable, a λ's parameter and each operation. A rule about *what a value may be from its beginning* has to be written at each.

**What I would propose, and not a rewrite**: one door, `born(v)`, through which each value of a function gets its first fact, in the analysis of ranges, in the typing and in the shapes of content; each rule asked there once. It is the algebra's reading of SSA: a value has one definition, so what is known of it from its definition is said once. It is measured by a count: the rules that stand at more than one place today, and after. It is a question for hamza (§8).

## 4. What this round established

- **A count decides what an argument does not.** Step 7 had a design and a goal, and was closed in an hour by counting what it could save.
- **A test that counts found what answers did not show.** A file's bytes were taken for zeros by the analysis and printed rightly all the same. What showed it was one body opened where the test wanted none.
- **Witnesses go blind without anybody's fault.** Five tests saw nothing of the fault they are for, since another rule had begun to prove the same thing, four of them on main. They are left to the night's check, so a merge says nothing of them. One of them led to a rule I thought dead: of 477 programs exactly one needs it.
- **A run with values is worth more than a proof that fails.** A false invariant is now refused with a table and numbers at which it goes wrong, in under a second.

- **A mend for a wrong answer refused a right program, and no check would have said so.** After the mend of `filledparam`, a function that sorts the table it is lent was refused: what `sort.Ints` writes was taken for any integer, though its declaration says that it leaves the same elements. Nothing in the corpus, the book or the tests sorts a table it is lent. It was seen by writing the refusal's words. The question had been asked rightly in another analysis already, so this too is §3's fault.

- **The emission step is no formality.** The round before it compared 954 compiles and called them alike. The step then refused two of them: one way of compiling had been lost to a fault of the compiler's, and the next way hid it ([jsonplaces](../gauntlet/results/jsonplaces-2027-01-02.md)). A sweep that compares what comes out is to ask for that note too.

## 5. Process

- **Two of my notes were wrong**: that a test passed on main which fails there, and that a doubly built program was compiled by the new compiler when its build had failed. Both were seen by asking again. A build and its run belong in one command joined by `&&`.
- **A name was taken without looking**: an example file of the book was replaced by another of the same name, and the chapter that used it failed in the round.
- **The check before the merge ran three times**, 55 minutes, 54 and 4. The rounds before it chose their tests by the compiler's files that had changed, and 71 tests that run an example whose code had changed were never run. A round now takes both.

## 6. The measures

- **The balance**, `python gauntlet/balance.py`: **7.4 : 1**, the same.
- **Proofs**: 33,268 of 33,270 operations inside their word → **33,536 of 33,538**; loops proven to end 11,061 of 11,253 → **11,373 of 11,566**.
- **Languages against their references**: not run again since [gauntlet-2026-12-31](../gauntlet/results/gauntlet-2026-12-31.md).
- **Time of a compile**, on a quiet machine: weblog 6.0 s, freight 18.8, stein 14.4; the class-file printer, the longest there is, 87 → 71 s.

## 7. The next plan

By dependence:

1. **A night's check** after the merge, now that the witnesses see again.
2. **Android**: the classes run on ART; then the first application, with Views, which asks for the objects whose methods the system calls.
3. **Where a value begins** (§3), if hamza agrees; until then, counted.
4. **The printed functions on disk**, if a second compile's profile says that it pays.
5. **Loops**: a turn recorded once, bounds of differences, closed forms.
6. **The library**: `show`, `json` and `csv` out of `next` after the 8th; `json.read` says why it refused.
7. **Beside it, by workers**: Windows' declarations by need, each with a program.

**Deliberately not next**: CLAUDE.md's list; Direct3D 12 and WinUI, before 2.

## 8. For hamza

1. The push of main.
2. §3: one door where a value begins, in place of a redesign of the analysis.
3. Should an `assert` that is false at a value its header allows be refused where it is written, as an invariant now is? 111 definitions have one, and none would be refused.
4. How a library says in its own words why it refuses a set.
