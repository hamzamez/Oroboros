# A store into a table that is a value

Date: 2026-12-23. ADR 0216's second item, said there of maps ("a write into a cell holding a map value writes its copy"), and hamza's sentence behind it was the array's: passed `inout` you can
modify it, and if not you can't and it will be copied.

## What was refused

```oro
fn arm(t ∈ Array(0..99), n ∈ 0..5) (0..99999) where len(t) >= 4 {
    var a := array { 1 : _ ∈ 0..3 }
    if n > 2 { a := t } else { () }
    if len(a) > 0 { a[0] := 50 } else { () }
    (if len(a) > 0 { a[0] % 90 } else { 0 }) * 1000 + t[0]
}
```

`var a := t` made a copy, and `a := t` later made none, so the store was into t itself. It never gave a wrong answer: a definition's was refused as a buffer read after its store (P3), a loop's
and an entry point's parameter by the verifier (W7), in words no reader could use. Asked for by ADR 0268's one mode: a definition that gives its `inout` table another table whole and then stores.

## What it is

A `var` is a place and what it holds is a value. A store is `b := b[i ↦ v]`, a new value, and it may be made in b's storage only where that storage is b's alone. A table given whole is held by
its giver too, so the store goes into its copy, made at the first store, and a `var` never written after is never copied. One rule in `storeInto`, before the store.

A name that is no `var` is still written by nothing: the place is asked after, and says *"make it a buffer where it is bound"*, now for a table in storage as for a literal.

## What failed first

- **An entry point's parameter reached the verifier still**: the first form left out what a host gave, and an entry point's caller is one.
- **On windows, five calls together: `W11: table %6 is asked at 8 bytes an element and given back at 1`.** Older than the rule, which only makes more copies. `ir/contract.go` makes the copies that
  give each table one owner; a copy parts a class of tables in two, `Storage` run again types every table anew, and a table already asked at the old class's width kept it. Each request is
  rewritten to its table's width now, before any release is placed. W11 had refused the program, so no answer was wrong.

## Witnesses

`TestAStoreIntoAValueIsIntoItsCopy` (`cmd/build`): a table given in a loop's rounds, in one arm, as a literal and as a rule, on Go, windows, JavaScript and the JVM, the caller's table asked after;
two stores into no `var` refused; `PlantValueStored` and `PlantWidthBeforeCopies` each found.

## Paid and bought

- **Bought**: the programs above; one rule for a map and a table.
- **An idle loop goes** (`ir/prune.go`, `PlantIdleLoopLeft`): the copy before a loop left a loop of the caller's with no effect and no result read, proven to end; such a loop is taken out, in every program.
- **Emitted text, refusals, proofs**: 390 programs compiled for Go and for windows by the compiler before and after, every text, refusal and count of proofs the same. **Compile time**: not measured apart; the timing check is owed.
- **Compiler**: 20 lines in the evaluator, 40 in `ir/contract.go`. **Language**: nothing new to write; a refusal fewer.
- **Run time**: a copy of the table at the first store after it is given, where the program was refused before.
- **Not built**: the copy is made where the giver is dead too, unless the table was just made (`adopt`).
