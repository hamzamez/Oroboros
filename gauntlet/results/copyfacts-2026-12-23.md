# A copy of a definition proven once keeps what a host promised in it

2026-12-23. The book's finding 349, by the book session: TinyRetroPad, which is a repository of its own since 2026-12-21, was refused by main's compiler, and built by one of two days before.

## The regression

[sharedproof](sharedproof-2026-12-23.md) proves once a definition that two call paths reach, and its copies take its claims. A copy's claims "of every element" were then left out of the caller, by a rule made for another kind of definition: one whose `ensure` stands for its body, a sort's, whose proof's steps are done and whose promise is stated after the call. A definition shared only for being called twice may promise nothing, and then what its body says is all its caller has.

Windows' save dialog promises of a path, where it answers yes, that a zero is in it: `ensure r != 0 ⇒ (∃ i : o'.lpstrFile[i] == 0)`. `save_with`, which asks it, is called on several paths and promises nothing of its own. Its copies lost the zero, and `save_file(edit, p)`, which requires it, was refused. Found by bisection: 246 commits, eight compiles.

The rule is now of the definitions whose promise stands for them alone (`ev.promises`, `eval/element.go`). `TestACopyKeepsWhatAHostPromised`, beside the same where the dialog answered no, which is refused; planted, `PlantCopyWithoutItsSteps`.

**It refused what is right and accepted nothing wrong**: a fact was left out, none was added.

## The reason that was no reason

`oro build` said something else: *the body of menus.context_menu is a computation, not a value*. A windows program that is refused is compiled again on the same tables; its entry is by then a definition, `#run`; and whether a constant's body is a value is asked by opening each λ in it at a name that was `#run` too. So each constant table of pairs was "a computation", in every windows program refused for anything. Older than the regression. The name is no definition's now (`TestABuildIsRefusedForItsReason`, planted, `PlantOpenedIsTheEntry`).

## Why no check saw it

TinyRetroPad was in the corpus until it moved. It is compiled, never run, before each merge from now on.

## Paid and bought

Compiler: about 25 lines, half of them comment; two tests. Language: none. Emitted text: none changed over the corpus. Refusals: none new; one program of 1,124 lines accepted again. Compile time: `lines/weblog.oro` 1.59 s against 1.44, one pair on a busy machine; the program of 2,709 lines, 25.2 s against 27.9, which is noise. A rule made less general: none; one made narrower, to what it was derived for.

## The check's one failure

The check from scratch passed every step but one test, `TestNoRandomHelpersFalseClaimIsTaken`: 25 random programs, none accepted wrongly, and none of them false, so it said it had asked nothing. How many are false is the draw's alone, made before the compiler sees a program, and the same seed fails on main's commit without this change: a false one in six, none in 25 one run in eighty. One program in eight is false now whatever is drawn. And a seed repeated on one machine counted nothing taken, since a program proven is not proven again ([verdict](verdict-2026-12-23.md)): the test turns that store off.
