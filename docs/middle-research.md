# The middle of the compiler: one design

2026-12-25, for hamza, who agreed the same day: [ADR 0294](decisions/0294-a-thing-that-changes-has-a-name-for-each-state.md) states what is decided and the order. Nothing of it is built. The middle is what stands between the evaluator, which writes the IR, and the printers, which read it: the facts, the representations, who owns a storage, and in what order things are done.

**The book session reviewed it the same day** (`exchange/review-middle-2026-12-25.md`), and was right on most of it. §7 says what changes; where it and the rest disagree, §7 holds.

## In short

- **The language does not change**, and neither do the reader, the evaluator, the prover's procedures or the printers.
- **The main fault is not the one I named.** I said that facts are lost between passes and worked out again. I measured it: it happens, it costs little on most programs, and few of our wrong answers come from it. Most come from this: **the IR has one name for a thing before and after it changes.**
- **The design is one sentence: a thing that changes gets a new name at each change.** Our `var b` has that already. A host's object, a window of its memory, a cell given to a host and the outside world do not, and about 3,600 lines of rules stand in its place.
- From that sentence the order of reads and writes, the copies, the end of a storage and the reach of a fact all follow. They are four questions about one graph.
- Two parts are apart from it and can go at once: a **loop inside loops** that compiles in 0.6 s where it took 7.9, tried today, and a test of **each representation at its edges**.

## 1. What was measured

**The wrong answers.** [wrong-answers.md](wrong-answers.md) has 136 entries. The 78 since 2026-12-16, when facts began to be carried, are sorted below by reading each entry; the numbers are in the appendix, so that the sorting can be disputed.

| what was wrong | entries |
|---|---:|
| a thing read as it was before a change, or moved past one | 21 |
| who holds a storage, and until when | 12 |
| a claim that nobody was asked to prove | 12 |
| a representation wrong at an edge of its set | 10 |
| a fact used where it does not hold | 7 |
| the rest: names, declarations, one form of the surface | 16 |

The first two rows are one row, as §2.2 shows: 33 of 78.

**The facts made again.** 600 compiles, of Go's and Windows' programs, the store of instances off, beside a running check, so the shares are good and the seconds are not:

| | Go (354) | Windows (246) |
|---|---:|---:|
| functions | 1,056 | 6,955 |
| analyses after a function's first | 739 | 2,635 |
| their share of all compile time | 2.5% | 16% |
| the same for the median program; for one in ten; at most | 0.2%; 4%; 34% | 1.2%; 21%; 55% |
| values met again, and what was found | 170,140, of them 99.2% the same | 5,020,741, of them 99.9% the same |

So a function is analysed 1.7 times on Go and 1.4 on Windows. The review's "8 to 25 times" is true of the worst ones and not of most. Carrying the facts is right, and it is no reason to begin.

**Loops inside loops.** The analysis of an inner loop starts from nothing each time the outer one goes round. I tried the known remedy: while the outer loop's facts are still growing, the inner one goes on from where it ended ([Amato and Scozzari 2013](https://www.sci.unich.it/~amato/papers/sas13.pdf)); the last round is done in full.

| | bodies evaluated | whole compile |
|---|---|---|
| 5 loops deep | 57,552 → 2,156 | 1.67 s → 0.53 s |
| 6 loops deep | 389,340 → 4,548 | 7.94 s → 0.60 s |
| π's digits, Windows | 87,880 → 24,643 | 31.2 s → 25.4 s |
| `freq.oro`, Windows | 42,244 → 12,884 | 36.6 s → 32.4 s |
| `weblog.oro`, Go | 39,260 → 20,268 | 14.6 s → 15.0 s |

The emitted text and the notes were the same in all ten programs tried, the four depths and six of the corpus. That is no proof for the others; the emission check is.

## 2. The algebra

### 2.1 A state is a value

Let P be the **places** of a function: each `var`, each table a host may write, each object of the host's that is the function's own, **H** for every object that others may reach, and **O** for what is seen outside. A state is a value for each place, Σ = ∏ₚ Sₚ. A statement reads the places R and writes the places W, which [ADR 0269](decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md) already computes, and it means a function

    ⟦s⟧ : A × Σ_R∪W → B × Σ_W

and leaves every other place alone, which is the frame rule. So a state can be written as an operand and a result, like any value:

```oro
before = Set.has(s, n)
Set.add(s, n)
after = Set.has(s, n)
```

| the IR today | the IR proposed |
|---|---|
| `%3 = call Set.has %1 %2` | `%3 = call Set.has %1 %2` reads `s₀` |
| `call Set.add %1 %2` | `s₁ = call Set.add %1 %2` from `s₀` |
| `%5 = call Set.has %1 %2` | `%5 = call Set.has %1 %2` reads `s₁` |

Today lines 1 and 3 are the same operation of the same operands, and it takes a rule of its own to say that they are two. Proposed, they differ as `f(s₀)` and `f(s₁)` do, and nothing is to be remembered.

A state is a name like the others: a loop that writes a place has it as a parameter, a join has it as a result, and each pass that renames values renames it with no line of its own. The printers print nothing for it, as they do for the logic's tables.

*Two objects are one place when one may reach the other*, which is the connection graph that `window.go` has. An object handed to who may keep it is in H, and any call that is not pure writes H. So where nothing is known we have today's answer, and no worse.

*A place that several threads have* ([ADR 0267](decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md)) has no order of states to name. A read of it is any value of its set, and nothing else is known.

*What may not come back*, a loop not proven to end or a call that may stop the program, writes O. So it is never dropped, and never moved past a print.

### 2.2 Order, copies, ends: one graph

In memory a place has one content at a time. So:

> **Theorem 1.** An order of the statements means what the program means if it respects the operands, and if each statement that reads pₖ stands before the one that makes pₖ₊₁.

*Proof.* Between the making of pₖ and that of pₖ₊₁ the memory of p holds pₖ, since only a statement that writes p changes it. So each statement reads the values it names, and by induction on the order it gives the value it is named for. ∎

This one condition is what W7 (a buffer is not read after a store), W18 (a window after its end), W20 (a table that an object keeps), the epochs of ADR 0256 and the printers' own tests each say of their case.

**What is lent has its place in its type.** An element `t[i]`, a key of `keys(m)`, a segment, a host's window and a function that captures t are each a value *at* pₖ, so using one is a read of pₖ. "What is lent by what is lent" then needs no rule: it is substitution in a type. The three wrong answers of [ownership-research](ownership-research.md) §1 are this, missing.

Take the span of a state from its making to its last read, through all that is at it:

| the question | the answer |
|---|---|
| may this store be done in place? | yes, if no later read is in the span of the state it replaces |
| where is a copy needed? | where it is not so, and nowhere else |
| when does a storage end? | after the last read of its last state |
| may a new table take it? | if its span begins after that end |

A register allocator asks the same four of a register. In the logic's words: a copy is contraction, an end is weakening, and a share is the copy where the content no longer changes ([ownership-research](ownership-research.md) §4, which stands whole: its table of who lends, takes and keeps gives each statement its R and W).

### 2.3 A fact is about a name

> **Theorem 2.** A fact of a name holds wherever what it was derived from holds.

*Proof.* In one execution of the region that makes it, a name has one value. ∎

It is trivial for numbers and false today for objects, whose one name has many values. With states named, `count(c₀) == 0` stays true for good and says nothing of `count(c₁)`.

A pass T takes a function to another, and each value v that it keeps to a value T(v) with ⟦T(v)⟧ = ⟦v⟧.

> **Theorem 3.** What was proven of v is true of T(v). Only the statements that T wrote have facts to be found, and one that is no loop's parameter needs one evaluation.

*Proof.* The first is substitution of equals. A statement that T wrote has operands that T kept or wrote before it. Their facts hold in every round of every loop around, so one application of its rule gives a fact that does too. ∎

So `Decide` is run once, and after it a pass owes the facts of what it writes. The old facts and the new are met, never replaced, and so nothing gets worse: 2,662 values did in the 600 compiles.

### 2.4 A representation is a row, and a row has a law

The choice is done: it is one least solution, measured on 131,845 values ([rho-research](rho-research.md) §9 to §11). What is left is the thirteen files that rewrite by it, about 11,900 lines, and I would not begin there. Since mid-December the wrong answers of this kind are mostly not a pass's fault. **They are one row's term, wrong at an edge**: `1000 >> 32` on the JVM, −0, a literal above 2⁶³, `nuw` where the subtraction wraps.

A row is (operation, set D, term), and its law is

    dec(term(enc x)) = op(x)   for each x in D.

A theorem for each is much work. A test of each row of each target at the corners of D, at its powers of two and at one beside each is little, and changes no compiler.

### 2.5 A claim is owed once

A claim is a debt, neither dropped nor paid twice. So it gets a number, given by a walk of the program's trees that knows nothing of the evaluator, and each instance of the number ends in one of five ways: proven, asked at run time, believed on the host's word, refused, or not reached, said by whatever decided the arm. **A number with no instance is a fault of the compiler**, told at once.

[Carried-research](carried-research.md) §2.4 has this, and it was set aside when the rest was built. Twelve wrong answers since say that this was a mistake.

### 2.6 A definition is decided once

This is [modular-research](modular-research.md), and it gains one thing: a definition's header then says which places it reads and writes, computed from its body. That is what a program's own function lacked when it gave a table to a host that keeps it. It comes last, since it rests on all of the above.

## 3. What it replaces

| what stands there today | lines | what becomes of it |
|---|---:|---|
| windows, order, epochs, footprints, what is kept, what is shared, what is taken | 3,600 | the names, one check, and the rows of each call |
| release, reuse, copies, shares, numerals, Go's two, functions | 6,500 | spans on one graph, and what each target does at an end |
| the rewrites of representation | 11,900 | kept; tested by §2.4 |
| facts kept between analyses | 800 | Theorem 3 |

The middle is most of the 70,800 lines of `ir/`. I give no figure for what will be left: nothing measured says it.

**What it costs.** Naming the states adds 6% to the names in the IR, counted on 60 compiles. The programs that talk most to the host pay the most: `net/hops.oro` 47%, `os/psum.oro` 42%.

## 4. The steps

Each is checked by the old compiler: the emitted text is the same, or the difference is read and accepted. Each has an end that can fail.

| | step | ends when |
|---|---|---|
| 1 | **Loops inside loops** go on from where they were | the emission is the same everywhere, and six deep is under a second |
| 2 | **Each row at its edges**, on each target | each of the ten entries of its kind, planted again, is found |
| 3 | **The states are named, and nothing reads them** but one check beside the old ones | see below |
| 4 | **The readers move**, one at a time: the printers' order, W7, W18 and W20, the epochs | each file is deleted, and no program is newly refused |
| 5 | **Ownership reads the spans**; tables of texts in messages come with it | ownership-research's steps 3 to 5 are done, and one function asks who keeps what |
| 6 | **Claims are numbered** | each of the twelve entries, planted again, is told as a number with no instance |
| 7 | **Facts are carried**, the printers' final analysis first | `Decide` is run once a function, and Windows' one in ten is under 5% |
| 8 | **A definition is decided once** | modular-research §4 |

1, 2 and 6 wait for nothing. 4, 5 and 7 rest on 3, and 8 on 5 and 7.

**Where they stand** (2026-12-25). Built: 1 ([loops](../gauntlet/results/loops-2026-12-25.md)), 2 ([corners](../gauntlet/results/corners-2026-12-25.md)), 3 ([states](../gauntlet/results/states-2026-12-25.md)), 4 ([epochs](../gauntlet/results/epochs-2026-12-25.md)) and 6
([claimends](../gauntlet/results/claimends-2026-12-25.md)). Begun: 5 ([oneowner](../gauntlet/results/oneowner-2026-12-25.md), and tables of texts in messages, [sentwords](../gauntlet/results/sentwords-2026-12-25.md)), where every pass that writes into a storage again asks the one fixed point, and the question of who keeps what is still asked in four places. Not begun: 7 and 8.

**And since** (2027-01-01). 5 is built: who has a thing after a call is one row ([fate](../gauntlet/results/fate-2027-01-01.md)). **7 is closed by a count, and not by building it** ([carriedcount](../gauntlet/results/carriedcount-2027-01-01.md)): a function nothing changed keeps its facts, a loop's go on from where they were, and what is left to save is under 7% of a first compile on Windows and 2% on Go.

**Step 3 decides the design, and its limits are set now.** I drop the design if one of these is so:

- the check misses more than 3 of the 28 entries it should find (of the 33, five are of two threads at once or of a false declaration, which no name can mend);
- it refuses a right program of the corpus for a reason that is not a finding;
- it adds more than 15% to the names, or 5% to the compile time, over the corpus.

## 5. Against

- **It was rejected once.** [ADR 0256](decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md), on 2026-12-20, called an object with a value for each state "the right shape" and declined it because every pass would change. Since then the same fault has come back in windows, tables given to hosts, rules and functions given to hosts, each with its own rule. This would be a new ADR that reverses that line.
- **A wrong declaration stays wrong.** If a header says that a call writes nothing, no name will say otherwise.
- **It buys little speed.** Steps 1 and 7 do, on some programs. A small program's compile is mostly the loading of its target, which is not in this design.
- **Why not the whole at once?** Because the old middle is the only judge we have of the new one, and it can judge only one piece at a time.
- **Why not another compiler's middle?** The nearest is the regionalized value state dependence graph ([Reissmann and others](https://arxiv.org/abs/1912.05036)): nested regions as ours, and a state as an edge. It has no sets, no claims and no owner. I take its idea, which agrees with the algebra, and not its code.

## 6. For hamza

1. **Do you agree to the design, and to steps 1, 2 and 3 now?** Step 3 changes no program and no text, and it decides the rest. *Recommended: yes.*
2. Step 8 asks nothing: modular-research is decided (hamza, 2026-12-22, its §6). This line said otherwise until 2026-12-25.

## 7. What the review changed

**The sentence stands**: a thing that changes gets a new name at each change. Six things around it do not stand as I wrote them.

1. **The evaluator gives the names, not a pass after it.** "The evaluator does not change" was wrong. Four of the entries (60, 81, 87, 120) were wrong before there was any IR: a table by a rule was read at another state than it was made at. So what the evaluator holds is at a state too, and the IR writes down what it threaded.
2. **A function given to a host is a loop's body.** Theorem 1 takes a statement for one step, and a call that runs a function of ours is many. `slices.SortFunc(t, fn(a, b) { … t[0] … })` reads t while the host moves it, and as I wrote it the design accepts that. The places which the call, the function and the other functions of the call write are parameters of each, going round an unknown number of times.
3. **A maker takes a supply.** `a = mk(3); b = mk(3)` are otherwise one value. What makes an object reads and writes N, the names not yet given. And a fact is of the object *and* its state, `size(a, s₁)`, never of the state alone, since a loop makes many objects at one place.
4. **A write of H is a write of O.** Otherwise a loop that never ends and a write that another thread can see may change places. And a `receive` writes H.
5. **Theorem 3 is of the passes that keep a value.** One that changes how it is held takes v to enc(v), and its fact to enc♯ of the fact. Old and new facts are met only where enc is the identity: a number in 2⁶⁴..2⁶⁵ held by its residue would otherwise have no value at all, and everything would be proven of it.
6. **The judge of step 3 is the 75 planted faults** of the eight files it replaces: the new check is to fail under each where the old rule does. My "3 of 28" was sorted by eye, and by the review's eye the design as first written finds 10, and 6 more if it says what it left out. With 1 to 4 above, by the same reading, it would be 23. The five left are a declaration or a reach that was wrong (103, 106), a printer or a realization (72, 123), and an edge missing from the graph (131).

ADR 0256 is reversed in two lines and not in one: "ask which calls change which objects" as well.

**Its own proposal** adds three things, and I agree to look at each: one store for all that is remembered, whose keys are what was read and are written by nobody; the tests that only say "this text prints this" kept as files; and the rules of the analysis tested at their edges, as the rows of a target are. The third joins step 2.

**Where we differ is the order.** It would decide each definition once *before* the states are named, since work is done for each copy of a definition. I counted the copies: instances of an operation against the operations of the text, in 70 programs of ten operations or more.

| | Go (43) | Windows (27) |
|---|---:|---:|
| the median program | 1.4 | 2.0 |
| one in ten; at most | 4.5; 8.8 | 2.7; 3.3 |
| all together | 2.4 | 2.2 |

So it could about halve the work of deciding, and more in some programs. It is worth building, and the review is right that nothing shows it to rest on ownership or on carried facts, as I had said. But it is speed, and the states are right answers. By your rule, a wrong answer goes first.

**The order now**: steps 1 and 2 with the analysis's rules, and 6; then the states, named by the evaluator, judged by the 75 faults; then a definition decided once; then the readers and ownership; then facts carried, and the store.

## 8. The lessons of Shen and of flexibility

hamza asked whether they were taken into account. Read against [design-direction](design-direction.md) §2, [decidability-map](decidability-map.md) §5 and [flexibility-research](flexibility-research.md): in part. This document did not say so, and it left out three.

| the lesson | in this design |
|---|---|
| Shen: what everything is lowered to sets the speed of every target | kept: a state is a name while compiling, and no printer writes it |
| Shen: a search is no type checker; "I gave up" is no answer | kept: the order is a check of a graph, and searches for nothing |
| Shen: a small kernel, and rules that are data | **left out**, item 1 |
| flexibility §5: a fact carries its support | **left out**, item 2 |
| §5: one cell for each value, to which every analysis adds | half: facts are met and never replaced, but the intervals and the prover keep a store each. The whole network waits for a second client, as decided |
| §6: what is known of a value is layers over one walk | kept: its set, its representation, its state and its claims are apart, and each can be added alone |
| §7: each fact has a second way to be checked | **half**, item 3 |

1. **A rule is a row, written once.** What an operation is on the integers, what the analysis says of it, and each target's term for it are today in three places and in code. They are to be one row with its two laws, and step 2 tests the corners of that row. Carriers of several parts are terms of the language, which our own logic proves, as those of integers of any size are already. So the kernel gets smaller, and more of what the compiler knows is Oroboros.
2. **A fact says what it rests on**: the names, the guards and the claims. Theorem 2 needs that to be known, and so it is to be kept with the fact. It buys two things a user sees: a refusal names the guard that was missing, and an edit asks again only the claims that rested on what changed.
3. **When the old rules are deleted, a second judge must stay.** While both stand, one checks the other. After step 4 it is the interpreter that runs the IR (`ir/run.go`, `ir/heaprun_test.go`): it is to keep each place's content with its state, and to stop where a statement reads a state that is gone. It is written before the first old rule goes, and finds the 75 planted faults too.

Declined still, for the reasons given there: the prover's rules written by a program, a search with a limit, and equality saturation, which nothing measured asks for.

## Appendix: the entries

By their order in [wrong-answers.md](wrong-answers.md), the first being 1, from 59 to 136.

- **A change** (21): 60, 66, 67, 68, 69, 72, 81, 82, 83, 86, 87, 88, 89, 90, 96, 102, 103, 106, 110, 119, 120.
- **An owner** (12): 84, 98, 111, 121, 123, 124, 125, 126, 127, 128, 129, 131. Of these 84 is a false declaration, and 98, 121, 124 and 125 are two threads at once.
- **A claim** (12): 74, 75, 79, 80, 91, 93, 97, 99, 100, 105, 108, 134.
- **A representation** (10): 59, 65, 70, 71, 92, 113, 118, 130, 135, 136.
- **A fact's place** (7): 62, 77, 78, 104, 107, 132, 133.
- **The rest** (16): 61, 63, 64, 73, 76, 85, 94, 95, 101, 109, 112, 114, 115, 116, 117, 122.

## References

Read today only in summary: Amato and Scozzari, *Localizing widening and narrowing*, SAS 2013; Reissmann, Meyer, Bahmann and Själander, *RVSDG: an intermediate representation for optimizing compilers*, 2019; Stein, Chang and Sridharan, *Demanded abstract interpretation*, PLDI 2021, whose results on asking again equal those of asking afresh, which Theorem 3 needs of a loop's parameter. The others are cited in the documents linked.
