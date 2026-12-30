# Claims: sets, `where`, `ensure`, `invariant` and `assert`

Status: built. Decided by [ADR 0028](../decisions/0028-a-definitions-contract-is-checked-at-its-calls.md),
[0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md),
[0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md),
[0197](../decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md) and
[0204](../decisions/0204-a-line-owes-what-it-says-where-it-says-it.md). Written 2026-12-12 from those and from the compiler; it takes the
place of [postconditions.md](postconditions.md) and [refinements.md](refinements.md), the records of the layer that first decided claims. A
block marked `oro` is read, and one with an entry point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
export fn max(t ∈ Array(Int)) (r ∈ Int)
    where len(t) > 0
    ensure (∀ k ∈ 0..len(t)-1 : t[k] <= r) && (∃ k ∈ 0..len(t)-1 : t[k] == r)
{
    loop i = 1, m = t[0]
        invariant 1 <= i && i <= len(t) && (∀ k ∈ 0..i-1 : t[k] <= m) && (∃ k ∈ 0..i-1 : t[k] == m)
    {
        i >= len(t) -> m
        t[i] > m    -> again(i + 1, t[i])
        else        -> again(i + 1, m)
    }
}
```

says what a greatest element is, no other exceeds it and it is one of them, and the compiler has proven it.

---

## 1. What a claim is

A claim is a formula the program states about its own values. It is **decided while compiling**: proven, or the program is refused. It
never runs (but under `-checked`, §4), chooses no representation (ADR 0150), and leaves nothing in what is emitted.

| written | claims |
|---|---|
| `x ∈ S`, a parameter's | what a caller gives is in S |
| `where φ` | φ of the parameters, at every call |
| `(r ∈ S)`, a result's | what the body makes is in S |
| `ensure ψ` | ψ of the parameters and the result |
| `x ∈ S = e`, a binding's | e is in S |
| `invariant I`, a loop's | I at every round |
| `assert φ` | φ here, before a jump too (ADR 0236) |

A set is a claim whatever it is of: an integer's range, a table's elements, `Array(0..255)`, a map's values, a function's domain and
codomain ([ADR 0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md)). `Int` claims
nothing: it is every integer.

## 2. The contract, and who owes it

A definition f with parameters x̄, precondition P (its sets and `where`) and postcondition Q (its result's set and `ensure`) states

> **C(f) = ∀ x̄ : P(x̄) ⇒ Q(x̄, f(x̄))**

and whichever side of a boundary the compiler sees is the side that owes:

| of | P | Q |
|---|---|---|
| an **exported** definition | **assumed**: its caller is outside the program | **owed** by its body |
| a definition **of the program** | **owed** at every call, and assumed in its body | **owed** by its body, called or not |
| a **host's** declaration | **owed** at every call | **believed** once P is proven: the host's own promise, its evidence kept with the declaration |

So a claim is owed where it can be seen, and nothing is assumed that is not owed somewhere or the host's to keep. An exported
definition's parameters each state a set, since nothing else says what it is given
([ADR 0206](../decisions/0206-an-entry-point-states-its-sets.md)).

```oro
fn half(n ∈ 0..99) (r ∈ 0..49) where n % 2 == 0 ensure 2 * r == n { n / 2 }

export fn same(a ∈ 0..9) (Int) {
    assert 2 * half(2 * a) == 2 * a
    half(2 * a)
}
```

## 3. Formulas

A formula is the computation's own terms, its comparisons, `&&`, `||` and `!`, and beside them

```
φ ⇒ ψ     φ ⇔ ψ     ∀ x ∈ S : φ     ∃ x ∈ S : φ
```

Every quantifier is over a set. In a formula `t[k]` is t's value at k, `f(x̄)` a pure function's, and an `ensure` may name a lent buffer
after the call, `b'` ([callbacks.md](callbacks.md), ADR 0140).

**What decides them** is the compiler's own ([ADR 0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md): no solver beside
it). Linear arithmetic over ℤ, with division by a constant, is decided completely: the Omega test (Pugh 1991), quantifiers by Cooper's
elimination. Over it:

- a table's reads are equal at equal indices, and a ∀ over an index is tried at the indices there are: those read, and the ends of its own
  set (the array property fragment, Bradley, Manna and Sipma 2006);
- a pure function is a symbol, equal at equal arguments, and what its header says of it is tried at the arguments there are;
- what a loop keeps is found where it can be, differences and bounds of its variables and the lengths they are read against, and stated
  where it cannot, by `invariant`;
- a product of two unknowns is a term of its own, bounded by their intervals and by what a guard says of a factor; two that share a factor
  are compared by the other, for c ≥ 0, a ≤ b gives c·a ≤ c·b; and a quotient is at least t exactly where t times its divisor is at most its
  dividend ([shrink](../../gauntlet/results/shrink-2026-12-20.md)).

So a claim may be true and not proven. The refusal says it **does not follow**, and what is known of the names in it.

## 4. Where a claim is decided

**A line owes what it says, where it says it, read or not**: `x = a / 0` is refused though nothing reads `x`, and a definition nobody
calls has its claims decided. A claim on an instance of a generic definition is decided at each.

An operation's own domain is a claim the language makes for the program: an index inside its table, a divisor not 0, an arithmetic result
inside the word where it must enter one ([integers.md](integers.md)).

**Under `-checked` every claim is proven, run or refused** ([ADR 0232](../decisions/0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md)). One that is not proven, the
program's or the language's, is computed where it is stated if it can be, and the program stops there where it is false, saying it. After it the claim is a fact, so what
follows from it is proven. It can be computed where each quantifier is over `lo..hi` with both ends said, or a table's elements, and it speaks of no function of the logic.

| under `-checked` | |
|---|---|
| `assert ∀ i ∈ 0..len(t) - 1 : t[i] <= 8`, not proven | a loop over t, which stops the program at a 9 |
| the same, proven | nothing |
| `t[n]`, n not proven inside t | n compared with t's length |
| `assert 1 == 2` | refused, as without |
| `∀ k ∈ Int : …`, not proven | refused: *"it is of every integer, or of a set without end"* |
| a claim of a function of the logic, not proven | refused: *"it speaks of sum, a function of the logic"* |

**`-draft` is for a program still being written** ([ADR 0321](../decisions/0321-a-draft-runs-what-is-not-quickly-proven.md)). Where every claim is proven it is the program, the same code. Where one is not, it is `-checked`, and a claim that cannot
be run does not refuse it: it is **said to be not checked, and nothing takes it as known**.

| under `-draft`, not proven and not to be run | |
|---|---|
| an `assert`, a definition's result or `ensure` | said, and no fact |
| a call's `where` | said; what the definition's body claims is asked at this call, and proven, run or left here |
| a part of a loop's `invariant` | said; the loop does without that part, and what rested on it is asked where it stands |
| a theorem, or a theorem's `where` where it is used | said; the theorem says nothing there |
| a host's `where`, a message's set, a function given to another | refused |
| what is seen to be false | refused |

So a wrong program stops, as under `-checked`: an index that an unproven condition would have kept inside its table is compared with the table's length. `oro run` says what a draft owes before the program's own output.

## 5. Two lemmas the rules rest on

**An assumption needs its precondition.** If P(ā) is not proven, Q(ā, y) may not be assumed. C(f) is an implication, and from an unknown
antecedent nothing follows: with f the identity, P the claim x > 0 and Q the claim r > 0, assuming Q at f(−5) puts a false fact in the
context, from which everything follows. So a call's P is decided first, and a refusal ends the program before Q is used.

**What a call made is known of the value, not of the call's text.** Two calls of an impure function with one argument are two values. What
its `ensure` says is said of the name each result is given. A pure function's two are one value, so it is said of the term.

## 6. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `fn clamp(n ∈ 0..999) (r ∈ 0..50) { if n > 100 { 100 } else { n } }` | *"clamp, line 1: the body does not establish 0 <= result && result <= 50; its result is [0, 100]"* |
| `fn bad(x ∈ 0..100) (0..5) { x + 10 }`, called by nothing | the same: it is decided at the definition |
| `f(a)`, where f has `where n % 2 == 0` and a is any of 0..99 | *"f requires n % 2 == 0, which does not follow here"*, and *"known: 0 <= a, a <= 99"* |
| `f(100)`, where f takes `n ∈ 0..99` | *"f's parameter n is declared in 0..99, and a call passes 100"* |
| `ensure r > a`, of a body `a` | *"the body does not establish its `ensure`, r > a"* |
| `assert a < 9`, where `a ∈ 0..9` | *"an `assert` does not follow at its point: a < 9"* |
| `x ∈ 0..5 = a`, where `a ∈ 0..9` | *"the claim x ∈ 0..5 is not proven"* |
| `a / (a - 3)`, where `a ∈ 0..9` | *"`/` requires a - 3 != 0, which does not follow here"* |
| `app(fn(x) { x * 20 }, a)`, where app takes `f ∈ fn(x ∈ 0..9) (0..99)` | *"app's `where` is false at a call: app requires f(5) <= 99, which is false"*: a witness |
| `a ∈ 5..1` | *"the set 5..1 is empty: no integer is at least 5 and at most 1 … Write the smaller end first"* |
| `a ∈ Intt` | *"its header's parameter a names Intt, which is no set"* |
| an exported definition's parameter with no set | *"a compiled entry point is called from outside the program, which cannot see what is asked of it"* |
| `∃ k ∈ 0..len(t)-1 : t[k] == t[k]` of any table | refused: an empty table has no element |

## 7. Induction: a function that calls itself, and a proof that does

A fact about every length is shown by induction, and it takes two definitions, each `fn`
([ADR 0268](../decisions/0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md), [ADR 0230](../decisions/0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md)).

```oro
fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

fn bounded(t ∈ Array(0..100), n ∈ Nat) () where n <= len(t) ensure sum(t, n) <= 100 * n {
    if n > 0 { assert bounded(t, n - 1) }
}

export fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == sum(t, len(t)) && r <= 100000 {
    loop i = 0, s = 0 invariant i <= len(t) && s == sum(t, i) {
        i >= len(t) -> { assert bounded(t, i); s }
        else -> again(i + 1, s + t[i])
    }
}
```

- **A definition that calls itself is a function of claims**, defined by its equation and never run, since what runs repeats by a loop (ADR 0014). It has no `where` and no `ensure`: what is true of it is a proof's to say. Its values are integers, truths or texts, in the set its header says, which its body is held to (ADR 0320): of a text nothing is known but whether it is another. (D marks such
  definitions for the loader, `(logic spec sum)`.)
- **One that answers `()` and has an `ensure`, over steps alone, is a theorem with its proof**, each parameter's set stated: its premise, its conclusion, and its steps. Its call `L(ā)`, or `assert L(ā)`, owes the premise at ā and gives the conclusion. Where a step does something it is no proof, and is run where it is called.
- **It may take a pure function, or a record of them** ([ADR 0299](../decisions/0299-a-function-of-the-logic-may-take-a-function.md)), and a theorem may: `total(m, t, n)`, m a monoid, is one equation for each m it is given. What it hands to itself is the one it was given, and a function that holds a value
  of the running program is refused.
- **Its values are integers, or truths**: `fn sorted(t ∈ Array(Int), n ∈ Nat) (Bool) { if n <= 1 { true } else { sorted(t, n - 1) && t[n - 2] <= t[n - 1] } }`, claimed by its name, `assert sorted(t, 3)`. A mention of itself in a condition stands where
  what is written before it holds. A truth is no number: `sorted(t, 3) + 1` is refused.
- **A set of integers may be said of its values** ([ADR 0320](../decisions/0320-a-function-of-the-logic-says-the-set-of-its-values.md)): `(Nat)`, `(0..n)`, `(S)`. It is proven once, by the same induction, and known of each application whose
  arguments are in their sets, the functions among them keeping to theirs.
- **Each mention of itself is at a smaller argument**, one integer parameter with a least value falling, or it is refused.
- **The conclusion is owed at the end of each case**: a proof's last step may be a choice, and what an arm shows is known there. The choice may be by a claim, `if left(n, k) == 0 { … } else { … }`, since a proof
  is never run ([ADR 0237](../decisions/0237-a-specs-equation-is-of-its-sets-and-a-proof-may-be-by-cases.md)).
- **A theorem may be used at such a function's value**, `assert times(k, many(n, k))`.
- **It may be applied to a rule**: with `h = array { a[i] % 10 : i ∈ 0..n - 1 }`, `sum(h, i)` is of the table h is, and no table is made. One over a name the claim quantifies is refused.
- **Its equation is of its parameters' sets**. Past them its value is some integer nothing is known of: with `many(n ∈ Nat, k ∈ 1..)`, `many(n, 0) == many(n, 0)` follows and no more does.

- **One that reads its table below its count has a frame** ([ADR 0233](../decisions/0233-a-spec-has-a-frame-and-a-sort-promises-its-elements.md)): where each read in its equation is `t[n - c]`, c > 0, and t goes on
  to the function itself at n or below, a store `b[k] := v` with `n <= k` leaves `sum(b, n)` as it was. It is read off the equation, so a loop that fills a table can say what
  the part it has filled adds up to, or how often it holds each x.

| written | the compiler's answer |
|---|---|
| `fn b(…) () … { if n > 0 { b(t, n) } }` | *"no parameter of it falls at every mention"* |
| `b(t, n + 1)` in b | *"b uses itself where n does not fall: n + 1 < n is false, so this is no induction"* |
| `fn bad(n ∈ Nat) (Int) { bad(n - 1) + 1 }` | *"its equation may define nothing"*: it has no base |
| `sum(t, 3)` in a computation | *"sum calls itself, so it is a function of the logic: it is never run"* |
| a choice by a claim, or a theorem at such a value, in a proof's loop | *"the claim is another at each round, and a proof by cases is of one"* |
| `x = L(n) + 1`, L a proof | refused: it answers nothing |
| a proof with a loop that may not end | *"a loop in a proof is not proven to end, and a proof is never run"* |
| a step that has an effect, `abandon` included | no proof: it runs where it is called |
| a theorem that is false, used or not | *"the body does not establish its `ensure`"* |

## 8. A function in a claim, and a table's elements

([ADR 0231](../decisions/0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md)).

```oro
use order

export fn same(a ∈ Array(0..255), b ∈ Array(0..255)) (Int) {
    assert order.compare(a, b) == -order.compare(b, a)
    order.compare(a, b)
}
```

- **A claim may call a definition**, with a loop or without. What it has of the call is what the definition's header says, so a fact the header leaves out does not follow.
  The call is never run for it: nothing of a claim is printed. So each loop it would run is proven to end, or the claim is refused: what a function says of its result is
  so only where it has one.
- **`elems(t)`** is the set of t's elements. `∀ u ∈ elems(t) : φ`, `x ∈ elems(t)`, and a function's parameter, `c ∈ fn(u ∈ elems(t), v ∈ elems(t)) (Int) pure`.
- **`sort.by(t, c)` is t in another order**: its result is as long as t, in c's order, each of its elements one of t's, and each x in it as often as in t,
  `∀ x ∈ Int : sort.count(r, len(r), x) == sort.count(t, len(t), x)` (ADR 0233). `sort.alike(a, b, n)` says that two tables alike below n hold each x as often there.
- **A definition that takes a function, or states a loop's invariant under an `ensure`, is proven once**, of every argument its header admits. A call owes the
  header's premises, and what the function it gives owes.

| written | the compiler's answer |
|---|---|
| `sort.by(t, fn(u, v) { u - v + 1 })` | *"sort.by requires ∀ u ∈ elems(t) : ∀ v ∈ elems(t) : c(u, v) == 0 - c(v, u), which does not follow here"* |
| `sort.by(t, fn(u, v) { if u > 99 { 7 } else { u - v } })`, t in 0..99 | accepted: it orders t's elements |
| `c(5000, 1)` in a definition whose c takes elements of t | *"takes elements of a table, and argument 1 of it here is not proven one"* |
| `fn(u ∈ Digitz) (Int)`, Digitz nothing | *"names Digitz, which is no set"* |
| `x = elems(t)` | *"in a computation a set has no representation"* |
| a claim that calls a function whose loop may not end | *"a claim calls a function with a loop that is not proven to end"* |

## 9. Deliberately not specified, or not built

- **A claim checked at run time without being asked for**: a program that may stop is built with `-checked` (ADR 0019, ADR 0232).
- **A spec of truth values** (ADR 0230).
- **Axioms of the program's.** A host's `ensure` is believed, with its evidence; nothing else is.
