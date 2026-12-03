# The JVM printer's double word deleted down to its kernel (2026-12-03)

[assessment-2026-12-03](../../docs/assessment-2026-12-03.md) §5 item 4's last part, gokernel's step on the JVM. Since
[jvmlaws](jvmlaws-2026-12-03.md) the JVM's double word is the theory's, so its printer needs only the kernel.

## What was measured first

- **`ORO_EXPANDWHY`** over the 171 JVM programs of the sweep: no function is left to the printer.
- **A probe at the JVM printer's entry**, logging every statement that makes or reads a value of E, over the same programs.
  Every one is a kernel form, the set gokernel found on Go:

  | form | count |
  |---|---|
  | `>>` of E by a constant, a read-back | 28 |
  | `&` of E with a mask | 24 |
  | `−` of two words into E | 10 |
  | `+` of two words into E | 8 |
  | `·` of two words into E (by a word or a constant) | 10 |

  There are no joins, no loop variables, no tables, no comparisons and no negations of E, and no divisions either: the reciprocal
  took the quotients by a constant. The tests add the 2-by-1 division by a run-time word (`divw`, `remw`), and the composition
  of the digits it divides, `<< 64` and `|`.

## What was built

- **`ir/java/double.go` holds the kernel alone**, 445 → 331 lines:
  - `+`, `−` and `·` of two words into E;
  - `<< 64` and `|`, the digits composed;
  - `>>` by a constant and `&`, read back;
  - `/` and `%` of a natural by a word, one `oroDivlu` (Knuth's in base 2³²), the remainder x − q·w on the low digit.
- **`kernel()` states the contract** at the printer's entry, as Go's does: a value of E is a statement's result, made and read
  back by those forms, and anything else is refused by name ("the double word reaches the JVM only as its theory's kernel").
- **Deleted**:
  - from `double.go`: the negation, the comparisons, the shift by a run-time count, the division by 2ᵏ, the signed division and
    `mod`, Horner's remainder, and the tables of E;
  - from `java.go` (74 lines): an `if`'s and a loop's join of E, a loop variable and a loop result of E, and a table of E (its
    read, literal, store, size and length);
  - `PlantRemOneDivision` (the JVM's) and `PlantJavaByPrinter`.
- **The witnesses moved where their faults live.** W14 (`PlantW14JoinsUnread`) and W5 (`PlantW5DoubleJoinRange`) are witnessed on
  windows, whose LLVM keeps E as its own `i128` and its joins with it. The JVM's `PlantDoubleCarryDropped` is the kernel's sum,
  which the theory's instances print, so its witness needs no switch.

## Paid and bought

- **Emitted text**: none. The check is byte-identical on 728 programs: the deleted code was reached by nothing.
- **Compiler lines**: `ir` +98 −281, net −183, so `ir/java` lost a quarter of its double word. This is the rewrite's measure, the
  second printer's deletion after Go's.
- **Proofs, refusals, run time, compile time**: unchanged.

## Not built

- JavaScript's pair as a theory. The browser's U is a pair of 32-bit digits (ADR 0151), and its E is BigInt; both are the
  printer's.
- LLVM keeps E as `i128`, its own type, by design: the native targets print the double word as LLVM's.
