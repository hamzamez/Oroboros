# 0315 — A target names its own printer

Date: 2026-12-29
Status: Accepted (hamza, 2026-12-29: "a target should be able to name its own printer")
Follows: [ADR 0006](0006-ir-file-format.md), [0038](0038-the-irs-text-is-read-not-written.md), [0039](0039-the-targets-are-go-windows-android-and-the-browser.md), [0178](0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md)

## Context

A target was (B, Δ, ι): declarations and realizations, which anyone writes in a file, and a code generator B, one of the compiler's four. Whoever wanted GLSL, SPIR-V or a chip of their own had to change the compiler. hamza's aim is
that they do not: the compiler stages, proves, chooses the numbers' forms, and hands over its last IR; the target writes it.

The IR's text was made to be that interface. The four printers are functions of it and of the target's declarations and of nothing else (ADR 0038), which the check asks of every program by printing it again from its text. A function
from a text to a text can be written in the language.

## Decision

1. **`printer "../toglsl.oro"`, in a target's file, says that a program in the language writes its code**, in place of `backend NAME`. The place is from the file that says it. It stands beside the target's folder, since every file in
   that folder declares the target.
2. **The program is a module that defines `pub fn print(ir ∈ String) (result.Result(String, String))`**: the code, or why the target has none for this program, which `oro gen` says as its refusal.
3. **What it is given is the text `gen -ir` writes**: the program ([ir.md](../spec/ir.md)), and after it `(hosts (glsl.sin "sin(%0)") …)`, how the target spells each operation the program calls, its operands by their places. So a
   `host expr` is written once, in the target's file.
4. **`print` is a function, and that is asked of it**: the compiler hands it over at a pure arrow, so it calls nothing of the world and writes nothing it does not own. One text has one code, as of the compiler's own printers.
   A table it makes, fills and gives up is no effect of it. That was refused, of any function given at a pure arrow, and is not now: what a function does to storage that is its own nobody can see (Lucassen and Gifford 1988).
5. **It is compiled once for this machine and kept**, until the compiler, the library, or a file in its folder changes.
6. **A target may glue another's declarations and name its own printer**, `glue js` and `printer "../to-ts.oro"`: the declarations are the other's and the code is its own.
7. `oro gen` writes the code. `oro build` puts it in the target's `artifact`, and runs the target's `build` command as for any other. `oro run` is refused: nothing here runs it.

## Why not

- **Leave `backend js` and throw the JavaScript away**, as the first trial did. Some choices were JavaScript's because of it, and nothing said which.
- **A command, `printer "python toglsl.py"`**, any program of the machine's. Compiling would run whatever a folder downloaded with a target names, and a printer could read the clock. A function in the language can do neither.
- **The printer as a parameter of `oro gen`**, a flag. A target without its printer is not one.
- **Templates in the target's file for the control flow too.** A template cannot say how a host binds a name, goes round a loop, or joins two ways; it is what the four printers are for, and each differs there most.
- **The trees in place of the text**, a library that reads the IR into values. It is a library, and can be written in the language on top of this by whoever writes a second printer.

## Consequences

- The four printers stay the compiler's: the check compares their text byte for byte, and the emission of a compile in a hundred milliseconds would not bear a second process.
- **A printer is trusted.** The compiler proves the program and not what the printer makes of it, as with its own four, which the differential harness holds to each other. A target from outside has that harness to write.
- Built: [ownprinter](../../gauntlet/results/ownprinter-2026-12-29.md).
