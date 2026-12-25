# States: what a statement reads and makes

Status: the specification of step 4 of [ADR 0294](../decisions/0294-a-thing-that-changes-has-a-name-for-each-state.md), 2026-12-25. Nothing of it is built. The derivation is [middle-research](../middle-research.md) §2 and §7. While it is built nothing reads the states but one check, beside the old rules.

## 1. What there is

**A place** is something whose content changes while its name does not. A function has these:

| place | what it is |
|---|---|
| an object of the host's that is the function's own | made here, and given to nobody who may keep it |
| a cell given to a host | `&x` |
| a leaf of a static slot | [ADR 0269](../decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md) |
| **H** | every object that others may reach, as one |
| **O** | what is seen outside: what is printed, and whether the program goes on |
| **N** | the names not yet given, which whatever makes an object reads and writes |

Two objects are one place where one may reach the other. A buffer of the program's, `var b`, is no place here: the IR has a value for each of its versions, and that value is its state.

**A state** is a pair, a place and a number, given once in a function. `s₀` of each place is what it holds at the entry.

**A statement** says `at`, the states it reads, and `to`, the states it makes, at most one of each for a place. A statement that makes p's state reads the one before it too: what it leaves is what was there, changed.

## 2. The rows

| statement | at | to |
|---|---|---|
| arithmetic, a table's read and store, whatever is pure and given no place | – | – |
| a call declared `pure` | the place of each object it is given | – |
| a call that is not | the place of each object it is given, H, O | each of those but the ones its `ensure` leaves as they are, H, O |
| a call that makes an object | N beside | N beside, and the new object's first state |
| a cell's read; its write | the cell | the cell, where written |
| a slot's load; its store | the leaf | the leaf, where stored |
| a loop not proven to end, `abandon`, a trap | O | O |
| `send`, `start` | H, O | H, O |
| `receive` | H, O | H, O: it may be anything a sender did |
| a claim φ | the place of each object it speaks of | – |

A place that several threads have ([ADR 0267](../decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md)) has no states. Nothing but its set is known of a read, and no order is asked.

**An object leaves its place** where a call may keep it: from there its place is H. That is itself a making of H's next state, and the object's own place has no state after it.

## 3. What is lent

A value may be **at** a state: an element of a host's table, a key of a map's, a segment, a window, a function that captured any of these. Using it reads that state. What is made of it is at that state too, unless what is made is content and no part of the place, as a number, a text or a copy is.

So `at` of a statement is its row's, and that of each operand. Nothing else says who lends to whom.

## 4. Where control divides

- **A choice.** Each arm begins at the states before it. The choice makes one state, `to`, for each place that an arm makes one of.
- **A loop.** For each place its body makes a state of, the loop has a state `in`, which its body begins at, and one it makes, `to`. A read in the body of what the body changes is at `in` or later, and never at the state before the loop.
- **A function given to a host's call.** Its body is a loop's: the places that the call, the function, and the call's other functions make states of are `in` for each of the functions. The call's `to` is after them all.
- **A function a host keeps** has H and O for its own, and what it captured is in H from the call that keeps it.
- **A process's step** begins at any state of H.

## 5. The law

> An order of the statements is right if every operand is made before it is used, and every statement finds each place at the state it reads.

Proof: middle-research, Theorem 1. **The check** is that sentence, done: walk the function in the order it is printed, holding for each place the state it is at.

1. At a statement, each (p, k) of `at` is what p is at. If not, the refusal names the statement that made what is there now.
2. After it, each (p, k) of `to` is what p is at.
3. An arm, a body and a function begin as §4 says. Where one ends with p at another state than it began, the statement around it has p in its `to`.
4. No state is made twice.

It holds no rule about windows, or ends, or what is kept: they are in the rows. It searches for nothing, and takes one step a statement.

3 is what finds a statement that a pass put in without saying what it does. 4 is what finds a body copied and not renamed.

## 6. Who writes them

The evaluator, at the one place where it writes a statement (`ev.emit`), from what the call declares and what it knows of each object: its own, or H. A value it holds and has not written yet, a rule or a function, is at the states where it was made. Where it is needed at another, the program is refused, or it is made where it was said, as [ADR 0216](../decisions/0216-a-cells-value-that-is-a-table-is-a-copy.md) does for a table given to a `var`.

A pass that moves a statement moves its states with it, and the check says whether it might. One that copies a region gives the copy's states new numbers, where it gives its values new names. One that leaves a statement out may do so where its `to` is read by nobody: that is what "seen" was. One that puts in a statement that makes a state must say so; the check finds the one that does not.

The IR's text says nothing of them, and no printer reads them.

## 7. How it is judged

The old rules stand. The check runs after the last pass, under a switch, and on each of these it has an end that can fail:

1. **The corpus.** No program that compiles is refused, unless reading it shows a wrong answer.
2. **The 75 planted faults** of the files it is to replace: `window`, `epoch`, `effect`, `places`, `given`, `keptin`, `shared`, `taken`, `share`. Each is planted, and its own witness is run with the check on. Where the fault silences the old rule, the check has to speak. One missed for a reason that is not of its premises, a declaration that is false or two threads at once, ends the design.
3. **The cost**: 5% of the compile time summed over the corpus, on a quiet machine; and the number of states, which was counted at 6% of the names.

A fault of the check's own is planted for each line of §5 and each row of §2.

## 8. The order of building

1. The type, the rows and the check, with functions written by hand as tests. Objects of the function's own, H and O.
2. The evaluator writes them for straight code, choices and loops. The corpus is run.
3. Cells and slots. Functions given to hosts.
4. What is lent (§3).
5. The 75, counted. The verdict.
