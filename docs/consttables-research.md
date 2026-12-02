# A table of constants is static data (assessment-2026-12-02b §5 item 1)

## 1. What it is

A table every element of which is a constant, `array { 10, 20, 30 }` or a menu's identifiers, is a closed value: a constant of the
program, as an integer literal is. The language's tables are immutable values (ADR 0018); a write happens only to a buffer, which is
fresh. So a closed table has one value for the program's whole run, and its representation is that value stored once, in the
program's read-only data: made never, released never, and borrowed by every reader (the frame rule, as ADR 0157 holds a constant of
ℤ: "a numeral in read-only data where only borrowed"). A buffer made from one is a copy, as a buffer made from any table it does not
own already is (`eval`'s `adopt` fills a fresh buffer from a table that is not live).

Today each is made where it is used: allocated, filled by n stores, released at its death (the old compiler, and the evaluator since
getput-2026-12-02 once in front of a loop that reads it). On windows that is a call of the allocator, n stores and a release per
table per run of that point; TinyRetroPad's menus and commands hold 44.

## 2. What exists

- The IR has the operation: `(val (%t T) (global NAME))`, `OGlobal`, and a program's globals, `(global NAME TYPE LIT)` (spec §2.4,
  `ir/read.go`, `ir/verify.go`'s check that a read global is defined). Nothing produces one since the term backends were deleted.
- The Go, JVM and JavaScript printers name a global at its read; none writes its definition. The LLVM printer writes module
  constants already, a string's bytes (`@.str.N`), which is the precedent for its form.
- The interval analysis gives a global only its declared type's facts: the element hull is in the type (`array (int 10 30)`), the
  length is not, so an index the literal's length proves would be refused.
- Release (ADR 0096) releases only births and what is moved from one; a global is neither, so it is never released, which is right.

## 3. What is to decide

1. **Facts.** A global's length and elements are its literal's, exactly as for the operation `array` of constants. The analysis is
   per function, so the read carries its literal (the statement's `Lit`), and its facts are computed from it, the same as an
   `array` of those constants would have. Nothing about a proof changes.
2. **Ownership at a result.** A call's result is a birth to its caller (spec §2.5, W13), which releases it at its death. A global
   returned would be released: freed static memory. So a function never returns one. Within a function a global is a borrow; at a
   result, a block's outlined result included, it is copied (the result's birth), or, where the result is the global itself and
   its caller can read it, the read is made at the caller instead (a constant is rematerialized inside a block today; a global is
   one more constant).
3. **Where a table is a global.** Every element a constant integer (or a constant of a sort a printer can write as data: a string's
   pointer on LLVM is one, `@.str.N`); a table built by a rule over constants is a candidate once folded, not now.
4. **Names.** By content: one global per distinct literal and element type, so two reads of one menu share it.
5. **The printers.** Go: a package-level `var gN = []T{…}` (a slice the program never writes, since nothing writes a table);
   the JVM: a `static final` array; JavaScript: a module-level `const`; LLVM: `@gN = private unnamed_addr constant { i64, [n x T] }`,
   the table's layout (its length then its elements, llvm.md §4), read through its address. Each beside the host's constants of ℤ
   (ADR 0157), whose registries (`emit/host.go`, keyed by content, written once by the file writers) are the mechanism.
6. **The text.** A global's read carries its literal, `(global NAME (array 10 20 30))`, so a function stays self-contained for the
   analysis and for its printer, which writes the definitions of the globals it reads; the program's own list of globals (spec
   §2.4) is not needed.

## 4. What it costs and buys

Buys: per table per run, one allocation, n stores and one release fewer on windows, an allocation on the hosts; code size by the same
(TinyRetroPad's 44 tables). Costs: the IR's globals carried through the evaluator's units and each printer's module, the facts read
from a literal, and the rule at a result. Measured on `trp.exe` (held by `evalsize.txt`) and on the gauntlet's programs that read a
literal table.

## 5. The order

1. The facts from the literal (a global read proves what the `array` it replaces proves), with a test.
2. The evaluator emitting a global for a closed table of integers, with the module's definitions in each printer; the eval gate and
   the differential the judges; the emission baseline (the old compiler's) unchanged.
3. The rule at a result, with its planted fault: a global returned and released.
4. Strings' tables on LLVM, if a measurement asks.
