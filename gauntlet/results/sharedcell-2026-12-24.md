# Two functions given to one call have one cell

**A wrong answer, in main**, on Go, found while reading how a host's object is given several functions.

```oro
var seen := 0
strings.FieldsFuncSeq("a1b2c3d", fn(r) { r == 48 + seen + 1 }, fn(w) { seen := seen + 1; true })
```

printed 2 where the same in Go prints 4. A cell a host's function writes goes to it by a reference; each function of a call was given one of its own, or, where it only read, the value from before the call. So the first never saw what the second wrote.

Now a cell one of a call's functions writes and another touches has one reference, and each reads it there (`eval/call.go`, `shares`). A function that only reads such a cell is held to what one that writes it is: its calls come in the order the host promises. `FieldsFuncSeq` promises none of its first function's, so
the program above is refused, and says so.

**What it reaches**: of the functions that take two and keep neither, on every target, two: `strings.FieldsFuncSeq` and `bytes.FieldsFuncSeq`. Functions the host keeps have static cells, one each already.

| | |
|---|---|
| Paid | 60 lines in `eval/call.go`; a call given two functions stages each twice more |
| Bought | the answer; and what an object of several methods needs |
| Refused now | a function that reads what another of the same call writes, where the host promises no order |
| Planted | `PlantFunctionsShareNothing`: the program prints 2 again |
| Emitted text | none of the corpus calls either function |
