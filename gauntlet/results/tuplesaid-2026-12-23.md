# A tuple is said by what it is

2026-12-23. Item 6 of the plan: a `Result` given where a number is wanted was *"a tuple of 3 is a tuple"* ([waits](waits-2026-12-22.md), [weblog](weblog-2026-12-22.md)), which is how the compiler holds one, its tag and its slots, and nothing the program wrote.

| the program | was | is |
|---|---|---|
| `n = strconv.Atoi("12"); n + 1` | a tuple of 2 is a tuple, but Int is required here | (Int, result.Result) is a tuple, but Int is required here: take it apart with ``(x1, x2) = …`` |
| `case os.Remove("x") { 'some(x) -> …; 'none -> … }` | … this one is given a tuple of 3, of another variant's shape | … this one is given a value of result.Result, … |
| `m[1] == 2` | `==` between a tuple of 2 and an integer literal | `==` between an Option and an integer literal |
| `b[strconv.Atoi("1")]` | an index is not decided | in an index: (Int, result.Result) is a tuple, but Int is required here: … |
| `p[2]` of two | a tuple of 2 has no component 2 | (Int, Int) has 2 components, and none numbered 2: they are from 0 |

There were three sentences for it, in three places, one of them right (an arm's). There is one (`tupleSaid`), and every refusal of the evaluator that says a value by its kind goes through it.

`TestATupleIsSaidByWhatItIs`, with `PlantTupleCounted`.

**Left**: a variant's sets are not said (`result.Result` and not `Result((), error)`): a value carries its variant's name and not what it was given.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size, emitted text | none |
| refusals | the words of those that name a tuple or a variant's value |
| compiler lines | 60, 20 deleted |
| rule made less general | none |
