# 0264 — A window's program opens no console

Date: 2026-12-22
Status: Accepted (hamza, 2026-12-22: "yes to both"), built ([waits](../../gauntlet/results/waits-2026-12-22.md)). Of the book's finding B44. Rests on [0126](0126-win32-is-by-header-and-a-c-type-name-is-its-whole-value-set.md) and [0169](0169-an-import-library-is-a-function-of-the-program.md).

## Context

Every windows program was linked for the console, so one with a window opened a console beside it, empty and closing the program when closed. Windows asks for one of two subsystems in the file's header before the program runs, so it is a fact of the program text and not something it does.

## Decision

1. **It is derived.** A program is a window's where it makes a call that waits for a window's messages and makes none that uses the console. Every other program is a console's, as before.
2. **The target says which calls those are**, in two lines of its own: ``window `windows/winuser`.GetMessageA`` and ``console `windows/processenv`.GetStdHandle``. Each names host calls the target declares, or it is refused; layers glue them by union.
3. **What the runtime says is not the program's use.** It writes to standard error that memory is out, in every program that stores. It asks for that handle by a declaration of its own (`std`, targets/win32/os.oro), so the program's calls are the program's.
4. **The module says it**, by LLVM's own `!llvm.linker.options`, `/SUBSYSTEM:WINDOWS`, which the linker takes over the build script's `-subsystem:console`. The script stays a function of the target and the imports, and a console's module is unchanged by a byte.
5. **A library says it of its own calls** (2027-01-01, the raylib session's wall 59). raylib waits for the messages inside its DLL, so no program of it calls `GetMessageA`, and each opened a console. `provides windows raylib { window window_should_close … }` says it: the line stands in the module, and names calls of that module and of no other.

## Why not

- **A flag of `oro build`**: whoever builds must remember it, and a program would be two programs by how it was built.
- **A word in the program**: the program says it already, by what it calls.
- **Whether `CreateWindowExA` is called**: eight programs of the corpus make a window and print what it says, on no screen. Waiting for messages is what a program does whose person is at the window.
- **The library's line outside the braces**, where the refusal had sent it: a file may provide for two targets, and there it is not said of which. What stood there, a `window`, a `link`, a `triple`, was read and forgotten, and is refused.
- **The module's imports asked for `GetStdHandle`**: the runtime's own is among them (item 3).

## Consequences

- A window's program that ends by `abandon`, or for want of memory, says why to nobody, unless its output was redirected.
- A program that waits for messages and also prints keeps its console, and says so by printing.
- Another call that waits (`PeekMessageA`, `WaitMessage`), or that uses the console, joins its line when it is declared.
