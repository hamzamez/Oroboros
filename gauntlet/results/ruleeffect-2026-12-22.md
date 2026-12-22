# A table's rule happens once at each index: 2026-12-22

[effects.md](../../docs/spec/effects.md) §2: a term with an effect is done exactly once, where it was written. A table by a rule was not, in main (d164e9ea) and here. Four wrong answers, found while asking who owes a failure a table holds ([heldfailure](heldfailure-2026-12-22.md)). With `say(k)` for `{ io.print_int(k); k }`:

| program | was | is |
|---|---|---|
| `t = array { say(k) : k ∈ 0..3 }`, t never read | prints nothing | 0 1 2 3 |
| the same, `t[1] + t[1]` | prints 1 1 | 0 1 2 3 |
| `var x := 0; t = alloc(array { { x := 5; k } : k ∈ 0..3 }); t[0] + x` | 0 | 5 |
| `t = alloc(array { say(k) : k ∈ 0..3 }); 7` | prints nothing | 0 1 2 3 |

## Three causes

1. **A rule is staged where it is read**, as often as it is read or never. That is right of a term that does nothing, and was done of every term. One that runs an effect or writes a place is made where it is written now (`byRule`).
2. **A tabulation carries no state.** The write to x was made in the body and was gone after it. Such a table is filled by the loop `var t := array { … }` always was, which carries it.
3. **A table nothing reads was taken out as dead**, whatever making it did; a choice and a loop that do something are kept (`ir/prune.go`).

What a function does is asked by one walk (`bodyDeeds`), which did not see an effect run through a function held by a name, nor a write to a `var` lent to a definition. A pure arrow's argument is asked by it too, and that refusal names the write now.

## What failed first

Every such rule was filled by the `var`'s loop: right, and 32 windows programs changed their text, for `alloc(array { … })` of the host's memory, which already happens once. Only a rule that writes a place needs the loop.

## Witnesses

`TestARulesEffectHappensOnce`: sixteen tables in one program, on Go, JavaScript and windows, and five faults. The JVM was not run.

## Paid and bought

| | |
|---|---|
| bought | an effect in a table's rule happens once, in order |
| the corpus | byte-identical |
| refusals changed | a rule that writes a `var`, refused where it was read after a write (*a table's rule writes x*), is taken |
| compile time | not measured: one walk of each rule's body where it is written |
| run time | a program with such a rule makes its table, where it did not |
| language | none: effects.md already said it |
