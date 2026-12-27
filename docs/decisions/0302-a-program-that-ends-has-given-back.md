# 0302 — A program that ends has given back what it borrowed

Date: 2026-12-26
Status: Accepted (hamza, 2026-12-26: "do what the algebra say", asked whether `oro build` should refuse a `main` that ends without giving back what it borrowed), built

## Context

What a host gives and takes back, a device context, a lock on a block, is given up once on each path of a function ([0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md)). `oro gen` asked it of a `main` and `oro build` did not, on windows alone:

```oro
export fn main() () {
    case winuser.GetDC('none) {
        'some(d) -> ignore(io.print_line(int.decimal(wingdi.GetDeviceCaps(d, 8))))      // and no ReleaseDC
        'none -> ()
    }
}
```

A windows program's `main` leaves by `ExitProcess(0)`, a call that never returns, and a path that never returns was read as a stop, which owes nothing. On Go and in the browser `main` returns, and it was asked. So whether a program was right hung on the command and on the target.

## Decision

**A path that ends the program with status 0 is an end, and owes what a return owes. A status the run decides is an end where its fact holds 0 (2026-12-27; it was read as a stop). Any other that never returns is a stop, and owes nothing**: `abandon`, a trap, an exit of another status. It is the same whether the compiler wrote the exit or the program did, `os.exit(0)`.

## Why not

- **The host takes everything back when a process ends**, so nothing is lost. It is true, and it is a fact about processes and not about the function: the same body called from a loop loses one each round, and was refused there.
- **Every exit an end.** A program that stops on a fault has not come to where it gives back, and would have to give back at each `abandon` what the stop does away with. Erlang's crash is the same.
- **A mark on the exit that the compiler writes.** It does not hold in the IR's text, and a program's own `os.exit(0)` would mean another thing than `main`'s last line.

## Consequences

- `ir/taken.go`'s `endsWell` is asked by W19 and by the compiler's own endings (`implicit`, ADR 0292), so a value of an implicit kind held to the end is ended there.
- `TestAProgramThatEndsHasGivenBack`, with `PlantEndOwesNothing`.
