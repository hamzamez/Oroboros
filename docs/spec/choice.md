# Choice: Booleans, `if` and `case`

Status: built. `Bool` and `if` by [ADR 0017](../decisions/0017-booleans-are-in-the-language.md), `case`'s patterns by
[ADR 0162](../decisions/0162-a-pattern-is-a-subset-and-the-arms-a-partition.md). Written 2026-12-12 from those decisions and from the
compiler; it takes the place of [booleans.md](booleans.md) and [match.md](match.md), which are the records of how the forms were chosen. A
block marked `oro` is read, and one with an entry point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
export fn grade(score ∈ 0..100) (Int) {
    case {
        score >= 90 -> 4
        score >= 80 -> 3
        score >= 70 -> 2
        else        -> 0
    }
}
```

---

## 1. `Bool` is 1 + 1

`Bool`, the core's `bool`, is the set {`true`, `false`}, and `if c { a } else { b }` is its eliminator: a if c is `true`, b if it is `false`. That is the
whole of it. The connectives are terms over `if`, so none is an operation a target must have and each evaluates its right side only where
its left leaves the answer open:

```
p && q  =  if p { q } else { false }
p || q  =  if p { true } else { q }
!p      =  if p { false } else { true }
```

so the laws of the Boolean algebra hold of them as of any conditional, and a read may be guarded by its own test:

```oro
export fn big_at(t ∈ Array(0..9), i ∈ 0..100) (Bool) { i < len(t) && t[i] > 3 }
```

`x ∈ S` is a truth value too, where S is a set of integers: membership as a test, `48 <= c && c <= 57` for `c ∈ 48..57`
([ADR 0061](../decisions/0061-separation-and-replacement-by-the-binders-place.md)).

`a == b` is a truth value at every sort whose equality is decidable, the sort's diagonal
([ADR 0186](../decisions/0186-equality-is-the-diagonal.md)), the core's `=`, and `a != b` is `!(a == b)`.

**An `if` is an expression with two arms.** One with no `else` has the unit `()` for its other arm, a statement's value, so it stands where
a statement does. Its arms are of one sort, which is its own. **What is tested is a `Bool`**: an integer or a string chooses nothing.

## 2. The guarded choice

`case { c₁ -> e₁ … else -> eₙ }` tests its guards in order and takes the first that holds: `if c₁ { e₁ } else { if c₂ … }`, and costs
nothing beside it. `else` is last, and is required, since no guard says the others cover everything.

## 3. A case on a value

`case e { p₁ -> e₁ … pₙ -> eₙ }` takes the first arm whose pattern matches. **A pattern is a subset of the set of what is tested**, and its
names are bound in its arm:

| pattern | the values it matches |
|---|---|
| `_` | every one |
| a name, `x` | every one, bound to `x` |
| an integer, `true`, `false`, a string | that one |
| `x ∈ S`, `_ ∈ S` | those of S, a set of integers |
| a tag, `'some(p)`, `'none` | a variant's with that tag, its payload matching `p` |
| a tuple, `(p, q)` | a product's, each component matching |
| any of them with a guard, `p if c` | those of p where c holds, which may read p's names |

```oro
set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point

fn area(s ∈ Shape) (Int) {
    case s {
        'circle(r) -> 3 * r * r
        'square(a) -> a * a
        'point     -> 0
    }
}

export fn pick(n ∈ 0..100) (Int) { area(if n > 50 { 'circle(n) } else { 'point }) }
```

```oro
export fn digit(c ∈ 0..255) (Int) {
    case c {
        d ∈ 48..57 -> d - 48
        45         -> -1
        _          -> -2
    }
}

export fn verb(s ∈ String, n ∈ 0..9) (Int) {
    case (s, n) {
        ("get", 0) -> 1
        ("get", _) -> 2
        (_, k)     -> k
    }
}
```

In an arm, a name that is not a tag binds: a tag is written with its quote, so no constructor can be taken for a name, nor a misspelt one
for `_` (ADR 0059).

## 4. The arms are a partition

Arm i receives Dᵢ = Pᵢ ∖ (P₁ ∪ … ∪ Pᵢ₋₁), what its pattern matches and no earlier one does. Two things follow, both decided while
compiling.

**An arm that receives nothing is refused.** Dᵢ = ∅ says the arm can never be chosen, whatever the case is given.

**The last arm has no test**, so it must hold of everything the others leave, Dₙ ⊆ Pₙ. Where the patterns settle it, they do: a tag left out
is named. Where it depends on what is tested, it is an obligation at that arm, proven from what is known there:

```oro
export fn third(a ∈ 0..2) (Int) {
    case a {
        0 -> 10
        1 -> 20
        2 -> 30
    }
}
```

is complete because `a ∈ 0..2`, and with `a ∈ 0..3` it is refused.

Both are Maranget's usefulness of a row of patterns (*Warnings for pattern matching*, 2007), exact on tags at any depth, on tuples, and on
integers and strings, whose patterns cut ℤ or Σ* into finitely many pieces. No finite set of strings covers Σ*, so a case on a string ends
in `_`, a name or `else`.

## 5. What an arm knows

A condition is known in its arms: c is true throughout `a` and false throughout `b`, so what it says is a fact there (`t[i]` above is in
range because `i < len(t)`), and a choice on c again inside an arm is decided. The same holds of a pattern: past `'circle(r)` the tag is
known, and past `48..57` the value is.

So a variant chosen by a run-time test and taken apart at once keeps no tag, and `pick` above is one branch on every target:

```go
	if (v0 > 50) {
		return ((3 * v0) * v0)
	}
	return 0
```

## 6. A choice in a tail is a tail

Where a loop's arm ends, each arm of an `if` or a `case` may end in `again` ([iteration.md §2](iteration.md),
[ADR 0202](../decisions/0202-a-choice-in-a-tail-is-a-tail-when-its-arms-are.md)).

## 7. A choice that writes is a join point

A conditional whose arms write state, or make a product, is one branch whose results are variables the arms assign, what follows it once
([ADR 0198](../decisions/0198-a-conditional-that-writes-is-a-join-point.md)). What is known after it is what both arms know.

## 8. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `if a { 1 } else { 0 }`, `a ∈ 0..9` | *"in a condition: a is 0..9, but Bool is required here"* |
| `if a > 1 { 1 } else { "a" }` | *"the branches of a conditional are Int and String"* |
| `x = if a > 1 { 1 }` | *"one arm of a choice gives the unit () and another an integer literal"* |
| `t[i] > 3 && i < len(t)` | *"t[i] is an indexing, and i < len(t) does not follow"*: the guard goes first |
| `case { a > 5 -> 1; a <= 5 -> 2 }` | *"the last arm of case must be `else`, and only the last, so that the choice has a value whatever its guards are"* |
| `case a { 0 -> 10; 1 -> 20; 2 -> 30 }`, `a ∈ 0..3` | *"a case is not proven exhaustive: what its other arms leave is not inside its last arm: a = 2 does not follow"* |
| `case s { 'circle(r) -> r; 'square(a) -> a }` | *"case on Shape is not exhaustive: point is unmatched. Add it a clause, or an `else`"* |
| `case s { 'circle(r) -> r; 'square(a) -> a }`, `s ∈ Shape ∖ 'point` | **accepted**: that the arms cover the value is a claim, of constructors as of integers, and its set proves it. So does `if s != 'point { … }`. A constructor the value may be of is refused in the function, whoever calls it |
| `case a { 1 -> 1; 1 -> 2; _ -> 3 }` | *"the arm 1 can never be chosen: every value it matches is taken by the arms above it"* |
| `case b { true -> 1; false -> 2; _ -> 3 }` | the same, of `_` |
| `case s { "a" -> 1; "b" -> 2 }` | *"a case is not proven exhaustive … s = "b" does not follow"* |
| `case s { "a" -> 1; 3 -> 2; _ -> 0 }` | *"Δ_S is a relation on one sort S, and these are a String and an integer, which no value is both of"* |
| `case x { 1.5 -> 1; _ -> 2 }` | *"1.5 is no literal pattern: a literal pattern is an integer, a Boolean or a string, whose equality is one of values"* |
| `'pt`, where no variant has it | *"'pt is not a constructor of any variant type in scope"* |
| `case a { }` | *"a `case` has at least one arm, `PATTERN -> VALUE`: with none it has no value"* |
| `case a { n -> n }` | **accepted**: one arm, which holds of everything, is `{ n = a; n }` |

## 9. Deliberately not specified

- **A ternary operator, and a choice with no braces.** `if` is already an expression.
- **Fall-through.** An arm's value is its own.
- **A pattern that is a value in scope.** A name in a pattern binds; to compare with one, a guard, `x if x == limit`.
- **A trap where no arm matches.** A case is complete or it is refused.
