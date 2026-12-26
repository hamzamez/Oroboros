# An object of the program's own, which Windows calls

*2026-12-26. [com-research](../../docs/com-research.md) §7 and §9's step 6. The program is [examples/win/outline.oro](../../examples/win/outline.oro): an XML document's elements, read by Windows' own reader, which asks the program for each piece of the text.*

```oro
var bytes := 0
input = ISequentialStream.new(record {
    Read : fn(n) {
        var b := array { 0 : _ ∈ 0..n-1 }
        … the next bytes of standard input into b, got of them …
        bytes := (bytes + got) mod 2^31
        result.'ok(b[0:got])
    },
    Write : fn(_) { result.'err(winerror.E_NOTIMPL) }
})
```

```
shop name="corner"
  item price="3" fresh="yes"
    "p&r"
  none
76 bytes
```

It runs on x86_64 and on i686. The program writes no `Release`: the reader keeps the stream for as long as it needs it, and the last of the two to let go frees it. A document of 189,011 bytes comes in pieces, and one that is not well formed is said with its line and its place.

## What it is

An object is an address whose first word is the address of a table of functions. Here one block holds both, 16 bytes and then the table, and `targets/win32/object.oro` makes it **in the language**: a record of functions written at an address, as a window's class is, a count beside it, and COM's three methods, `QueryInterface`, `AddRef` and `Release`, written once for every interface. A module of an interface says its own methods and what each answers: `ISequentialStream.new` is 25 lines.

**The compiler knows nothing of COM still.** What the functions capture is `main`'s cells, which on Windows are already the program's static state wherever a kept function reaches them (ADR 0133), so when the count reaches 0 there is only the block to free. 4,000,000 objects made, read once and let go hold 3.6 MB at their most, and 1,000,000 take half a second.

A function given to the host **answers its bytes**, and the module copies them where the host wants them, and says how many. Asked for more than 65,536 it is asked for 65,536, as the interface allows. An answer longer than what was asked is `E_UNEXPECTED`, and nothing is copied.

## What failed first

- **A function kept in one arm of a choice, or in a loop, was refused** with the compiler's own words, *"one arm of a choice gives Int and another eval.slot"*. Its cell became static where the function was given, and not in the other arm. A function kept by a host's own call had the answer already, static from where the cell is made, and one kept in a record or as an address had not. One rule now. The first mend was of the arm alone, and the loop showed it was a patch.
- **A target's definition could not take a record of functions** (ADR 0298): it was taken apart for a program's definitions only.
- **`IUnknown*` was drafted as a plain address** in `IXmlReader.SetInput` and in the two functions that make an audio effect: `ddraw.h` says `#define IUnknown void`, and every header read after it had it so.
- **`RtlMoveMemory` was declared with a length of 32 bits** by `windows/bstr` and of 64 by the others. It is a macro in the SDK, so no check asked clang of it, and LLVM refused a program with both. `TestAFunctionHasOneWidthAtAPlace` asks it now of every function two declarations share.
- **`xmllite`'s constants were not drafted**, a header's being read only where a function of it is declared. An interface asked for counts too.

## Tests

| test | sees |
|---|---|
| `TestAnXMLReaderReadsTheProgramsStream` | the program over four documents, both triples |
| `TestAnObjectWindowsCalls` | each method through its table: bytes and their count, a failure, a table given whole, an interface it has not, itself, both triples |
| `TestAFunctionIsKeptInOneArm` | either arm, and 200,000 objects made in a loop; the planted fault makes a cell static from where its function is given |
| `TestAFunctionHasOneWidthAtAPlace` | both targets' declarations, a planted length of 32 bits |

## Paid and bought

- **Bought**: any interface a program must implement is 25 lines of J in a module, and no compiler.
- **Compiler**: the restart is 14 lines, the record of functions in a target's definition 3.
- **Language**: nothing new to write. A function the host keeps may be given in an arm or in a loop, by any way it is given.
- **Proofs**: `outline` 52 of 52 operations and 14 of 14 loops.
- **Emitted text of other programs**: none should change, a cell being static from its beginning only where it was refused before; the batch's check says.
- **Not measured**: the reader's time against the same program in C.
- **Not built**: an object of another interface, until a program needs one; one that Windows calls from another thread; one whose captures are its own and die with it, which is [ADR 0289](../../docs/decisions/0289-a-definition-may-name-itself-in-the-object-it-answers.md)'s "not yet".
