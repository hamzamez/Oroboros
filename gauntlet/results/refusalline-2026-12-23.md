# Every refusal of a program's text says its line

2026-12-23, at hamza's asking after [ownkit](ownkit-2026-12-23.md): 2,709 lines, and *the body does not establish 0 <= result* that named none of them. A refusal the evaluator raises has said its line since [set-aside](../../docs/set-aside-2026-12-10.md) §2. One **decided after the evaluator is done** had not: an operation outside its word, a claim, a promise of a result, a decimal's rounding.

## What was built

**A statement keeps the line it was staged at**, `ir.Stmt.Line`, an attribute as its source term is: written at the one place a statement is emitted, printed nowhere, read by no analysis. A refusal of a statement opens with it.

| refused | now | before |
|---|---|---|
| a claim at a call, an index | `f, line 5: sq requires k + 1 > 3, …` | `f: sq requires …` |
| an operation | `* [9, +inf] in p * p, line 6`, each of the list | no line |
| a promise of a result | `main, line 8: the body does not establish 0 <= result …` | no line |
| what is left in a table lent | `put, line 2: …` | no line |
| a rounding, a divisor of decimals | `main, line 26: round(D(2, …), …)'s value …`, and the name once | `main: main: …` |
| an entry point's header | `square, line 3: its parameter n states no set …` | no line |
| a constant's claim | `line 3: the claim half ∈ 0..100 is false …` | no line |

**The line of a promise is the line of what the body answers.** It is asked when the body is over, where the node being evaluated is the call or none, so the line is read off the body (`eval/answerline.go`): through its bindings and its `var`s to its last expression. Where that is an `if` it is the `if`'s, neither arm being known to be at fault.

Of the book's 162 refusals of these kinds, 160 open with their line (146 in the first form); the other two are lists of operations, which say each one's line beneath.

## What failed first

- The first form said `f: claim-f, line 3:`: what strips the proof's own name looked for the name and a colon.
- A restored line cannot be `defer`red: a refusal raised within is caught above, and read the line after it was put back.

## What is not said

A loop not proven to end is counted by `oro check` and named by no line. A refusal of a file as a whole (a target fragment, a program with no entry) has none to give. A promise broken in one arm of an `if` is said of the `if`.

## Paid and bought

Compiler: two short files' worth, 175 lines added and 75 removed, a third of them the test. Language: none. Emitted text: none changed, 967 programs of 967, and eight refusals of the corpus reworded, each with its line; 8,479 of 8,481 operations and 1,777 of 1,826 loops, as before. Seven expectations of tests rewritten, each for its line alone. Memory: 4 bytes a statement. Compile time: not measured, one store a statement. Refusals: none more, none fewer; every one of these kinds reworded, 19 chapters of the book quoting some. Witness `TestARefusedClaimSaysItsLine`, three faults.

## With it, three of the book's findings

- **346**, four refusals that named words of the language that are gone (`linear`, `spec`): each says `inout`, or nothing.
- **347**, a function of the logic that is refused, `even` in `Bool`, was refused for its reason once, and the second claim that named it was told *even is a function of 0, given 1*. Its equation is remembered while its own right side is read, and a refusal left it there half read. It is forgotten when it is refused (`TestARefusedFunctionOfTheLogicSaysWhyAgain`, planted).
- **348**, a lent table handed back, `(dst' ∈ Array(0..10000))`, needed `inout` after its set, and without it was refused as *not decided: len of ()*. The prime says it, and a result takes no mode (ADR 0268): written there it is refused, in a program and in a target file. 87 places respelled, and no program's text changed.
