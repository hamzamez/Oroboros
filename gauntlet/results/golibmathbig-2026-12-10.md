# math/big: the host's integers are the language's, 2026-12-10

**What it was.** hamza's decision of set-aside-2026-12-09 §4 (2026-12-10: "our promise is give full access to the host, go has a
bigInt library, people will have access to it"), built by docs/mathbig-research.md and ADR 0219.

**The algebra.** On Go the language's ℤ is already `*big.Int`, the rung above the word, so math/big's Int is no second set. Its
API is destination-passing, `z.Op(x, y)`. A value of the language is shared by pointer and immutable, so each writing method is
declared as the function it computes, its receiver fresh, `new(big.Int).Op(…)`. An out parameter is a result (GCD's Bézout
coefficients), a nil answer an Option by comma-ok, and a reading method keeps its `self`. Division comes twice, as Go has it:
T-division (Quo, Rem, the language's `/ %`) and Euclidean (Div, Mod, 0 ≤ m < |y|).

## Measured first: the crossing

A host parameter of the set `big` takes any integer of the program:
- `Sqrt(1000)`, a word, widened by `big-of`;
- `Sqrt(10^40 + 7)`, a constant past the word;
- `Sqrt(n * n + 1)`, n read at run time.

A result is the language's integer, used in arithmetic at once: `x * n + y * 46 == d` of GCD's answer. Nothing in the
compiler changed for it.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/mathbig.oro`, and `mathbigReference` in golib_test.go, written in Go's destination-passing form.

| law | printed |
|---|---|
| T-division and Euclidean of −7 by 2, and 7 by −2 | -3 -1 -4 1 -3 1 |
| x = y·q + r both ways, 0 ≤ Mod < \|y\| | true true true |
| d = gcd(2⁸⁹3²⁰, 2⁷⁰5³⁰3⁷) = xa + yb, d dividing both | 2581953874508978520588288 true true |
| g·g⁻¹ ≡ 1 mod 2¹²⁷ − 1; no inverse of 6 mod 9 | 1 none |
| Fermat at 2¹²⁷ − 1; ProbablyPrime of it and of 2¹²⁷ + 1; Exp without a modulus | 1 true false true |
| ⌊√(10⁴⁰ + 7)⌋ and its bracket; a root of 2 mod 7 squared; Jacobi (2/7), (3/7) | 100000000000000000000 true 2 1 -1 |
| base 62 and back; Bytes and SetBytes of −p give \|p\|; "12x4" refused; String is decimal | 3Tx16Db2JPSS4TzoryCQO3 true true refused true |
| C(50, 25) = 26⋯50 / 1⋯25; bits of 2¹⁰⁰; Rsh(Lsh(5, 200), 199); Sign; Cmp | 126410606437752 true 101 100 1 10 -1 -1 |

## The hand check: a fresh receiver is a justified difference

The survey declares each method on its receiver, `z.Sqrt(x)` with two arguments, so every writing method first failed on
arity. ADR 0219 item 6 is now a rule, `freshReceiver` in tooling_test.go:
- it applies where the host's form is a method call on a pointer receiver that the hand template constructs fresh;
- the template must call the host's method on `new(T)`;
- each further `new(T)` is an out parameter, so the host's arity is the hand's plus the receiver plus those;
- the arguments align before or after the out parameters (QuoRem's come last, GCD's first);
- each result is the host's, an out parameter's, or a comma-ok's flag.

`TestAFreshReceiverIsTheFunctionItComputes` witnesses it. Sqrt calling Abs is caught, and so is GCD with one out parameter
fewer. Under `PlantFreshReceiverAny` the first passes.

## What failed first

- **`Nat` is unbounded above.** BitLen declared `(Nat)` made an argument of `fmt.Println` past the word. Its set is
  0..2⁶³ − 1, since Go answers an `int`.
- **A niche on the language's `Int` would reach every `Option(Int)`**, one held in a word included. So ModInverse, ModSqrt and
  SetString answer by comma-ok at the call instead.
- **Go's `uint` parameters** (Lsh, Rsh, SetBit's bit) are taken as `0..2^64-1`. A narrower set is a `where` there, since the
  check reads an argument's set exactly.
- **A finding, to fix: `==` of two Go strings.** `bi.String(-5) == go.string_of_bytes(…)` reaches the IR as an equality of
  integers, and the verifier's W5 refuses it ("%3 is go.bytestring and flows into (eq …), which is int"). No wrong code is
  emitted, but the message is the verifier's, not the program's. By ADR 0186 a host set's diagonal is the host's equality where
  its representation is injective, or a refusal saying so. The program uses `go.==` meanwhile. It goes in the plan.
- **GCD's answer carries no claim**, so `Rem(a, d)` owes d ≠ 0 and the program guards it. Bézout's identity as the declaration's
  `ensure` would be a host's formula, owing its sentence in host-ensures-evidence.txt (ADR 0145 L5).

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed; GCD's, ModInverse's and ModSqrt's templates are function literals (a closure in a template, ADR 0219's consequence) |
| compiler, language lines | none; the hand check about 70 lines with its test |
| declarations | math/big: MaxBase, NewInt, Jacobi; Int's 28 writing methods (fresh receiver) and 15 reading ones |
| coverage | 1,846 of 2,496 → 1,891 of 2,667 (math/big joins, 45 of 171: Rat and Float, 120 names, not declared) |
| decisions | ADR 0219 |

## Not built

- Rat (ℚ's realization on Go, ADR 0188) and Float (`float`), each by ADR 0219 when a program asks.
- Bézout's identity, Euclid's bounds and ⌊√x⌋'s bracket as `ensure`s: host formulas, each owing its evidence row.
- `==` on a host set refused while staging, or read as the host's equality (above).
