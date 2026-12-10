# math/big on Go: the host's integers are the language's, 2026-12-10

hamza, 2026-12-10, on set-aside-2026-12-09 §4: "our promise is give full access to the host, go has a bigInt library, people
will have access to it". So `go/math/big` is declared. This note settles how, by the algebra.

## 1. What the package is

`math/big` is three number systems: `Int` (ℤ), `Rat` (ℚ) and `Float` (a binary floating point of any precision). Its API is
destination-passing. `z.Add(x, y)` sets z to x + y and returns z, so one object can be reused across operations, which is Go's
device for not allocating. Every `*Int` method has this form, `z.Op(args) *Int`. A few return more:
- `QuoRem`, `DivMod` and `Divide` return a quotient and a remainder.
- `GCD(x, y, a, b)` sets z to gcd(a, b) and x, y to Bézout's coefficients, which are out parameters.
- `SetString` returns ok.

And a few answer values: `Cmp`, `Sign`, `BitLen`, `ProbablyPrime`, `Jacobi`, `Text`, `Bytes`.

**On Go the language's ℤ is already `*big.Int`.** `targets/go/bigint.oro` declares `repr big host` with `set big = host
"*big.Int"`. The rung above the word (ir/big.go, ADR 0034) holds a value there where its facts demand it, and in the word
elsewhere. So `math/big.Int` is no second set: it is ℤ, and its `*Int` is the rung's representation.

## 2. The receiver is a cell, and a value is not

Read as algebra, `z.Op(x, y)` is the state-passing translation of z := Op(x, y): a write of the cell z, its old contents unread
(Add, Mul, GCD) or read (`z.Add(z, x)`). The language has that state too, a `var` cell (ADR 0047). But its values are immutable,
and the rung holds them as pointers: `y = x` copies the pointer, and so does a table's element or a tuple's component. A host
call that wrote into a value's `*big.Int` would change every name holding that pointer, and that is a wrong answer, not a
representation choice.

So the receiver is fresh at every call. **Each method is the function it computes on ℤ**, Op(x, y), its template
`new(big.Int).Op(${x}, ${y})`, exactly as `bigint.oro`'s realizations of `+`, `-`, `*` are written. What the destination form
buys, reuse of storage, the compiler already has where it can prove it: `big+!` and its siblings write a dying value's own
`*big.Int` (bigint.oro, "the destination forms"), decided by the release pass, which knows the death. An out parameter is a
result (ADR 0131's rule for C, Go's `out τ`), so GCD is a function ℤ × ℤ → ℤ × ℤ × ℤ.

**Not taken: `*big.Int` as a handle with mutating methods, as `bytes.Buffer` is declared.** A Buffer is not a value of the
language: nothing else holds its pointer. A `*big.Int` is, so its handle would alias the language's integers. Either the program
could see the aliasing (a wrong answer), or every crossing would copy (a second representation of ℤ, the split ADR 0030 makes for
strings, where none is needed, since the host's set and ours are one).

**Full access is kept.** Every operation of the package is declared, each the function it is: what a Go programmer can compute
with `math/big`, a program can compute here. What is not offered is aliasing a value, which the language has for no set.

## 3. What each declaration is

| Go | declared | the algebra |
|---|---|---|
| `Add Sub Mul Neg Abs` | ℤ's own `+ - * -x`, and `Abs` | the ring; no declaration needed but Abs |
| `Quo Rem QuoRem` | T-division, the language's `/ %` | bigint.oro's choice; QuoRem the pair |
| `Div Mod DivMod` | Euclidean division: 0 ≤ r < \|m\| | ≠ `/ %` on negatives; `mod` equals Mod only for m > 0 |
| `Divide(x, y, z, mode)` | a quotient rounded by a mode | Go 1.27's; the remainder's sign by the mode |
| `GCD` | (d, x, y), d = xa + yb, d ≥ 0 | Bézout's identity |
| `ModInverse(g, n)` | x with gx ≡ 1 (mod n), none where gcd ≠ 1 | an Option: Go answers nil |
| `Exp(x, y, m)` | xʸ mod \|m\| (xʸ where m is 0) | square-and-multiply in ℤ/m |
| `ModSqrt(x, p)` | a square root mod a prime, none where x is no square | an Option |
| `Sqrt(x)` | ⌊√x⌋, x ≥ 0 | the integer square root |
| `Binomial(n, k)`, `MulRange(a, b)` | C(n, k); ∏ of a..b | |
| `Jacobi(x, y)`, `ProbablyPrime(n)` | the Jacobi symbol, y odd; a probabilistic primality test | ProbablyPrime's error ≤ 4⁻ⁿ is the host's, Tier 2 |
| `Cmp CmpAbs Sign BitLen Bit TrailingZeroBits` | answers about a value | |
| `And Or Xor Not AndNot Lsh Rsh SetBit` | ℤ's bit operations, two's complement of any width | the language's own but AndNot and SetBit |
| `Text(b) SetString(s, b)` | the numeral in base b, 2..62, and its partial inverse | a numeral's parse, an Option |
| `Bytes SetBytes FillBytes` | \|x\| big-endian, and back | the magnitude's base-256 numeral |
| `Int64 Uint64 IsInt64 IsUint64` | the narrowings to S and U, and their tests | |

Rat and Float are not here. ℚ's realization on Go is the language's numeric sort (ADR 0188), and Float waits for `float` (ADR
0188's not built). Each is a later step, by the same rule, when a program asks.

## 4. What is to be decided by building

- **How a host declaration's parameter takes the rung's representation.** A parameter of the set `big` is bigint.oro's; whether
  the IR converts a word argument by `big-of` at a host call as it does at the language's operations is a measurement, the
  first thing built.
- **The hand check.** The survey generates math/big's methods over the `*Int` receiver. Declared as functions over ℤ, each
  differs from the survey by the receiver and the fresh destination. Is that one justified difference, or an exemption per name?
- **Coverage.** The tool leaves math/big out on purpose today; it joins.

An ADR fixes §2, with its "Why not" the handle form.
