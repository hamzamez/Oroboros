# ownprinters: four walls of a target made outside the compiler (2026-12-31)

From the raylib session's GLSL target, whose printer is a program ([ADR 0315](../../docs/decisions/0315-a-target-names-its-own-printer.md)). [notext](notext-2026-12-31.md) is the fifth.

**29. A `where` that bounds a float asked for an integer.** `sqrt(x ∈ F32) (F32) pure where 0 <= x && x <= 2^60`, given half of x, was refused: *a value is N, but 0..2^60 is required here*. A host's constant bounds on a parameter are its range (ADR 0075), and between 0 and 1 a float has 0.5, so for `F64` they stay conditions and are proven. It was asked of the
name `f64`, and a format within it, `float(2, 24, -126, 127)`, has another. It is asked of the set now (`emit/wherebounds.go`, `ofDoubles`).

**37. A printer was compiled again when any file beside it changed**, and the programs it prints lie beside it. Its key held every file of its folder. What its compile can read there is: what it names with `use`, and what that names; a file of the name of a library's module, which it would hide; and what `provides` a target something.
The key has those (`cmd/build/printer.go`, `printerReaches`). One of raylib's shaders edited, another compiled: 8.8 s before, 0.6 after.

**37 too. `abandon` in a printer showed Go's `panic:` and a stack** of code nobody wrote. It is the text given to `abandon`: *it stopped: no such ink*.

**38. A set of the target's own was in the text by its name in the language alone.** Its spelling stands behind the operations', where a value of the program is in one:

```lisp
(hosts
  (glsl.wood "wood"))
(types
  (glsl.Picture "sampler2D"))
```

**30 is declined**: names for the parameters in the text, so that a shader's `ms` is found by its name. A parameter's name binds, and means nothing. Two programs that differ in it alone are one program, and a printer that is given the name could tell them apart. What the outside sets by a name is an operation of the target's, `pub fn ms() (0..2^24) pure { host expr "ms" }`, which the
raylib session does already.

## Paid and bought

| | |
|---|---|
| refused before, accepted now | a number of a format given where a host bounds it by a `where`, when the bounds follow |
| emitted text | none of 489 examples on Windows, Go and the browser |
| compile time | a printer's folder read at each compile, where only its files' dates were asked: within the noise of 0.6 s |
| compiler | 100 lines, 74 of them the printer's key |
| language, proofs | none changed |
| made less general | nothing |

`TestADoublesWhere` asks a format by its set and by a name, `TestATargetsOwnPrinter` the rest: a program beside the printer changed, the module it uses, one which that uses, one that hides the library's, what gives a target something; a printer that stops; a set of the target's. The faults: the bounds a range again, no other file read, the host's stack shown.

**Not built**: `round(F64) { again(…) }`, a loop's turn in one rounding (36). The refusal says what to write.
