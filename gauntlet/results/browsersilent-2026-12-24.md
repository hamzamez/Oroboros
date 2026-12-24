# Four things a page did silently wrong

2026-12-24. The browser's workers wrote thirty pages, and four calls did nothing, or something else, with no word. None had left the branch.

| | was | now |
|---|---|---|
| **a finished table at `Any`** | `Array.pop(ns)` compiled, `assert len(ns) == n` after it was proven, and `ns[n - 1]` read past the end | refused: a call that is not pure and says nothing may write what it is given, whatever set the parameter is of (ADR 0191). A declaration may now say `ensure x' == x` of an `Any` |
| **`removeEventListener`** | removed nothing: the host looks for the same function again, and one bound to a name and given twice is written twice | not declared, nor `MediaQueryList.removeListener`: a function of ours is what it answers and has no identity. A listener is ended by `once`, or by an `AbortSignal` in its options |
| **88 names with a hyphen** | `d.font-family`, a subtraction | `d['font-family']` |
| **four calls that write 32-bit floats** | given a fresh `Float32Array`, and what they wrote went with it | what was written is put back in the program's table. Two that write two tables each are not declared: a call that is lent two buffers is not built (ADR 0070) |

The first is the language's and the same on every target: on Go, `func(v any) { v.([]string)[0] = "z" }` given a finished table changed it.

Witnesses: `TestATableGivenAtAnyMayBeWritten` with `emit.PlantAnyWritesNothing`; a claim of `TestJavaScriptsLibraryInABrowser` that reads the floats back; four rows of `prose_media.tsv`, asked of Chrome.

## Also: a parameter whose set is not said

`fn search(p ∈ String, z, step)` was refused on Windows for the tuple given at z, "but Any is required": the rule of [objectset](objectset-2026-12-24.md) asked a claim of a parameter that makes none. Found by the book's chapter on C before it was merged.

## Paid and bought

| | |
|---|---|
| refusals | a finished table at a host's `Any`, where the call may write it: no program of the corpus did it |
| declarations | 8 fewer in the browser; 14 of Go's and JavaScript's now say that they leave the value as it was |
| compiler | 35 lines |
| emitted text | none of the corpus's |
| compile time | one walk of the declarations at a load: not measured |
