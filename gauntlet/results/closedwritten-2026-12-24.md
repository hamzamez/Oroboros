# A closed loop read what a table was made of, not what a host wrote in it

2026-12-24. A wrong answer, on Go and windows, in main since 2026-12-18, found by the worker of Win32's files.

```oro
use io
use go/encoding/hex

export fn main() {
    var c := array { 0 : _ ∈ 0..9 }
    ignore(hex.Encode(c, array { 18, 52 }))
    ignore(io.print_int(loop i = 0 { i >= len(c) -> i; c[i] == 0 -> i; else -> again(i + 1) }))
}
```

It printed 0, and it is 4: Encode wrote "1234" in the first four places.

## Why

A loop over constants alone is run while compiling (ADR 0250). A table of zeros is made of constants, so `c` was closed. But a host that writes a buffer writes in place, and hands back the same storage (ADR 0070), so the IR has one name for the table before and after the call. The prover is told the two apart by a name of the second (`#after`), which is erased once the claims are decided, and the run comes later. So the
run saw zeros. It is what [wrong-answers](../../docs/wrong-answers.md) calls *where a fact holds*: said of a storage, and true of it at one time.

## Mended

A buffer is closed only where nothing but the program's own statements write it (`ir/closed.go`, `written`): a call that is lent it, or a part of it, to write, ends it. A call that only reads it does not.

Asked of the others that read a table's making: the prover refuses both `assert c[3] == 0` and a header that asks for zeros after the call; two reads of one place about the call are two; the search of the dead zero fill asks for a write of every place.

## Witness

`TestAClosedLoopReadsWhatAHostWrote`: the table lent, a part of it lent, and lent twice with a loop after each; `PlantClosedHostWrite` runs all three on the zeros. The random programs of host calls (`cmd/gen/reach_test.go`) are compiled and not run against a meaning, which is why nothing had found it.

## Paid and bought

- **Bought**: a right answer. **Paid**: 45 lines. **Emitted text**: the merge's check says; a loop over a table a host only reads is still run.
- **Owed**: random programs whose host calls write a buffer, run and compared with the interpreter's meaning of the call.
