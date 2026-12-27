# Who owns what: one set of rules

2026-12-14, for step 7 of [carried-research.md](carried-research.md) §5 ([ADR 0239](decisions/0239-what-is-known-is-carried-and-a-fit-is-owed-where-a-value-is-read.md)). **Revised 2026-12-24** against processes, messages and answered objects, which it was older than. Every program below was compiled and run; line numbers are of `007e2801`.

**The answer in short.** Steps 1 to 4 of the first version are built (§6), and each operation has a row that says what it does with what it is given. **Three programs print a wrong answer today**, in main too, and all three come of rows that are missing or untrue: what a function captures, what is read out of a table that does not own its elements, and what a function of the program does for its caller.
One closure law and one computed row mend them. Messages and processes are then two more containers, and need no rule of their own.

## 1. Three wrong answers

**A. Go: a number held by a function the host keeps is written over.**

```oro
use io
use int
use go/sync
use go/sync/WaitGroup
export fn main() () {
    w = sync.NewWaitGroup()
    loop i = 1, x = 3 { i > 6 -> (); else -> {
        y = x * x + i
        ignore(WaitGroup.Go(w, fn() { ignore(io.print_line(int.decimal(i) ++ " " ++ int.decimal(y))) }))
        again(i + 1, y) } }
    ignore(WaitGroup.Wait(w))
}
```

It should print `1 10`, `2 102`, `3 10407`, up to `6 137595585520509255456506150139402`, in some order. Each `i` is right and each `y` is one of the last two, since the `*big.Int` is the next round's destination. It is a data race too. The same with `time.AfterFunc`, and with a number made and dropped in one round, by the other pass.

*Why*: a function has no row. `release.go:259` ends the loan of what it captures at the call that is given it, whether that call keeps it or not. `KeptFns` (`callback.go:272`) knows which are kept, and ownership does not ask it.

**B. Windows: a key read out of `keys(m)` is read after the map is given back.**

```oro
use io
use int
fn next(i ∈ 0..9) (String) {
    var m := map(4)
    m["key " ++ int.decimal(i)] := i
    ks = keys(m)
    if len(ks) > 0 { ks[0] } else { "none" }
}
export fn main() {
    loop i = 0, s = "" { i >= 5 -> ignore(io.print_line(s)); else -> {
        k = next(i)
        ignore(io.print_line("text number " ++ int.decimal(i)))
        again(i + 1, k ++ ", " ++ s) } }
}
```

Go prints `key 4, key 3, key 2, key 1, key 0, `. Windows prints `key 4, key 3, 2, key 1, key 0, ` on this branch, and on main it ends at an illegal instruction, having asked for 1.7 TB. Nothing here is unusual: a map, its keys, the first of them.

*Why*: `release.go:434` lends an element by its table **only where the table owns its texts**. `ks` borrows its texts from `m`, so `ks[0]` is lent by nobody and `m` dies before it is read. W11 reads the same line, so the check is blind to it.

**C. Windows: a table given to a definition, which gives it to a host that keeps it, is given back under the host.**

```oro
fn note(t ∈ Array(0..255), k ∈ 1..40) (0..1000) { …; ignore(held.put(k, t)); n }
```

`held.put` is `TlsSetValue`, declared for the test without `ensure p' ↦ _`, so it may keep p. Ten tables of different lengths are noted and their lengths asked back: `6 6` five times, for `100 500`, `200 400`, `300 300`, `400 200`, `500 100`, which is what it prints with `ORO_NOFACTOR=1`. So **inlining changes the answer**.

*Why*: `modes.go:149` and `signature.go:24` say a function of the program keeps nothing it is given, by the frame rule, W13 being the check. W13 (`progfunc.go:678`) asks only that a parameter is not *answered*. A program reaches this wherever a declaration leaves `x' ↦ _` out: a scan of `targets/win32` finds 1,915 impure declarations with such a table or text.

**Tried**, in a copy of `release.go` with nothing in the tree changed: the condition at line 434 removed, and a kept function's captures marked as escaping. A's three programs and B's five then print as they should. C was not tried, and the corpus was not compared.

## 2. The table as the code has it

*Lends* means read and given back; *takes*, the storage is the result's or in it; *keeps*, it is somewhere no one follows.

| operation | what is given | what is answered | decided at |
|---|---|---|---|
| read `t[i]` | lends t | lent by t, **only where t owns its elements** | `ir/modes.go:53`, `release.go:434` (B) |
| `len`, a table's storage | lends | | `modes.go:58` |
| store `b[i] := v` | takes b, puts v in it | b's | `modes.go:62`; texts `release.go:386`, numerals `ownnum.go` |
| freeze | takes | the same storage | `modes.go:70` |
| a field in and out of a struct's cell | takes, else keeps | the same | `modes.go:78` |
| a table or a text made | what is stored is put | made | end of `modesOf`, `release.go:447` |
| a map's value or a table put in a `var` | copied | made | `eval/eval.go:1583`, `:1638`, `eval/call.go:1584` (ADR 0216) |
| a map's growth | takes the old | made | `modes.go:137` |
| a key put in a map; read out of its cell | put; lends the map | lent by the map | `modes.go:141`; `:132` |
| join, back edge, break | takes each, or copies | the operand's | `release.go:189–330`, `:952`, `:970`, `contract.go` |
| call of a host | what `Lent` says: lends or keeps | a text is made; a table nobody's | `emit/signature.go:23`, end of `callModes` |
| call of the program's | **lends all** | made | `modes.go:149`, `signature.go:24` (C) |
| a function made | **no row**: its captures are lent at the call that takes it | | `release.go:259`, `:1675` (A) |
| message sent, process started | **keeps all, for good** | | `modes.go:146` |
| message received, state of a process written | **no row** in the scheduler | | `ir/schedule.go:751`, `:872`, `:1152`, `:1336` |
| death of a value | | storage given back, contents first | `release.go:1130`, `ownnum.go:165` |
| death of a process | | **its row freed, not what is in it** | `schedule.go:1414` |
| a host's object given up, or new | `where p ↦ _` takes | `ensure r ↦ _` | `emit/taken.go`, `ir/taken.go` (W19) |

### Said twice

- What keeps an operand is `Lent`'s to say, and it is asked again, each time with exceptions of its own, by `statename.go`'s `call`, `window.go:324` until 2026-12-25 (the receiver, what it was kept in), `given.go:159` (a niche's test), `keptin.go:168`, and `inorder.go:81`.
- For Go's integers it is said three times: `objectModes` (`modes.go`), `borrows` (`bigpool.go:300`), and `holders` with `readAfter` (`bigreuse.go:383`, `:417`).
- That what a kept function captures lives on is said by `callback.go:272` (its table is made for good), by `shared.go:19` (it may be shared), and by Go's printer, which copies the loop's variable and not the number it names.

### Said twice, and not the same

- **A program function**: `modes.go:149` and `signature.go:24` say it keeps nothing; `keptin.go:176` says it may keep anything (`!p.Program`). The second refuses more than it must, and the first is C.
- **An element read**: `modes.go:53` lends it always, `release.go:434` sometimes. That is B.
- **A function's captures**: kept for `callback.go`, lent for `release.go`. That is A.

Each of the three disagreements about ownership was a wrong answer.

## 3. What is missing, and what it costs

The most memory each program held. It is no timing, and the machine was shared:

| program | windows | Go |
|---|---:|---:|
| 100,000 messages of a table of 1,000 bytes, each answered before the next | 103.0 MB | 19.9 MB |
| 1,000,000 messages of a short text, likewise | 79.8 MB | 13.4 MB |
| 10,000 processes started with a table of 10,000 bytes, one after another | 121.6 MB | 34.9 MB |
| 10,000 processes with a `var b` of 10,000 bytes, each ended by `abandon` | 162.4 MB | 18.3 MB |
| the same, each ended by its last line | 3.7 MB | |

So a `var` is given back when its process ends and not when it dies; a message's table and a process's arguments are never given back.

Found on the way, correct programs refused, and one that should be:

- **A definition that sends, called twice, does not build on windows**: `mail#kept: (call #self:… ) has no template on target windows`. It is kept as a function, which the pass over processes does not see. Go prints `40 60`.
- A process on windows that computes past the word: `nat.rem: a process has a step that is not proven to end`. Go runs it.
- A message `'n(0..2^200-1)`: the processes' one function does not verify (W5), on both.
- ~~**Accepted, and it leaks**: a host's object that must be given up (`where p ↦ _`), answered to the program inside a `Result` and never given up.~~ Refused (W19), as without the `Result` ([shortcut](../gauntlet/results/shortcut-2026-12-26.md)).
- ~~`keys(m)` of a `var` map with an `again` after it: *a map buffer around a jump*.~~ Accepted ([mapjump](../gauntlet/results/mapjump-2026-12-27.md)).

## 4. The algebra

**A value with storage is a resource**, and what a program may do with it is a view of separation logic ([pointers-research](pointers-research.md), ADR 0084):

- `x ↦ v`, whole: mine alone. I may write it, give it, or end it;
- `x ↦_q v`, a part of it, 0 < q < 1: lent me. I may read it (Boyland 2003);
- `□ x ↦ v`: everyone's for good. All may read it and nobody ends it. A constant's data is born so.

**A row is a triple**, and there are three for an operand:

| | the triple | after it |
|---|---|---|
| lends | {x ↦_q v} f {x ↦_q v} | the caller has it |
| takes | {x ↦ v} f {r ↦ …} | the result has it, or it is in the result |
| keeps | {x ↦ v} f {□ x ↦ v} | nobody ends it |

*Keeps* is the freeze x ↦ v ⊢ □ x ↦ v, from which there is no return. So it is always safe to say of what nobody has described, and its price is a leak. That is ADR 0261's order (unsaid is the top), with *takes* added. A host that may write what it keeps is ADR 0261's other column, unchanged here.

**Two structural rules are operations** (Girard 1987, Wadler 1990). Contraction, one owner where two are wanted, is a **copy**; weakening, an owner nobody wants, is a **death**. Perceus (Reinking, Xie, de Moura and Leijen 2021) has the same two contexts, borrowed and owned, and a *count* for contraction: `dup` for a copy, `drop` for a death. Its theorem is that nothing unreachable is held at any step, cycles apart.
Its count and our copy differ in cost and not in meaning, the values being immutable.

**The law that is missing.** Some results are neither made nor taken: they are *lent by* an operand, written here `r ◁ x`. Then:

> **If r ◁ x, x is used wherever r is used, and whatever keeps r keeps x.**

◁ is transitive, and it does not ask who owns x: a view cut out of x's view ends before x's does. Its rows:

- `t[i] ◁ t`, always, where the element has storage;
- `keys(m) ◁ m`;
- `fn(…) { e } ◁ z` for each z that e captures.

The third is the row a function never had. A function lent to a call ends there, as `consumer` places it today; where the call keeps it, its captures are kept. **A and B are this one law.** The condition at `release.go:434` and `consumer` stood in its place.

**A program function's row is computed**, not declared. For a parameter it is the join, over its uses in the body, of what each use does, in the order *lends* < *takes* < *keeps*. With no recursion (ADR 0014) calls are a finite order, so one pass from the callees up computes it. Ullrich and de Moura (2019, §5.2) infer theirs in the same way, by a fixed point since they have recursion.
The frame rule stays and says what it always did: what is *not* reached is untouched. **C is this.** `ensure x' ↦ _` on a program's own function is ADR 0261's item 4, and this row is what decides it.

**Containers.** A container has three rows, whatever is in it: *put* takes, *take out* makes, and its death is the death of each thing in it. A table of texts is one today, and a table of numerals is one by another file. Two more are:

- **the queue**: `send` puts, `receive` takes out. So what is received is the receiver's own and dies in it at its last use. A queue that dies with messages in it ends each;
- **a process's row**: `start` puts, a turn takes out what it needs and puts back what it will need, and a death by any way ends the row.

A place whose message has no table holds null, and giving null back does nothing, so no tag is asked. `abandon` is a jump in the lowered function: what is owned there is known while compiling, and ends on that edge as on any other. No stack is unwound.

**A message with two readers.** `send(a, 'job(t)); send(b, 'job(t))` is contraction and nothing else: the last send gives the share it has, and each before it splits one off, a count beside the table. A constant's text, which is □, is given with no count, and a receiver ends nothing of it.

**A counted object of the host's** is the same with tokens: n references are n tokens, `AddRef` : {tok} → {tok ∗ tok}, `Release` : {tok} → {emp} (Bornat, Calcagno, O'Hearn and Parkinson 2005). One token is one resource of this table, with one owner. [com-research](com-research.md) rests on that.

## 5. The table that replaces them

One function, the signature read by `modesOf`, total, whose default is *keeps*:

| operation | operand | result |
|---|---|---|
| read, `keys`, segment | lends | ◁ the operand |
| `fn` | lends each capture | ◁ each capture |
| store, literal, insert, **send**, **start** | takes the container and what is put | the container |
| **receive**, a turn's reading of its row | lends the container | made |
| growth, freeze, jump | takes | the operand's |
| call, of the host's or the program's | its row | made where the row says so; else ◁ its operands |
| death | takes | what it holds dies first |

Go's integers read the same rows, their death being *spare* and not *free*. What reads the table: ownership (the greatest fixed point, `release.go:1002`), copies (`contract.go`), deaths, reuse, and the checks W11, W12, W18, W19 and W20.

## 6. The steps

Built (2026-12-15 and 16: [ownheap](../gauntlet/results/ownheap-2026-12-15.md), [ownrule](../gauntlet/results/ownrule-2026-12-15.md), [ownstep4](../gauntlet/results/ownstep4-2026-12-16.md)): the modes; the run with storage; one rule of copying; Go's two passes on the one fixed point, their liveness and lists still their own. The three wrong answers A, B and C were mended on 2026-12-24 and 25, with steps 2 and 3, and step 4 with its tables of texts and of numbers of any size (2026-12-25 and 26).

The steps, the wrong answers first:

1. **The run sees them.** `ir/heaprun_test.go` found none of the three. It is to draw a map's keys, a function that is kept, a function of the program that keeps; and a host that keeps is modelled as one that reads the object again at the end.
   *Ends* when it finds A, B and C as they are, before anything is mended.
   **Built in half** (2026-12-24): random programs of texts, tables, buffers, maps' keys, choices and loops (`ir/heapwords_test.go`), which find B, and the word that is one of two tables' ([lentword](../gauntlet/results/lentword-2026-12-24.md)), each planted. The run knows a map keyed by texts, and that a length is read from the storage. **Ended** (2026-12-27, [hostholds](../gauntlet/results/hostholds-2026-12-27.md)): a host that keeps reads again at the end, and a definition of the program's gives it what it was given. 800 runs find nothing. A function that is kept was a wrong answer of Go's, whose storage this run does not model.
2. **◁ is transitive** (A, B). *Deletes* the condition at `release.go:434`, `consumer`'s special place, and `bigreuse`'s `holders`. *Shown by* the programs of §1 on every target, each with its planted fault, and step 1's run clean. What it may cost: a map held a little longer, and one of Go's numbers made anew where a kept function has it. Each is a change of emission, to be read.
3. **A program function's row** (C). *Deletes* `if p.Program { return Lent{} }`, the `Program` case of `modes.go`, and `!p.Program` in `keptin.go:176`. W13 becomes the check that a body does no more than its row. *Ends* when C prints the same with and without `ORO_NOFACTOR`, and no program of the corpus that compiled is refused.
4. **The queue and the row are containers.** **Built on windows** for texts and for tables of numbers (2026-12-25, [shares](../gauntlet/results/shares-2026-12-25.md)), of a table of texts ([sentwords](../gauntlet/results/sentwords-2026-12-25.md)) and of numbers of any size ([widetables](../gauntlet/results/widetables-2026-12-26.md)). *Deletes* the `ProcessKind` case, `PlantMessageLent`, and [not-built](decisions/not-built.md)'s line. A definition that sends is not kept as a function, which ends §3's first refusal; that half is small and can go first.
   *Ends* when the first four programs of §3 each hold within twice what the fifth does, and a table sent to two processes, one of which writes a `var` made of it, still prints right (it does today, on both).
   *How, read off the scheduler* (2026-12-24, not built). It writes one function in the IR, so what it needs is three rows and no pass of its own: reading a table out of a queue **makes** it, putting one in a queue or a row **takes** it, and a value a piece was lent by its row, needed no more by the entry it stops at, is **dropped** there. The release
   pass and the copies are then the ones that every function has. Two questions it leaves:
   - *Whose is a constant's table?* Nobody's, □, and a receiver must not end it. It lies in the program's own image, so a drop asks if the address is there, two comparisons, and `send(a, "tick")` copies nothing.
   - *Where is the count?* Beside the table it would cost a word of every table there is, for the few that two processes have. It is a function from addresses to numbers, 1 almost everywhere, so it is kept as such: a table of the exceptions. While it is empty, a drop is one test; a program that sends each table once pays that and no more. What the exceptions cost is to be measured.
   *The same two operations end a leak that has nothing to do with processes.* The random programs of step 1 lose storage in about one of six, and small ones show one cause: **a table, or a map, ends its words only where every word put in it is its alone.** `array { s, s, "lit" }`, `t[1] := t[0]`, a map given one literal key, or a key that is read after: any of these, and none of the table's words is given back.
   With *drop* knowing the image and the exceptions, and *dup* adding to them, a table always owns what is put in it, and `drops`' two conditions go (`ir/release.go`). So the step is **`dup` and `drop`, once on windows**, and messages, rows, tables of texts and maps' keys are its four clients.
   *How, read off the passes* (2026-12-24, not built). **`dup` is a statement that makes a value**: `s' = dup(s)` answers s's own address with one share more, so it is a birth, as a copy's result is, and what it means is the identity. It stands before each put of a word that is not the table's alone, where `insertCopies` puts `c ++ ""` today (`ir/contract.go`). Then every word put in is made here and moved in,
   `containStrings` finds the table owning them all as it is written now, and *no rule of ownership changes*. The first design, that the conditions of `drops` go, would have changed the check W11 with the pass it checks. Three things follow:
   - *It is made only where it buys something*: in a table into which at least one word made here is put. One of constants alone, or of another's words alone, has nothing to give back, and is as it is today.
   - *Every end of a text asks the count*, s's own too, since s may have been given a second owner; and a table's drop glue asks the image besides. A program in which no `dup` stands needs neither, and is emitted as it is.
   - *The run with storage* (`ir/heaprun_test.go`) reads `dup` as one share more and a release as one less, freed at the last, and is what judges the step, with the 46 of 300 random programs that lose storage today for its measure.
   *Its premise*: one thread touches the count. It is true of the scheduler and of a window's procedure, and is asked again by [parallel-research](parallel-research.md) before a second processor has any work.
   *Three things the book session's review adds* (B67, 2026-12-25). (a) **While a word lent by a table is read, its place is not written, or the word is first made its own**: `s = b[1]; b[1] := other; print(s)`. It is right today because a store gives nothing back. Before a store ends the word it replaces, and before `remove` ends a key and a value, each read that may still be used is given a share. The five programs are
   in the check. (b) `remove` had no row in §5: it borrows the key it is asked for, and drops the key and the value it finds. (c) A word that lies in memory of the host's is neither in the image nor counted: it is safe where a table takes it by a share, one more and one less, and only there.
5. **One reader.** **Built in part** (2026-12-25, [oneowner](../gauntlet/results/oneowner-2026-12-25.md)): `bigpool.borrows` and the passes' own `ownersOwn` are gone, and the spare table of a loop asks the fixed point. `bigreuse`'s loop with its `holders` and `readAfter` is gone too, the pool's case of no spare object. `Prim.Lent(i)` (`emit/signature.go`) is the one row they all read. **Ended** (2026-12-26): what a call does with its operand is said by that row alone, a function's of the program with a host's, and its last copy, `keptgood.go`'s, is gone. Eight passes read the row, and the end written here first, that one function should, was wrong: the logic asks what may be read after, the states what has a name, the release what is freed, the run what a host may write, and each is a question of its own of the one answer.

Steps 2, 3 and 4 owe a quiet machine their times: π's digits on Go for 2, the programs of `examples/processes/` for 4, and the copies made for a second reader. The fourteen files that answer these questions are 7,288 lines, counted again at the end of 5.

## 7. Against

- *A longer loan is a later death.* With ◁ transitive a map lives as long as a key of it. That is what the program means, and where it matters the key is copied, weighed as `contract.go` weighs.
- *A container of containers.* A message holding a table of texts asks for depth two. The rule has no depth, but `release.go` and `ownnum.go` each know one level. If step 4 needs a third file for it, the containers are to be made one first.
- *It buys no speed.* It buys memory in programs of processes, and that the next operation is said once.
- *Counts everywhere*, as Koka and Lean have: every table would carry a word, and most of ours have one owner, known while compiling.

## What was decided

1. **A table sent to two processes is counted** (hamza, 2026-12-24; this document had recommended a copy). A `var` never crosses, so what does is frozen, and its readers share it: that is the meaning, and on Go and the browser it is what is done. The question is who ends it on windows. A count says how many have it, the last ends it, and nothing is copied:

   ```oro
   send(a, 'job(t)); send(b, 'job(t))
   ```

   In §4's words, a frozen table is divisible into shares, and a read needs one (Bornat, Calcagno, O'Hearn and Parkinson 2005): each `send` but the last splits one off, a death gives one back, and the table ends where all are together. So step 4 is contraction by a share, and no copy. A table that is sent once is moved, and its count is never written.

2. **A table given to a function of the host's is a share given**, and three headers say what becomes of it:

   | the function | its triple | when the table ends |
   |---|---|---|
   | lends | {t ↦ _} f {t ↦ _} | after the call |
   | keeps | {t ↦ _} f {emp} | never: a share is out for good |
   | keeps until g | {t ↦ _} f {T}, {T} g {t ↦ _} | after g |

   A declaration that says nothing has the weakest of them, *keeps*, so never freeing is the one sound choice and no choice of ours. To lose a share is allowed, the logic being affine in memory, where a host's object that must be given up is linear and to lose it is refused.
   The third row is not built, and is the memory lent until a later call of [pointers-research](pointers-research.md): `waveOutWrite(w, sound)` reads the sound until `waveOutUnprepareHeader`. It is the same rule, and joins the steps after 4; its spelling is below, and decided (item 3).

3. **What a view holds is said, `k ↦ (w, sound)`, and a pure function may end one** ([ADR 0292](decisions/0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md), hamza 2026-12-24, the second on trial). So step 4's `drop` and `dup` are what COM's `Release` and `AddRef` are, and are declared as they are.

### Kept until a later call

T in the third row is a permission that the program holds between the two calls and gives up at the second. `GlobalLock` has one already: the address it answers *is* the permission, `ensure p ↦ _`, and `GlobalUnlock` takes it, `where p ↦ _` (winbase.oro). A sound is the same, and one thing more: T holds the table. Separation
logic writes that with the arrow the language has, **the table on its right in place of `_`**:

```oro
fn waveOutPrepare(w ∈ HWAVEOUT, sound ∈ Array(0..255)) (k ∈ Queued) ensure k ↦ (w, sound)      // k is new memory of the host's; in it are the device and the sound
fn waveOutWrite(w ∈ HWAVEOUT, k ∈ Queued) (r ∈ MMRESULT) where k ↦ (w, _) ensure k' ↦ (w, _)    // k is lent, and what it holds with it
fn waveOutUnprepare(w ∈ HWAVEOUT, k ∈ Queued) (r ∈ MMRESULT) where k ↦ (w, _)                    // k is given up, and the sound's share comes back
```

The set `Queued` says which kind of thing the three share, and k which one of them (hamza's question, 2026-12-24). The first draft had `k ↦ sound`, and nothing tied k to w: a sound prepared for one device could be unprepared with another. `GlobalUnlock(h, p)` has that gap today, p being any address that a lock gave, and `ensure p ↦ (h, _)` closes it.

- **No word and no form is new.** `↦ _` reads "a cell whose content is not said", and `↦ (w, sound)` says it. A declaration that writes it is believed, as all of a host's are.
- **What the program writes is the three calls**, as in C. Nothing says when the table ends: after `waveOutUnprepare`, by the rule of shares, or later if somebody else has a share.
- **What is refused follows from k being an object to be given up**: a path on which `waveOutUnprepare` is not called, a second call of it, a write after it. That is ADR 0191's rule for `Locked`, unchanged.
- **To build**: k's right-hand side kept with its kind, so that k's end is the table's share given back; and a struct written once into memory of its own, whose address k is, since the three calls are given one `WAVEHDR` at one address.
- **Open**: `waveOutUnprepareHeader` may answer that the sound still plays, and then gives nothing back. In the logic its postcondition is a disjunction, r = 0 and the share, or r ≠ 0 and T still. The language has the shape for an *answer*, a `Result` whose `'err` carries the object (`'err((r, k))`), and that is what the declaration would answer: no new form
  either, and the program must say what it does while the sound plays.

The other candidates each add something: a clause `until waveOutUnprepare(w)` names one function in the header of another, and says nothing on the path where that function fails (ADR 0191's "Why not" rejects it for `GlobalUnlock`); a scope that lends for its length cannot be left early, nor be held by a window procedure.

### The window that plays a sound, written first (2026-12-25)

ADR 0292 asked for this program before anything is built on `k ↦ (w, sound)`. A click starts a sound, Windows says later that it has ended, and between the two messages k rests in a cell:

```oro
var playing := 'none                                    // nothing, or the sound that plays
fn answer(m, dev, sound) (LRESULT) {
    case {
        m == WM_LBUTTONDOWN -> case playing {
            'some(k) -> { playing := 'some(k); 0 }      // one at a time
            'none -> { k = prepare(dev, sound); play(k); playing := 'some(k); 0 }
        }
        m == MM_WOM_DONE -> case playing {
            'some(k) -> { playing := 'none; unprepare(k); 0 }
            'none -> 0
        }
        else -> …
    }
}
```

At `MM_WOM_DONE` k came out of a cell, and all that is known of it is its set. So **`where k ↦ (w, _)` cannot be proven there**: which device k was made with was a fact of the message before, and a cell keeps a set and no fact. As ADR 0292 has it, `unprepare(dev, k)` is refused in the one program it was made for. Three ways out:

| | here | where it stops |
|---|---|---|
| the set names the device, `var playing ∈ Option(Queued(dev))` | works, `dev` being the same for the window's life | two devices, or a table of sounds each on its own: no one `dev` to name |
| the cell keeps a formula beside its set | works | a new thing to say of a cell, and to prove at each store |
| **k carries its device**: `Queued` is a record of the device and the header, and `unprepare(k)` is given k alone | works, for any number of them | nothing found |

The third needs no logic. *Which one* is then not proven, but looked up: the second argument that could be wrong is gone. It costs a word in memory, which C's program keeps as well. The same for a lock: `l = lock(h)`, read by `l.p`, and `unlock(l)` calls `GlobalUnlock(l.h)`.
The host's own functions stay as they are, given both, for who wants them; a module beside them has the pair.

So the recommendation is that the right of `↦` says **what is held and nothing else**: `ensure k ↦ sound`. That is the book session's first point (B67) by another way, and simpler than its `k ∈ Queued(w)`. *Decided* (hamza, 2026-12-25): [ADR 0292](decisions/0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md), "Item 1, settled".

### A table of texts sent to a process (2026-12-25, [built](../gauntlet/results/sentwords-2026-12-25.md))

A table of numbers sent is counted, and the last who has it gives it back. A table of texts is held for good, since its end must end its words. The end of a value of any shape is one definition by the shape, with the count asked at each storage it meets:

- end(t) is nothing where somebody else has t; where nobody has, it is end(w) of each word w of t, and then t's storage.
- dup(t) is one owner more *of t*, and touches no word: the words have one owner, which is t.

So two processes that have one table count the table once, and neither counts a word of it. A word read out by a receiver is lent by t, as it is anywhere else, and has a share if it outlives t.

What makes the receiver's end right is a fact the receiver cannot see: **each word of a table received is that table's to end**. It must hold at every send. Three kinds of table do not have it today (share.go, `theirs`): one whose own words were moved about in it, which a sort's table is; one whose words are read as bytes that leave the function; one filled by who we do not know. For these the send is given a copy, `array { t[k] : k ∈ 0..len(t) - 1 }`, each word of it with a share, and the copy is the message's. It costs one walk, at a send, and a sort still pays nothing.

The law to plant against: a receiver's end run on a table whose words are somebody else's is a text freed under its owner.

**As built** (`ir/sentwords.go`), three things are otherwise. A table whose words were moved about in it is not copied: once it is to be sent, each move is given its share, and the sort's table gives back all it has. A receiver whose table's words may have left it by a way it cannot see **keeps** the table: were its owner given up, another who has the table would end a word that is still read here. And a table that is not this function's to give, chosen between one made each round and one made before the loop, is given a share and is itself never given back.

A table of numbers of any size is the same definition with "copy" for "share", their digits being that table's alone: [built](../gauntlet/results/widetables-2026-12-26.md), whoever has the table last ending its numbers with it. Tables of tables wait for the first program that sends one.

### A table with one hole (2026-12-27, derived and not built)

A sort of texts in place, `w[j] := w[j - 1]`, moves words about in one table. Today (share.go, `theirs`) such a table gives none of its words back, unless it is sent, and then each move is counted. Measured on Windows, 60 insertion sorts of 1,000 words: 163 to 181 ms and 5.1 MB lost as it is, 244 to 321 ms and 24 KB lost with a share at each move. Neither is needed: a sort changes the order of the words and not whose they are.

**The set.** Let own(w) be the multiset of the words w is to end. A whole table has own(w) = ⨄ { w[k] : 0 ≤ k < n }. A table **with a hole at h, whose word x is held outside**, has own(w) = ⨄ { w[k] : k ≠ h }, and x is somebody's, once. What the cell h contains is nobody's: it may be read, since the word there is alive elsewhere, and it is never ended.

**The operations**, each a store or no code at all:

| | from | statement | to |
|---|---|---|---|
| open | whole, x = w[h] | none | hole(h, x) |
| move | hole(h, x) | `w[h] := w[j]`, j ≠ h | hole(j, x) |
| stay | hole(h, x) | `w[h] := w[h]` | hole(h, x) |
| fill | hole(h, x) | `w[h] := x` | whole |
| replace | hole(h, x) | `w[h] := y`, y made here | whole, and x is a word made here |

**The law.** own(w) ⊎ {x} is the same before and after every row but the last, which adds y and hands x over. So no row ends a word or counts one, and a table that is whole at its end gives back each word once. Proof: each row changes one cell, and the one word it writes over is, by the state, nobody's. A store is an exchange with the hole.

**Where the state is asked.** Ending the table, giving it to a call, sending it, answering it, and a store of a word at a cell that is not the hole, all ask that it is whole; reads ask nothing. A join asks for one state from all its arms. At a loop the state is an invariant whose h is a term over the loop's variables, and it needs no search beyond them: with hole(i, x) at the entry, h is one of the variables given i there, and each turn must keep it. The insertion's inner loop, `j = i` and `w[j] := w[j - 1]; again(j - 1)`, has hole(j, x): at its entry since x = w[i], and kept, the move leaving the hole at j - 1. After it `w[j] := x` fills it. A swap, `x = w[i]; w[i] := w[j]; w[j] := x`, is open, move, fill, and is right where i = j, by the row *stay*.

**What it needs known**: that two indices are one, h with the store's, and that x was read of the cell h in a state whose h has not been written since. Both are questions the states of ADR 0294 answer by name; nothing is counted and nothing runs.

**What it does not reach.** Words that go to another table and come back, a merge with a buffer beside it: two tables are lent each other's words, and that the last pass brings all of them back is a claim about a permutation, for the prover or not at all. Such a table keeps today's rule.

**What the corpus moves** within one table, read on 2026-12-27: swaps (`next/heap`, `next/keyed`, `next/ordered`, `next/random`, `lines/merge`, `lines/teams`, `num/deal`) and shifts by one place in a loop (`next/fold`, `grammar`); the rest move numbers, which nobody owns. Each has one hole.

**The literature**: Baker's exchange in place of a copy ("Lively Linear Lisp", 1992) and Minsky's types with a hole ("Towards alias-free pointers", 1996) are this rule for a cell; Rust's binary heap keeps a `Hole` by hand, in unsafe code, for the same reason. What [carried-research](carried-research.md) says of what a loop has to spare, carried round by a permutation, is the same theorem with memory for x.

**The faults to plant**: the word at the hole ended by the store that writes over it; h read as a variable that is not the one moved; a table ended with its hole open.

### A table never given back (decided and [built](../gauntlet/results/keptgood-2026-12-26.md))

A table that a host may keep is never given back. Is the program told? In a loop it is a leak nobody sees. Of the tables Win32's functions are given, 1,384 were read to be lent, 20 are kept until something later, 3 are kept, and for 69 the page does not say (`gauntlet/stdlib/win32/lends.tsv`); what nobody has read is taken to be kept. **Decided** (hamza, 2026-12-25): `oro check -v` says it, *line 7: SetSomething(t) may keep a table made here, which is then never given back*, and *one at each round* in a loop. Compiling says nothing, the program being correct.

### What a C struct owns (2026-12-26, built 2026-12-27)

The raylib binding's wall 19. C answers a texture, an image, a sound as a struct by value, and what has to be given back is a number or a pointer *in* it. Nothing can say so today, so a program that forgets one is accepted. Windows has the same twice over: `CreateProcess` answers a struct with two handles in it, each to be closed, and a socket is a number.

**The algebra.** What is owned is an element of a kind: a value that only its host's functions take, and of which nothing is known but that. A product owns what its parts own,

> own(S × T) = own(S) ∗ own(T)

and a number owns nothing: 5 is 5 whoever has it, and 5 + 0 as well. So there are not two questions but one, and it has a small answer:

1. **The number that names a thing is not a number.** It is an element of a kind *whose representation is a number*, as a handle is one whose representation is an address (Mitchell and Plotkin 1988: an abstract type is given with its operations, and what it is made of is not known). Nobody adds 1 to a texture's name.

```oro
pub set TextureId = host "unsigned int"
pub set Texture = record { id ∈ TextureId, width ∈ CInt, height ∈ CInt, mipmaps ∈ CInt, format ∈ CInt }
```

2. **The claim is said of that part.** The struct is its leaves, as everywhere else, and the leaf has one name in the IR, which is all the ownership table reads.

```oro
fn LoadTexture(file ∈ String) (t ∈ Texture) ensure t.id ↦ _
fn UnloadTexture(t ∈ Texture) () where t.id ↦ _
fn UpdateTexture(t ∈ Texture, pixels ∈ Array(0..255)) () ensure t' ↦ _          // lent, and nothing of it kept
```

A font is a texture and two tables, and one can be given back without the others only by naming it:

```oro
fn LoadFont(file ∈ String) (f ∈ Font) ensure f.texture.id ↦ _ && f.recs ↦ _ && f.glyphs ↦ _
fn CreateProcessA(…) (p ∈ PROCESS_INFORMATION, r ∈ Bool) ensure p.hProcess ↦ _ && p.hThread ↦ _
```

**What a program sees.** `t.width` is a number as it was. `t.id` is not one any more: it is compared and given to the host's functions, and is not printed or added to. Forgetting `UnloadTexture(t)` is refused, as with a file; twice is refused; after `t with { width : 3 }` the name is the same one and the texture can still be given back, which is what raylib does.
Where 0 is C's word for *it failed*, the kind says it (`niche 0`), and the header answers an `Option`, so a program that never asked whether the file was there is refused.

**`implicit` stays of a kind alone.** The compiler can write the ending of `t.id` wherever that leaf dies; it could not write `UnloadTexture(t)`, since a program may have kept the leaf and dropped the rest. So the function that ends it takes the leaf, and raylib has them: `rlUnloadTexture(id)`, `MemFree(data)`; Windows has `CloseHandle(h)`.

**Against, and why not.**
- *The struct is one thing with an owner*, `ensure t ↦ _` (what [not-built](decisions/not-built.md) said, a token named by its leaves together). Then a font cannot give back its texture alone, `t with { … }` is another thing that nobody can end, and a process's two handles, closed one by one in every program ever written, are a case apart. It is worth having as a short form where exactly one leaf is of a kind; not now.
- *A token named by the number*, which stays a number. The analysis would have to follow it through arithmetic, two textures with the number 5 would be one, and nothing would be bought: no program computes with it.
- *Nothing is said, and the binding wraps each in a record of its own.* It is what it does today, and the program keeps count.

**Decided** (hamza, 2026-12-27: "sure") and built: [ADR 0305](decisions/0305-a-c-struct-owns-what-its-parts-own.md), [structowns](../gauntlet/results/structowns-2026-12-27.md). What the build corrected: a call that says nothing of a struct may keep what its parts name, as it may a handle given alone, so `UpdateTexture` says `ensure t' ↦ _`.

## References

Girard, *Linear logic*, 1987. Wadler, *Linear types can change the world!*, 1990. Boyland, *Checking interference with fractional permissions*, 2003. Bornat, Calcagno, O'Hearn and Parkinson, *Permission accounting in separation logic*, POPL 2005. Ullrich and de Moura, *Counting immutable beans*, IFL 2019 (read: §5.2 and §7).
Reinking, Xie, de Moura and Leijen, *Perceus: garbage free reference counting with reuse*, 2021 (read: the report's §2.7 and §3). The first four are cited as the documents beside this one cite them, and were not read again. Mitchell and Plotkin, *Abstract types have existential type*, 1988, cited from memory.
