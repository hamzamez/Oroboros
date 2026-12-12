# What a variant claims, and a tag no binder takes: the specification in J, 2026-12-12

Plan item 7 continued: [local](../../docs/spec/local.md), [def](../../docs/spec/def.md), [modules](../../docs/spec/modules.md),
[typevalues](../../docs/spec/typevalues.md), [errors](../../docs/spec/errors.md), [effects](../../docs/spec/effects.md),
[callbacks](../../docs/spec/callbacks.md), [data](../../docs/spec/data.md), [integers](../../docs/spec/integers.md),
[tables](../../docs/spec/tables.md), [target-system](../../docs/spec/target-system.md), [theories](../../docs/spec/theories.md) and
[target-files](../../docs/spec/target-files.md) rewritten in J, and [abstract](../../docs/spec/abstract.md) brought up to date: no file is left to move, 85 blocks
read and 58 compiled. Each row of their tables of edge
cases was asked of the compiler. Two answers were wrong programs.

## Wrong, and fixed

1. **A read past a table's end compiled.** `t[g(result.'ok(n))]`, g's parameter in `result.Result(0..3, Int)` and n up to 99: the payload's set
   was believed in g and owed at no call. `Option` alone had a rule. A variant's claim is now one formula, tag ∈ C_j ⇒ slot_j ∈ A_j, at a call,
   a result, a binder and a component of any ([ADR 0227](../../docs/decisions/0227-a-variants-claim-is-its-payloads-each-under-its-tag.md)).
2. **A tag was taken by a variable of its name.** `fn pick(blue ∈ C) (C) { 'blue }` gave back its argument: D erased the quote, so `'blue`
   was the name `blue`, and any binder of it captured it, since the surface had tags. A tag is a quoted symbol (ADR 0059), of a sort no
   binder binds, and is spelled so in the core (`core/tagsym.go`). A function and a tag may now share a spelling, and `red(n)` for `'red(n)`
   is refused.

## Accepted, and refused now

3. **A failure dropped before a jump**: `loop … { else -> { os.WriteFile(p, b); again(i + 1) } }`. Two causes: every jump counted as a use of
   everything, where it is one only of what is bound outside its loop; and a loop's tail had an application of its own that checked no
   binder. One function for both now. With it, a function that is a statement before a jump (ADR 0116), and a loop's own variable that
   holds a failure nobody looks at.
4. **A binder's claim read by nobody**: `x ∈ 0..3 ∪ 5..9 = a`, `x ∈ set { n ∈ 0..9 : n != 4 } = a` (refused as no value), `r ∈ windef.RECT = …`,
   `x ∈ Nosuch = a`.
5. **A host's name of a record or a table**: `g(record { x : n, y : 1 })` at `p ∈ windef.POINT` with n up to 2³³.

6. **A target's declaration that names no set**, `fn twice(n ∈ Nosuch)`, met by the IR's verifier at its first call; and a template's splice of no
   parameter, `(2 * ${m})`, written into what is emitted as it stood. Both when the target is loaded. The 4,000 declarations of the five targets name
   sets and parameters, each one. A package loaded alone, as the surveys load each, is no target yet and is not asked.
7. `'some(n)[0]`, which answered the tag: a variant's parts are how it is held. And one name for a set and a value of a module.

## Refused, and accepted now

8. `(Option(1..9))` answering `'none`, and `(result.Result(Array(0..255), error))` answering what `os.ReadFile` gives: an unselected slot
   was claimed, and an unselected table's elements were any integer.
9. `(Option(Option(Int)))` at an entry point: refused for 3 results of 2, and at `'none` a Go file that did not build.
10. A union, an intersection or a difference of ranges as a set: `-9..9 ∖ 0..0`.

11. **A project's own target that glues a built-in one**: `glue go` was looked for in the project's folder alone. A glued name is that target along the search
    path, its backend with it.

Some thirty refusals say what the program wrote: *"one arm of a choice gives a value of result.Result and another Int: no set holds both"*,
*"its header says it answers Int, and its body gives a tuple of 2"*, *"Light does not say which of its values is the success"*.

## Paid and bought

| | |
|---|---|
| emitted text | 0 of 1,092 compiles |
| proofs | the new differential case's alone |
| refusals | items 3 to 7 of programs accepted before; items 8 to 11 accepted |
| compiler lines | about 700 |
| compile time | judged: none slower, 0.76× the table ([timing](timing-2026-12-12.md)) |
| a rule made less general | none |

## Not built

- A table copied into a `var` is copied an element at a time on Go, where `copy` is the host's; not measured.
- A word and a number added for an entry point's `Int` on Go, `x + 1`, is computed in two words and put together in three operations of `math/big` where one would do; not
  measured.
- A static set claimed of a definition's own binder, `fn id(E) { fn(v) { x ∈ E = v; x } }`: E is read as a set's name and refused.
- A union of two sorts, `String ∪ Int`, and a union inside a former.
