# A library says which of its calls wait for a window's messages

2027-01-01. The raylib session's wall 59, passed on as the book's B122. [ADR 0264](../../docs/decisions/0264-a-windows-program-opens-no-console.md), item 5. Code: `emit/target.go` (`declareModulesCalls`, `outsideProvides`).

## What was wrong

A windows program is linked for a window where it makes a call the target names with `window`, which is `GetMessageA`. raylib makes that call inside its DLL, so every game of it opened a console. Its library said ``window `raylib`.window_should_close``, where the compiler's own refusal had told it to, outside the `provides`. **Nothing there was ever looked at**: of a library's file only what is in the braces was read, and a line outside them was parsed and dropped, `link` and `triple` as well, and a `window` naming a call that exists nowhere.

## What is built

- `window f` and `console g` in a module, of its own calls: `provides windows box { window wait … }`.
- What stands outside the braces is refused, and where it goes is said.

## Measured

By the Subsystem in the file's header, 2 a window's and 3 a console's. A program that calls `box.wait` is 2; one that also prints, or makes the library's `console` call, 3; one that uses another call of the library, or none of it, 3. No library of ours has a line outside its braces.

## Paid and bought

- **Bought**: a windowed library's programs open no console. A line that did nothing is refused.
- **Paid**: 50 lines of the compiler. Compile time, emitted code, proofs: unchanged. **Refusals**: a form outside a library's `provides`, which had no effect.
- **Language**: two lines a target's file had may stand in a module.
