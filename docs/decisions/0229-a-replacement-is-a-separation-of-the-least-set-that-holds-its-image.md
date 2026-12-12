# 0229. A replacement is a separation of the least set that holds its image; builds 0061 item 2

Date: 2026-12-12
Status: Accepted (the plan of 2026-12-12, its item 2; the notation ADR 0061's)

## Context

ADR 0061 item 2 decided `set { e : x ∈ S, … }`, the values of e as its binders range over their sets, and it was refused as not built. A set by its
elements' formula is how a program's own sets are said: the multiples of five a till can pay, the whole cents, the squares, and how the
library's grids are defined, D(k, R) = {m ÷ 10ᵏ : m ∈ 10ᵏ·R} (numbers.md §2).

## Decision

1. **{e : x̄ ∈ S̄} = {y ∈ B : ∃ x̄ ∈ S̄ : y = e}**, B any set that holds e's values. A replacement is a separation, and goes where one goes: a header, a
   binder, a former (ADR 0228). Nothing of its own reaches the evaluator.
2. **B is the least set the reader can name that holds the image**, since B is all a representation is chosen from:

   | e, over binders of integer ranges | the set |
   |---|---|
   | ±x + c | the range itself, with no formula left |
   | a·x + c, a and c integers | the range between its ends, and `(y - c) % a == 0` |
   | (±x + c·d) ÷ d | the grid fixed(d, …) (numbers.md §2), its ends bounds where they are no integers |
   | any other formula of `+ - * / % mod ^` and `if` | the hull of its values by intervals, or ℤ, and the ∃ |

   The second row has no ∃, so it is decided by one remainder and may be tested.
3. **A binder's set may itself be a separation or a replacement**, {3·e : e ∈ Even}: its formula joins the ∃'s.
4. **A quantifier's set is a set position**: `∀ e ∈ Even : φ` unfolds a named set, relativized where it is a separation, ∀ x ∈ {x ∈ B : ψ} : φ being
   ∀ x ∈ B : ψ ⇒ φ, and ∃ with ∧. It read a program's set as a name nothing had bound.
5. **Membership in a separation is a test where its formula runs**, `n ∈ set { 3 * k : k ∈ 0..33 }`: χ_B(n) ∧ φ(n). A quantifier is never run.
6. **An ∃ over a product of its variable is tried at the operands its subject is computed from** (`ir/prove.go`, witnesses): n·n is a square by n. φ(w)
   implies the ∃, so the attempt adds nothing false. No other non-linear reasoning is claimed.
7. **A binder claims the set its definition is given**: in `fn at(t, E) { i ∈ E = e; … }`, E is a static value (ADR 0213), and the claim is of the set it is at
   each application (set-aside-2026-12-12 §3).

## Why not

- **An enumeration of the image**: finite and decidable for small S, and the wrong object for 0..20000, with nothing to prove from.
- **A former of the evaluator's**, `image(x̄ ∈ S̄; e)` as abstract.md §7 lists it: two descriptions of one set, each reader asked twice.
- **Deciding non-linear integer arithmetic**: undecidable (Matiyasevich 1970). `k * k <= 81` does not give `k <= 9` here, and the refusal says the claim.
- **The binder's set a table's elements**, `set { f(x) : x ∈ t }`: elems(t) is an arrow's set (ADR 0175); no program asks.

## Consequences

- D(k, lo..hi) and its definition are one type, checked (`TestTheDecimalsAreTheirDefinition`). **F64's definition is still the compiler's**: {m·2^(e−p+1) : m, e} has its
  variable in an exponent, which no procedure here decides, so the grid's algebra stays in `core/grid.go` beside its test.
- **Refused, saying what to write**: a formula whose values are no integers and no grid (a pair, a text, x · 0.15).
- **Surface**: no new notation; what ADR 0061 wrote is accepted.
