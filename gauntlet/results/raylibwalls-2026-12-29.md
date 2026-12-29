# Six walls of a C binding

2026-12-29. Branch `after`. The raylib session has declared all of raylib 6.2, and each wall it met has its smallest program (`C:/d/raylib/walls`, 39 to 45). Six are mended here; one is left.

| wall | what was so | now |
|---|---|---|
| 39 | a function C calls that answers nothing had no C type | `fn(n ∈ S) ()` is C's `void (*)(int)`; gdi32's `LineDDA`, left out of the Windows declarations for this, calls one in the test |
| 40 | a buffer lent to C at each entry of a table was refused, and the way round it found [a wrong answer](lentagain-2026-12-29.md) | accepted, and given back once |
| 41 | `where held.data ↦ _ ensure held'.data ↦ _` of a struct C changes in place was refused in words about records | the call takes the part that was there and gives the one it puts there |
| 42 | a C function of any number of arguments was called as one of those it is given, and read a double as 0.0 | `call _snprintf(buffer, count, format, ..., x)`, C's own `...` at its place in the prototype |
| 43 | a table of integers was given where C's floats are owed, and LLVM refused it | refused, by the kind of its elements |
| 45 | a set declared twice in a target's module: the last was taken and nobody told | refused, as a function's or a program's own is |

**44 is left**: a function that captures nothing has an address for each place it is given to C, and C's "take this one out again" compares addresses. It would have one wrapper a function, and not one a call.

## What `...` is

C's prototype `int _snprintf(char*, size_t, const char*, ...)` names three arguments and says there may be more. The Win64 convention passes a double that the prototype does not name in the integer register as well as the floating one, and a
function that reads its arguments by `va_arg` looks there. So LLVM is told the function's own type, `call i32 (ptr, i64, ptr, ...) @_snprintf(…)`, and the call is right on both triples. What stands after the dots is what C promotes: a float
is passed as a double and a small integer as an int, so a declaration that says `llvm.float` or `0..255` there is refused and told which. It is never `stdcall`, whose callee takes its arguments off the stack and would have to know their number.

One C function has then several declarations, one for each list of arguments a program gives it, all of one symbol.

## What failed first

- **A set declared twice in a scratch folder** stopped every compile of that folder's programs, on every target: a library fragment that does not read is refused whoever uses it. It is the rule for any fragment that does not parse, and was so before.
- **The struct's new part was read as the old one.** The value stood in the cell the struct crosses in, and what is read out of a cell is what was put in it: `memory.Free(h)` after `memory.Crop(h)` was refused as a use after the end. The cell holds another after a call that takes the part and gives one.

## Paid and bought

| | |
|---|---|
| bought | five refusals of right programs gone, one wrong answer (42) and one late refusal (43) |
| emitted text | none of the corpus (the sweep before the last three; the merge's check says of the rest) |
| the language | one form in a C declaration, `...`; no word |
| the compiler | some 110 lines |
| compile time, run time | nothing measurable |

Owed: `LineDDA` in the declarations, and the variadic functions the survey leaves out (`wsprintfA`); one address for one function.
