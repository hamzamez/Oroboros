# States: what a statement reads and makes

Status: the specification of step 4 of [ADR 0294](../decisions/0294-a-thing-that-changes-has-a-name-for-each-state.md), 2026-12-25. Built on a branch and judged ([states](../../gauntlet/results/states-2026-12-25.md)). The derivation is [middle-research](../middle-research.md) §2 and §7. Two things read them, in every compile: the logic, to name an object with its state (`ir/stateat.go`), and the rule that what is lent is read while it is what it was, W18 and W20 (`ir/lent.go`); [epochs](../../gauntlet/results/epochs-2026-12-25.md). That the passes keep the order is asked under `ORO_STATES=1`.

## 1. What there is

**A place** is something whose content changes while its name does not. A function has these:

| place | what it is |
|---|---|
| an object of the host's that is the function's own | made here, and given to nobody who may keep it |
| a cell given to a host | `&x` |
| a leaf of a static slot | [ADR 0269](../decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md) |
| **H** | every object that others may reach, as one |
| **O** | what is seen outside: what is printed, and whether the program goes on |
| a held table | the tables of numbers or texts that one object keeps, as one: a call given a cell of that object writes there, and no other does |

Two objects are one place where one may reach the other. A table of numbers or texts reaches nothing, so it joins none: it has **owners**, whose states it is at (§3). A buffer of the program's, `var b`, is no place here: the IR has a value for each of its versions, and that value is its state.

**A state** is a pair, a place and a number, given once in a function. `s₀` of each place is what it holds at the entry.

**A statement** says `at`, the states it reads, and `to`, the states it makes, at most one of each for a place. A statement that makes p's state reads the one before it too: what it leaves is what was there, changed.

## 2. The rows

| statement | at | to |
|---|---|---|
| arithmetic, a table's read and store, whatever is pure and given no place | – | – |
| a call declared `pure` | the place of each object it is given | – |
| a call that is not | the place of each object it is given, H, O | each of those but the ones its `ensure` leaves as they are, H, O |
| a cell's read; its write | the cell | the cell, where written |
| a slot's load; its store | the leaf | the leaf, where stored |
| a loop not proven to end, `abandon`, a trap | O | O |
| the end of a path | H, O | – |
| `send`, `start` | H, O | H, O |
| `receive` | H, O | H, O: it may be anything a sender did |
| a claim φ | the place of each object it speaks of | – |

A place that several threads have ([ADR 0267](../decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md)) has no states. Nothing but its set is known of a read, and no order is asked.

**Whose an answer is.** Where the declaration says it is new, `r ↦ _`, it has a place of its own. Else it is of what the call was given that could hold it: a table is of any memory given, and an object of the *objects* given, since a table of numbers has none to hand out. Given none of these, it is anyone's, and its place is H.

**An object leaves its place** where a call may keep it, or where a function the host keeps has it, since any call after may run that function: from there its place is H. That is itself a making of H's next state, and the object's own place has no state after it.

## 3. What is lent

A value may be **at** a state: an element of a host's table, a key of a map's, a segment, a window, a function that captured any of these. Using it reads that state. What is made of it is at that state too, unless what is made is content and no part of the place, as a number, a text or a copy is.

So `at` of a statement is its row's, and that of each operand. Nothing else says who lends to whom.

- **A call given a part of what it changes** reads it at no one state: some of it before, some after. It is refused, and says to copy it first.
- **A length** is the window's own and reads nothing of what it shows.
- **A call given a cell writes what the cell held before**, and what it leaves there may be anyone's after. A cell made for `out T` holds T's zero, which holds nothing, so the first call given it writes no held table.
- **A table an object keeps** is held from after the call that keeps it, since what that call wrote was there before. One that others have too, a parameter or a constant, is read at the function's end.
- **A buffer of the program's** is at what it is: one name at a time, which W7 checks.

## 4. Where control divides

- **A choice.** Each arm begins at the states before it. The choice makes one state, `to`, for each place that an arm makes one of.
- **A loop.** Its rounds begin after what a path that goes *round* changes, and not what the way out does: `in` is of the first alone. For each place its body makes a state of, the loop has a state `in`, which its body begins at, and one it makes, `to`. A read in the body of what the body changes is at `in` or later, and never at the state before the loop.
- **A table's rule** is done once for each entry, so its entries are rounds: `in` is of each place the rule makes a state of. An entry that reads what the one before it changed reads it there, as in a loop. This line was missing until 2026-12-25, and a program went through it ([epochs](../../gauntlet/results/epochs-2026-12-25.md)).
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

One walk over the function the evaluator staged, before any pass (`ir/statename.go`). What may reach what is found first, over the whole function: a union of the objects one of which may be a part of another, and the owners of each table. Then each statement is given its states in the program's order.

It was specified as the evaluator's, statement by statement. That is not needed: the evaluator already writes each statement where the program has it. A pure read inside a table's rule stands where the rule is written, a function reads when it is called, and a copy that is made only where it is needed, after its window ended, is refused.

**A statement taken out** may be one whose state nobody reads: that is what "seen" was. So each reading is asked before and after whether the same calls made what it reads (`ReadsKept`).

**What the logic names.** A pure call's answer is named by the call and what it is given, and an object by its value and the state of its place where it is read. Two calls written alike are one name only while the place of what they made is at the state it was made at.

The IR's text says nothing of them, and no printer reads them.

## 7. How it is judged

This is how it was judged before it was let decide anything. The old rules stood then. The check runs after the last pass, under a switch, and on each of these it has an end that can fail:

1. **The corpus.** No program that compiles is refused, unless reading it shows a wrong answer.
2. **The 75 planted faults** of the files it is to replace: `window`, `epoch`, `effect`, `places`, `given`, `keptin`, `shared`, `taken`, `share`. Each is planted, and its own witness is run with the check on. Where the fault silences the old rule, the check has to speak. One missed for a reason that is not of its premises, a declaration that is false or two threads at once, ends the design.
3. **The cost**: 5% of the compile time summed over the corpus, on a quiet machine; and the number of states, which was counted at 6% of the names.

A fault of the check's own is planted for each line of §5 and each row of §2.

**The second judge** stays when the old rules go: a run of the function against a host that promises no more than its declarations say (`ir/hostrun.go`, under `ORO_RUN`). Each object holds when it last changed. The host changes what a declaration does not say it leaves, and answers anything its `ensure` allows. A run stops where a statement reads what has changed since, where a named state is older than what is there, and where a claim said proven is false. And what the function tells the outside is compared before and after pruning. It uses the declarations' words and none of the naming's reasoning. It found both holes above, which no test and no program of the corpus had.

## 8. The order of building

1. The type, the rows and the check, with functions written by hand as tests. Objects of the function's own, H and O.
2. The evaluator writes them for straight code, choices and loops. The corpus is run.
3. Cells and slots. Functions given to hosts.
4. What is lent (§3).
5. The 75, counted. The verdict.
