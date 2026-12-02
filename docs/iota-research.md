# ι as data: a carrier is a product, an operation a term over its components (rewrite step 4, its second half)

**Agreed** (hamza, 2026-12-02: "Agree to the recommendations, go ahead"): the printers' double-word code and JavaScript's pair pass
become theories in the language, the emitted text of Go, the JVM and JavaScript changing where E or the pair is used, each change
accepted with its reason and judged by answers, proofs and measured run time (ADR 0207's measure), not byte identity.

rho-research §9 settled ρ, measured: the integer rows' choices are one choice from one set of facts. What remains of "fourteen
passes are two" is ι, the realization of each operation at its rows. This note says what ι is, where each row's is today, and the
order in which they become one.

## 1. What ι is

A row r is held by a **carrier** C_r, a product of host values, C_r = H₁ × … × Hₖ, with an abstraction d_r : C_r ⇀ ℤ injective on
the row's domain (ADR 0083). A one-component carrier is the host's own value; a several-component one is a numeral in some base:

| row | carrier, by target | d |
|---|---|---|
| S | the word | the word read signed |
| U | the word (Go `uint64`, LLVM i64, the JVM `long`) or a pair of words (JavaScript, ADR 0151) | read unsigned; h·2³² + l |
| E | two words (Go, the JVM) or one i128 (LLVM) | h·2⁶⁴ + l mod 2¹²⁸, read by the fact (ADR 0105) |
| ℤ | the host's integer, or n limbs, or K(ℕ\*)'s numeral | the host's; Σ dᵢ·2⁶⁴ⁱ with a sign (ADR 0098, 0099) |

An operation f at rows r̄ → r is realized by **a term over the components**: for each component of the result, an expression in
the components of the arguments and the host's operations on them. A conversion r → r′ is one too. That is ι : Σ_L → T(Σ_H)
(ADR 0089) extended from one-component carriers to products: the realization of `+` at E on Go is
(h, l) = (a_h + b_h + c, l) where (l, c) = `bits.Add64`(a_l, b_l, 0), two components of a term.

## 2. Where each row's ι is today

- **S, and U where it is one word**: the host's operations, or named primitives the target declares (`u64+` is `(a + b)` on
  `uint64` in `targets/go/u64.oro`), applied by the words' rewrite (`ir/words.go`, 753 lines): already data, one component.
- **ℤ as fixed limbs and as K(ℕ\*)**: **already the algebra's form**: theories written in the language over the word's operations
  (`emit/bignum.oro`, 509 lines; `emit/natnum.oro`, 1,477), checked once and instantiated per program (ADR 0035, 0101); the passes
  that apply them (`ir/limbs.go`, 1,216 lines) expand a value into its table and each operation into a call of its instance.
- **ℤ as the host's integer**: named primitives (`big+`), one component.
- **E**: **code in each printer** (`ir/golang/double.go` 451 lines, `ir/java/double.go` 416, LLVM's i128 one component), each
  operation written out per host as Go or Java text, after the selection marks it (`ir/double.go`, 725 lines).
- **U as JavaScript's pair**: **a pass of its own** (`ir/pairs.go`, 1,228 lines), each operation rewritten into the digits'
  operations by Go code.

So two of the rows are terms in the language and the others are Go code: in a printer, or in a pass that writes the terms out by
hand.

## 3. What follows

Each several-component carrier's operations are terms in the language, as K(ℕ\*)'s are: the double word over the word's operations
and the host's carries and high products (Go's `bits.Add64` and `bits.Mul64`, the JVM's `Math.multiplyHigh`, declared as the host
operations they are), the pair over the 32-bit digits. One expansion, shared by every several-component carrier: a value becomes
its components, an operation the call of its term's instance (a block, step 3's), a conversion likewise. Then:

- the printers' double-word code goes, each host's E a theory in its target's files;
- `ir/pairs.go`'s rewriting goes, the pair a theory in `targets/js`;
- `ir/limbs.go`'s expansion and the new one are one;
- what is left of the passes is ρ (the one choice, `ir/rho.go`'s system) and ι (the expansion and the terms' instances).

**The algebra's check** on each term is the one K(ℕ\*)'s has: the term is a program, decided once under its parameters' sets
(ADR 0035), and its agreement with ℤ's operation is the IR interpreter's property test (`ir/realize_test.go`'s, over ℤ).

### 3.1 One theory of E, and one host operation

E's operations need one thing the unsigned word U does not have: **the high half of a product**, mulhu(a, b) = ⌊a·b / 2⁶⁴⌋.
Everything else is U's: the ring operations mod 2⁶⁴ are U's own (ADR 0082's fusion), a carry is a comparison,
c = [(a + b) mod 2⁶⁴ < a], a borrow likewise, a shift crosses digits by U's shifts, and a comparison is lexicographic on the digits.
So **E is one theory written once in the language over U**, for every target with a 64-bit word, and each target realizes one
operation: mulhu, Go's `bits.Mul64`'s high result, the JVM's `Math.multiplyHigh` corrected by the operands' signs (Warren §8-3),
LLVM's i128 product shifted (or LLVM keeps E as its own one-component i128). The 2-by-1 division a quotient by a constant uses is
a second: Go's `bits.Div64`, Knuth's on the JVM, LLVM's `udiv i128`. That is ι at its smallest: the target states two operations
it has, and everything E does is a program over them, checked once (ADR 0035). And K(ℕ\*), whose digit steps are E's
intermediates, then rests on the same two operations.

**How the theory names mulhu: it needs no name.** K(ℕ\*)'s theory (`natnum.oro`) uses only the language's operations, its steps
falling into E by their facts. So does this one: mulhu(a, b) is `(a * b) >> 64` of two naturals of U, a product in E read back by
a shift, which every printer realizes already (Go's `bits.Mul64`, the JVM's `Math.multiplyHigh` corrected, LLVM's i128). The theory
of E is then written in the language alone, and each printer keeps one kernel of E: a product of two words and its halves. No
compiler name is added, and no target declares anything new. (A first draft proposed a name, `u64*hi`; the algebra makes it
unnecessary.)

**A first probe** ([iota/e-theory-probe.oro](iota/e-theory-probe.oro), 2026-12-02): `add`, `sub` and `mul` of E written over
two digits of U in the language alone, the carry a comparison and the product's high half `(a * b) >> 64`, proven by the decision
and right on 15 checks against ℤ (five pairs of values, both readings' extremes among them) on windows. On Go and the JVM the probe
is refused by its harness, not by the theory: its expected digits, literals past `int64`, reach a definition's parameter as closed
terms held in ℤ there, and a value of U compared with one needs U₆₄ ↪ ℤ (a literal of U in an ordinary comparison compiles on every
target). The theory's text is every target's; the harness owes a form with no such literal.

**Built** (2026-12-02): stage A, the theory (`emit/double.oro`: `add`, `sub`, `mul`, `neg`, `ltu`, `lts`, `eq`), each instance
decided on Go, the JVM and windows and run over ℤ against ℤ/2^128 (`TestTheDoubleWordsTheoryIsTheIntegers`, `PlantDoubleNoCarry`).
Stage B, the expansion on Go (`ir/expanddouble.go`): a function whose every use of E is a sum, a difference, a negation, a
product, an order or a ring operation read back into the word, and whose joins of E are loops', has E's values as digits and
its operations as the theory's instances inlined; any other function is left whole to the printer. In the corpus it takes
`double-word`'s `cmp`, and the theory's order first lost 1.55× to the printer's (`if ah == bh … else …`, a branch); written as the
printer writes it, `a < b || a == b && c < d`, it runs at the printer's speed (1.7 ns against 1.6–2.4). `PlantDoubleDigitsSwapped`,
`TestTheDoubleWordIsItsTheoryOnGo`. Stage C's first piece, built: a quotient and a remainder of a natural of E by a constant 2^k, the theory's `shrq~k` and `remp~k`
(k each instance's constant, so every shift fuses), `ascription-double` (and the book's `down.oro`) on Go by them, 1.65 ns against
the printer's 1.64. Then a signed quotient and remainder by 2^k (`shrs~k`, `rems~k`: a negative dividend raised by −[h ≥ 2⁶³] & (2^k − 1),
ℤ's & being 2-adic, no branch), the midpoint and `three_quarters` on Go by them; and the kernel restated ([iota](../gauntlet/results/iota-2026-12-02.md)):
a sum, a difference or a product of two digits is named once and read back as its two digits, `s >> 64` and `s & (2⁶⁴ − 1)`, so
Go's printer gives both by one `bits.Add64`, `Sub64` or `Mul64`, where the carry was a comparison and the product written twice
(three_quarters 1.68 → 1.37 ns, the printer's 1.38). Stage B's "at the printer's speed" compared an export Go inlined with one it
did not: Go's inliner reads source (a budget of 80), and the expansion's one variable per value passes it, so none of
`double-word`'s seven exports is inlined where five were; at a Go caller `overflows` is 2.6 ns against 1.9 with the same
instructions. The cure is the Go printer's, not the theory's: a value read once printed at its read. Items (1) and (2) below
built ([divisor](../gauntlet/results/divisor-2026-12-02.md)): a quotient and a remainder by a constant no power of two, the
2-by-1 division `divq~d` and `remq~d` over the digits composed as `(h << 64) | l` (the read-backs' inverse, a renaming; written
`h * b + l` it lost 1.24×), a signed dividend by its magnitude, `abs` = (x ⊕ s) − s, and `sgn` or `mods`; the magnitude's high
digit ascribed ⌊max(−lo, hi) / 2⁶⁴⌋ from its value's fact, a remainder past it by Horner's rule; q7 even, m7 0.88×. Items (3)
to (5) built ([etables](../gauntlet/results/etables-2026-12-02.md)): a table of E its stride of U, a shift and a mask of E read
back into a word, a digit read signed by `sread` = u − ⌊u / 2⁶³⌋·B; table-double 0.57×, and every function of the corpus holding
E the theory's on Go. The JVM by the same theory measured and not taken ([iotajvm](../gauntlet/results/iotajvm-2026-12-02.md)):
1.13–1.36× slower but mid and overflows, the signed order of digits flipped there and flipped back by `compareUnsigned`, σ kept in E
where it should be read back. σ restated as the centered residue ((u + 2⁶³) mod B) − 2⁶³, its box S, and `lts` as S's
order pulled back along it ([residue](../gauntlet/results/residue-2026-12-02.md)), which found the words pass refusing a correct
program (an operand changed by r, decided again over ℤ); the JVM's loss its printer's U operations, not the order. Then, stage C, in the order the corpus needs it (on Go five files use E: `Div64` ten times in four, `Mul64`, the
kernel, ten in five): (1) **the digits carry their value's facts**: a natural x ∈ [lo, hi] split into (h, l) has
h ∈ [⌊lo / 2⁶⁴⌋, ⌊hi / 2⁶⁴⌋], a proven fact, written as an ascription, without which no precondition on a digit is decidable at
its site; (2) **a quotient and a remainder by a positive constant**: `divu(h, l, d) where h < d` is `(h * b + l) / d`, the
2-by-1 division, E's kernel, its quotient in U by the where (h < d is |x| < d·2⁶⁴, the quotient in a word); a signed reading by
its magnitude, the sign put back by truncation; (3) shifts by a constant across the digits; (4) a mask; (5) a table of E, two
digits a position; then the printer's code for E but its kernel deleted, and the JVM by the same theory.

## 4. What it costs and what is judged

The emitted text changes on Go, the JVM and JavaScript wherever E or the pair is used (the corpus' double-word cases, JavaScript's
U), so each move is judged as ADR 0207 judges the rewrite: the same answers (the differential, whose double-word and pair cases
exist), no proof lost, and **the run time measured against the old printers' code** (the gauntlet has no double-word case: the
differential's `double-word`, `ascription-double` and the pair's cases, timed). A term that loses to the hand-written printer code
is the measurement asking for a host operation, not for the printer code back.

## 5. The order

1. **E as one theory in the language** (§3.1): its operations over the two digits, mulhu as `(a * b) >> 64` and the 2-by-1
   division as E's own read-backs, the printers' kernel; checked once on each target (ADR 0035), and over ℤ by the IR's
   interpreter; then the expansion for a two-component carrier on Go, the differential's double-word cases the judge, their time
   measured against the printer's code.
2. The JVM by the same theory; LLVM keeps i128, one component.
3. The pair on JavaScript, `ir/pairs.go`'s rewriting replaced by its theory.
4. The limbs' expansion and the new one made one.
5. Each pass's remainder deleted in the step that replaces it.

Stop where a term cannot say what the printer's code does (a host's carry flag no operation exposes, say), and name it.
