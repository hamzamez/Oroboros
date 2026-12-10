# 0219. A host method that writes a value of the language is the function it computes

Date: 2026-12-10
Status: Accepted

## Context

hamza, 2026-12-10: "our promise is give full access to the host, go has a bigInt library, people will have access to it". So
`go/math/big` is declared (set-aside-2026-12-09 §4, decided).

Its API is destination-passing: `z.Add(x, y)` sets z to x + y and returns z, and `GCD(x, y, a, b)` also sets the out parameters
x and y. On Go the language's ℤ is already `*big.Int`: bigint.oro's `repr big host`, the rung above the word (ADR 0034). A value
there is shared by pointer: `y = x`, a table's element and a tuple's component each copy the pointer, and a value is immutable
(ADR 0018). docs/mathbig-research.md has the derivation.

## Decision

1. **A method that writes its receiver, where the receiver is a value of the language, is declared as the function it computes,
   its receiver fresh.** Go's `z.Sqrt(x)` is `Sqrt(x ∈ big) (big)`, template `new(big.Int).Sqrt(${x})`, as bigint.oro's
   realizations of `+ - *` are. The declaration stays in the receiver type's module (`go/math/big/Int`), named as Go names it.
2. **An out parameter is a result** (ADR 0131's rule): GCD is ℤ × ℤ → ℤ × ℤ × ℤ, (d, x, y) with d = xa + yb.
3. **A method that only reads its receiver is declared as Go has it**, `Cmp(self ∈ big, y ∈ big)`.
4. **A nil answer is an Option by comma-ok at the call** (`ModInverse`, `ModSqrt`, `SetString`), not a niche on the language's
   `Int`, which would reach every `Option(Int)`, one held in a word included.
5. **A `big` parameter takes any integer.** The IR widens a word argument by `big-of` (measured: `Sqrt(1000)` from a word,
   `Sqrt(10^40 + 7)` from a constant, `Sqrt(n * n + 1)` from a run-time word), so a program writes ℤ and never the representation.
6. **The hand check reads the fresh receiver as a justified difference.** The hand declaration has one argument fewer than the
   survey's method, and its template calls the method on `new(big.Int)`.

Storage reuse, what the destination form is for in Go, is the compiler's: `big+!` and its siblings write a dying value's own
`*big.Int` where the release pass proves the death.

## Why not

- **`*big.Int` as a handle with mutating methods**, as `bytes.Buffer` is declared. A Buffer's pointer is held by nothing else,
  but a `*big.Int` is a value of the language, held by every name it was copied to. A write through one name would change the
  others. Either that is visible, a wrong answer, or every crossing copies, which makes two representations of one set: ADR
  0030's split for strings, needed there because a host's string and ours differ, and not needed here because the host's
  integers and ours are one set.
- **The receiver as an `inout` cell of the language** (`Add(z ∈ Int inout, x, y)`). A cell is a place, but its contents are a
  value still, and they may be shared with any name the value was copied to. ADR 0048 makes a host's write to a cell go to a fresh
  copy, which is this decision written longer.
- **Withholding math/big because the language owns ℤ** (set-aside-2026-12-09 §4's recommendation). The promise is full access to
  the host (hamza). Every operation of the package is offered; only aliasing a value is not, which the language offers for no
  set.
- **A Go-only `Int` distinct from the language's**: the same split as the handle, without its one use.

## Consequences

- `go/math/big`'s `Int` operations are reachable from a program as functions on ℤ, Go-only (Tier 2): the number theory (GCD,
  ModInverse, Exp, ModSqrt, Sqrt, Binomial, Jacobi, ProbablyPrime), Euclidean Div and Mod beside the language's T-division, and
  numerals in bases 2..62.
- A destination reused across calls (Go's `z.Add(z, x)` in a loop) is the compiler's to find; a program does not state it.
- Rat waits for ℚ's realization on Go (ADR 0188), and Float for `float`: each by this rule when a program asks.
- Several results need one Go expression, so GCD's template is a function literal. That is a closure in a template (the
  templates' cost, templates-research), owed to a statement template with named results if a measurement asks.
