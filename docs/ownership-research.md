# Who owns what: one set of rules

2026-12-14, for step 7 of [carried-research.md](carried-research.md) §5, whose condition was met the day it was written: two faults of ownership were found in a pass ([ADR 0240](decisions/0240-a-value-given-and-kept-is-copied.md)). To be read against [pointers-research.md](pointers-research.md) (ADR 0084) and [containment-research.md](containment-research.md), which it does not
change: it says once what they say of each kind of object.

## 1. What there is

Five kinds of object have storage that a program's values share: a table, a text, an integer of any size on windows (a table of digits), the same on Go (`*big.Int`), and what a table holds of these. For each, somebody must answer the same four questions, and today each pass answers them again:

| pass | objects | what an operation does with an operand | who may own | a copy where two want it | what a death does |
|---|---|---|---|---|---|
| `release.go` | tables, texts, words in tables | a switch of 18 cases | greatest fixed point over moves | none | gives the storage back |
| `ownnum.go` | integers in tables | reads release's, changes five | the same | its own, in four places | gives it back, and what it holds |
| `contract.go` | integers (windows) | reads release's | classes of its own | its own | none |
| `textown.go` | constant texts | a list of three makers | classes of its own | its own | none |
| `bigreuse.go` | a loop's integers (Go) | `holders`, a list | a greatest fixed point of its own | none | a destination |
| `bigpool.go` | a round's integers (Go) | `borrows`, a list | another | none | the object is spare |
| `reuse.go` | a table's storage | release's output | | | the next table's birth takes it |

Three write the same copy (a value given while something else has it), two the same fixed point, and four say anew what an operation keeps. Both faults of ADR 0240 were in what one of them left out: a value given twice by one jump, and a value used after it was given. **The third of that kind is open**: a text used after a loop or a choice took it is never freed, since
only integers are copied there.

## 2. The algebra

It is linear logic's, read on SSA (Girard 1987; Wadler 1990; and for storage, Reinking, Xie, de Moura and Leijen 2021, whose counts are here static and one).

**A value of a kind with storage is a resource.** Of its names, one owns it. Two structural rules that a logic of truth has for nothing are here operations:

- *contraction*, one value where two are wanted: **a copy**. No program can tell, the values being immutable;
- *weakening*, a value nobody wants: **a death**, at the last use.

**Each operation has a signature of modes**, and it is the only thing an operation need say:

- of each operand: *borrows* it (reads, and keeps nothing), *takes* it (the storage is the result's, or is in it), or *keeps* it (it is somewhere no one follows: a host, an address);
- of each result: *made* here, *the operand's* (a π, an ascription, a set, a coercion), *lent* by an operand (read out of it, and alive while the owner is), or *nobody's* (a constant's data, what a host answers).

So `len : borrows → word`, `set : takes, word, takes → the first's`, `index : borrows, word → lent by the first`, a loop's jump takes each argument, a call of the program's borrows each and makes its result.

**What follows is computed once, for every kind.**

1. *Ownership* is the greatest set of names closed under: an owner is made here, or is a join of owners; it is not kept by anything; it is given at most once on a path, and not used after.
2. *Where a name is given and is no owner, or is still wanted*, and what takes it would otherwise own, **a copy is given**. That is contraction, stated once. It needs to know of a kind only how it is copied: a numeral's copy, `c ++ ""`, a table's `alloc`. Where copying is not worth it (a table of any size, which a program may mean to share), the kind says so, and
   the taker owns nothing, as today: a leak, and never a use after free.
3. *A death* is after an owner's last use, and the last use of what it lent, on each path that does not give it.
4. *What a death does is the kind's, on its target*: storage given back, with what is in it first; or the object made spare.
5. *What a birth does*: storage from the system; or one that died and fits. A round of a loop that makes k and loses k needs none from outside. That is a theorem of 1 to 3 and of the loop's balance, made + spare = lost + spare, the same for a table's region on windows and a `*big.Int` on Go.

**What is checked apart.** W11 and W12 read the result and believe none of it, and they stay. They are to read the same signatures, so a signature that is wrong is wrong for both: each is therefore asked of the run too (§4).

## 3. The design

- `ir/modes.go`: the signature of each operation, for every kind. One function, total: an operation it does not know *keeps* each operand, so what is forgotten is a leak and no more.
- `ir/own.go`: ownership, where a copy is owed, and the deaths, of any kind, from the signatures alone. It replaces the fixed points and classes of five passes.
- the kinds, each in one place: its types, its copy, its death, its birth.
- `release.go` and `bigpool.go` become what they do at a death and at a birth; `contract.go`, `textown.go` and the copying half of `ownnum.go` go.

## 4. The order, each step with what ends it

Status, 2026-12-15 ([ownheap](../gauntlet/results/ownheap-2026-12-15.md), [ownrule](../gauntlet/results/ownrule-2026-12-15.md)): steps 1 to 3 built. ADR 0240's two faults are found by the run alone and the corpus is clean under it; the one rule of copying is `ir/contract.go`, a join's copy weighed by the greatest fixed point and by what owning it frees, and a call's text its caller's where the callee makes it on every path. Inside K(ℕ*)'s instances the copies are the library's own text. Step 4, 2026-12-16 ([ownstep4](../gauntlet/results/ownstep4-2026-12-16.md)): Go's two passes read the modes and the one fixed point, a host's integer a resource of its own kind; their liveness is still their own.

1. **The signatures**, and release.go reading them. Ends when no emitted byte changes, and W11 refuses what it refused.
2. **The signatures are run.** An interpreter that has storage: a made value is a cell, a borrow reads it, a taken one changes hands, a copy is a new one, a death empties it. Reading an empty cell, or emptying one twice, is a fault; a cell left at the end with no name kept is a leak, counted. Random programs of every kind, and each fault planted.
   Ends when the two faults of ADR 0240, planted, are found by it, and the corpus has none.
3. **One contraction.** Ends when the three copies are one, and a text used after a loop took it is freed: the third fault.
4. **Go's two passes on the same.** Ends when they read the signatures and the one fixed point, and the digits of π are no slower.

## 5. Against

- *The kinds may differ more than they look.* A table's containment has rules an integer's has not: what fills it, what is lent out of it. They are then the kind's, and the question is whether what is left in common is more than the fixed point. If step 1 needs a kind's name in the signatures more than once, this is wrong.
- *The emitted code may change where an accident decided it.* Then it is judged as any change is.
- *It buys no speed.* What it buys is that the next kind, or the next operation, is said once; and the leak of step 3.
