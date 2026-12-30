# What was left of raylib's walls 27 and 50, and 56

2026-12-30. The raylib session tried main at `f3e0f8bb0` and reported three things, each a few lines (the book's entry B100). Each was seen here first, on copies.

## A library's own function takes a cell of its set (wall 56)

```oro
provides windows memory {
    pub set Held = record { data ∈ Block, size ∈ -2^31..2^31-1 }
    pub fn Cropped(held ∈ Held inout) () { Crop(held) }
}
```

Called, the compile ended with *internal: a claim was asked of nobody … the set of its parameter held*. It was no matter of the record or of C: every function that a target's part writes in the language, with an `inout` parameter whose set is named by its module, gave the same, of a
number and of a table too. `Held` there is `memory.Held`. A parameter that is a value is read in its module where it is asked (`in`), a result where the program is made (`ofTheirModules`); a cell is asked where it is lent, by its header's text, and there `Held` was no set. The
header's cells are now read in their module with its results. A field outside its set is refused with the function and the parameter named, as it was not before: before, the whole call was refused, so nothing wrong was compiled.

## A number of 32 bits that a loop doubles (left of wall 27)

A loop of at most 64 known rounds is worked out where widening left a number without a bound ([bookfindings](bookfindings-2026-12-30.md)). "Without a bound" was read as the largest double. A number of 32 bits is widened to the largest of its own set, 3.4·10³⁸, so it was taken for
bounded and its doubling refused. What asks is now whether the number was widened, of any format.

## A rounded constant in a claim (left of wall 50)

`array { round(num.F32, 1) : _ ∈ 0..2 }` given to a function that compares its entries: *an operation the logic has no meaning for*. A constant's rounding is a constant (numbers.md §3), and while a claim is read it had no value. It is the set's nearest number now, found
by the procedure every rounding has (`core.Grid.Round`), exactly: a tenth in 32 bits is 13421773/134217728, which is more than a tenth, and `t[k] <= 0.1` is refused of it. What is computed is unchanged, since there the code does the rounding. One outside its set, and `'sat`, are left as
they were.

## Not mended

The book's finding 413, `case w { 'north -> …; 'south -> …; else -> … }` on a text, told that its `else` is dead. The arms are judged by the reader, before what `w` is is known. The refusal is right and its advice is not; the next one says what is meant.

## Witnesses

`TestALibrarysOwnFunctionTakesACellOfItsSet` (`PlantCellInNoModule`), `TestALoopOfFewRoundsIsWorkedOut` (`PlantRoundsOfDoublesAlone`), `TestARoundedConstantIsReadInAClaim` (`PlantRoundedConstantOfNoClaim`): right programs accepted, each beside one that is false and refused.

## Paid and bought

| | |
|---|---|
| refusals changed | three programs accepted that were refused; none refused that was accepted |
| emitted text | none changed: 488 examples on each of go, windows, browser and java, against main's compiler |
| compile time | not measured by itself; a loop of 32-bit numbers with a known few rounds is worked out where it was not, at most 2,048 rounds a function |
| run time | nothing |
| compiler lines | about 55, a third of them comment |
