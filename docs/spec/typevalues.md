# Sets as static values

Status: built ([typevalues-2026-10-13](../../gauntlet/results/typevalues-2026-10-13.md)), but for what §10 names. Decided by
[ADR 0063](../decisions/0063-a-type-is-a-static-value-and-instantiation-is-application.md),
[0073](../decisions/0073-a-sets-name-denotes-a-set.md) and
[0213](../decisions/0213-a-range-is-a-static-set-and-erased-or-refused.md). Rewritten in J 2026-12-12; the document in the notation J
replaced is in git, at 5982cfeb. A block marked `oro` is read, and one with an entry point compiled, by
`TestTheSpecificationsBlocksAreJ`.

```oro
use go/errors
use go/strconv

fn first(E) { fn(e) { errors.AsType(E)(e) } }

export fn bad_numeral(e ∈ error) (Bool) {
    case first(strconv.NumError)(e) {
        'some(n) -> true
        'none    -> false
    }
}
```

`first` is given a set. Go's `errors.AsType[*strconv.NumError](e)` is what is emitted.

---

## 1. What a type is, and where it lives

A type is a set of values ([ADR 0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md)), and there are sets of sets:

```
L0   values                  3, "GET", a table
L1   sets of values          Int, 0..255, error, go/strconv.NumError
L2   sets of sets            every subset of error
```

**A set is a static value.** It may be bound, passed and applied to, as a function may; staging erases it, as it does a function; and it
has no representation at run time.

A program names its own: a range, a separation, a record or a variant.

```oro
set Byte = 0..255
set Even = set { n ∈ 0..99 : n % 2 == 0 }
set Point = record { x ∈ Int, y ∈ Int }

export fn half(a ∈ Even, b ∈ Byte) (Int) { a / 2 + b }
```

### 1a. A set's name denotes a set

A header's set is a term of the set algebra and its meaning is by recursion on it, so it has one exactly when every name in it is a set's:

```
the language's sets  ∪  the target's  ∪  the program's
```

- **the language's**: `Int`, `Nat`, `Bool`, `F64`, `String`, the ranges `lo..hi`, `lo..` and `..hi`, `Option(S)`, and `Array(S)`,
  `Map(K, V)`, `S × T`, `()` of sets;
- **the target's**, through its modules: `go/strings.Replacer`, `winuser.HWND`;
- **the program's**, its `set`s.

A name that is none of them is refused where the header is, as a term's unbound name is. A header's set read through an import is the
imported module's.
A binder's set, `x ∈ S = e`, is read the same way, and what it claims is owed where it is written.

**Ranges form a Boolean algebra.** The finite unions of intervals of ℤ are closed under ∪, ∩ and ∖, and each has one normal form, its
greatest intervals in order. One interval is a range; several are the separation of their hull:

```
0..9 ∩ 5..29   =   5..9
0..9 ∪ 20..29  =   set { n ∈ 0..29 : 0 <= n && n <= 9 || 20 <= n && n <= 29 }
```

```oro
set Coin = 1..1 ∪ 5..5 ∪ 10..10 ∪ 25..25

export fn divide(total ∈ 0..99, d ∈ -9..9 ∖ 0..0) (Int) { total / d }
export fn twice(c ∈ Coin) (2..50) { 2 * c }
```

**The operators are membership on every kind of set** ([ADR 0308](../decisions/0308-a-record-set-is-exact-and-a-law-is-said-once.md), `core/setform.go`). A set is a base and one condition, {x ∈ B : φ}, and each operator gives another:

| | |
|---|---|
| `{x ∈ A : φ} ∩ {x ∈ B : ψ}` | {x ∈ A ∩ B : φ ∧ ψ} |
| `{x ∈ A : φ} ∪ {x ∈ B : ψ}` | {x ∈ C : (x ∈ A ∧ φ) ∨ (x ∈ B ∧ ψ)}, C the least base above A and B |
| `{x ∈ A : φ} ∖ {x ∈ B : ψ}` | {x ∈ A : φ ∧ ¬(x ∈ B ∧ ψ)} |
| `{x ∈ {x ∈ B : φ} : ψ}` | {x ∈ B : φ ∧ ψ} |

Two bases of one shape, tuples, records of the same labels, tables, meet and are joined part by part. A constructor with nothing in it is a value, and stands for the set of it alone after ∩ and ∖. Two bases of different kinds have no element in common, and an operator between them is refused, saying so.

```oro
set Color = 'red ∪ 'green ∪ 'blue
set Even = set { n ∈ Int : n mod 2 == 0 }
set Third = set { n ∈ Int : n mod 3 == 0 }

export fn sixth(n ∈ 0..100 ∩ Even ∩ Third) (0..16) { n / 6 }
fn warm(c ∈ Color ∖ 'blue) (Bool) { c == 'red }
export fn f() (Bool) { warm('green) }
```

**Law S.** Erasing every set from what staging leaves changes nothing it computes, since a set has no meaning there. So what staging leaves
may hold none: a set bound, passed, or carried unchanged by a loop is gone, as is one chosen by a test staging decides; one that a run-time
test chooses, or a loop changes, is refused. Sets as data at run time, which would be reflection, are not the language's.

### 1b. A range as an argument: `inf` and `sup`

A range's least and greatest elements are read by staging, so a library may compute from a set it is given, as `lib/bytes`' codec computes
its width ([ADR 0084](../decisions/0084-an-address-is-an-integer-and-ownership-is-a-view.md)):

```oro
export fn last(a ∈ 0..9) (Int) {
    S = 0..9
    sup(S) + a
}
```

A set's name is that value too, the program's and the target's: `set Byte = 0..255` is given to a function, `codec(Byte, 'le)`, and asked for its ends, `sup(Byte)`, `sup(basetsd.SIZE_T)`, as `0..255` written out is.

Its ends are known while compiling, compared exactly in ℤ. ∅, `lo..hi` with lo > hi, has no least element and no greatest.

## 2. One namespace

A type and a value of a module are both its constants, so a name is one or the other: declared as both, it is refused. A struct's literal is
its type's introduction rule, so it belongs to the type's theory, its companion module, under the name `new`:

```oro
use go/strconv/NumError as ne

fn bad(e, text) { ne.new(e, "ParseInt", text) }
fn which(n) { ne.Func(n) }
```

`F64`, `Bool` and the language's other sets are names of it too, wherever a term names them: `go.as(json.Token, F64)`.

## 3. A set as an argument

A set's name in a term resolves as any name. Two things are refused once staging is done: a set where a value is wanted, and a declaration
with static parameters that was never given them, since no set is ever supposed for one.

## 4. Static parameters

A declaration of a host's generic function binds its sets first, then is a function:

```oro
module go/errors {
    pub fn AsType(E ⊆ error) {
        fn(err ∈ error) (Option(E)) pure {
            host expr "errors.AsType[${E}](${err})" import "errors" comma_ok
        }
    }
}
```

- `E` alone ranges over every set of values; `E ⊆ T` over T's subsets, 𝒫(⟦T⟧);
- it may stand wherever a set may in what follows, and `${E}` in the template is the host's spelling of what it is given.

It is AsType ∈ Π(E ∈ 𝒫(error)). (error → Option(E)), every quantifier in front: bounded polymorphism of rank one (Hindley 1969, Milner 1978;
Cardelli and Wegner 1985), whose instances a membership test decides, where full F<: is undecidable (Pierce 1994). Go's generics are the same
fragment (*Featherweight Go*, 2020).

A definition of the program's takes a set as it takes a function, with no word for it: `first`, above.

## 5. Instantiation is application

`errors.AsType(strconv.NumError)` is δ: the declaration with the set in E's place, in its parameters, its result, its clauses and its
template, and the packages that set's spelling needs imported. Nothing below learns of polymorphism: each instance is an ordinary operation.

**The bound is membership**, ⟦T⟧ ⊆ ⟦B⟧, decided by what the target declares of its types (`axiom T ⊆ error`) and refused while compiling where
Go's `errors.As` panics while running.

**The parameters are a telescope**: a bound may name an earlier one. Go's type assertion `x.(T)` is declared `go.as(I, T ⊆ I)`, the retraction of
T's inclusion in I, so at (Color, Gray) it asks `Gray ⊆ Color`.

**One application is one instance**: two applications to the same sets are one function, named by them, so whoever reads the name finds the
instance.

## 6. Polymorphism is a static λ

No rule is added for it: a definition over a set is a function, and β gives it the set.

**A header may name a set it is given** ([ADR 0311](../decisions/0311-a-definition-over-sets-is-a-family.md)): a parameter with no set of its own that the header names as one. The definition is then a family, and a call makes its member at
the sets it gives, once, a definition as any other whose claims are owed and proven at those sets:

```oro
fn first(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 ensure r == t[0] { t[0] }

export fn f(k ∈ 0..9) (0..9) { first(0..9, array { k, 3 }) }
export fn g(k ∈ 0..9) (Int) { first(array { k, 3 }) + 1 }
```

**A call may leave the sets out**, all or none, as `g` does. Each is then the whole sort of what stands in its place, found by matching the header with what the arguments are: S against a value is the value's sort, `Array(S)` against a table its
elements', a tuple's and a record's parts each their own. Nothing the prover knows is asked. A sort is `Int`, `String`, `Bool`, a variant without parameters, a host's type, and tables, tuples and records of these; what is found nowhere, is another
kind of number, or is two sorts, is refused, and the call writes it.

## 7. A flag for an option's absence: `comma_ok`

Go gives an optional value as a pair (v, ok), v a zero where ok is false. As a set that is E + 1, so a declaration whose result is `Option(E)`
says `comma_ok` and the pair is read as `'some(v)` where ok and `'none` where not. It is not the niche ([errors.md](errors.md) §4.1), which
reads absence off the value itself, even where E has one: `err.(E)` holds of a nil of type E inside an interface that is not nil, and only the
flag tells it from none. Go's zero never reaches the program. Of a declaration that answers a product, it is said of each `Option` in it: `(second ∈ Bool, x ∈ Option(A), y ∈ Option(B))` is Go's
`(second bool, x A, xok bool, y B, yok bool)` ([ADR 0278](../decisions/0278-gos-channels-are-values-in-gos-layer.md)).

## 8. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `a ∈ Intt` | *"its header's parameter a names Intt, which is no set"* |
| `x ∈ Nosuch = a` | *"the claim ∈ Nosuch names Nosuch, which is no set"* |
| `x ∈ 0..3 ∪ 5..9 = a`, a in 0..9 | *"the claim x is in its set is not proven"*, with the formula |
| `a ∈ 0..3 ∩ 5..9` | refused: the set is empty |
| `Int` as a value | *"Int is a set, a static value, and has no value at run time"* |
| `errors.AsType(String)` | *"its static parameter E ⊆ error, and String is not a subset of error"* |
| `sup(0..n)`, n a parameter | refused: a range's ends are known while compiling |
| `S = if c { 0..9 } else { 0..5 }`, c known only at run time | refused, by Law S |
| `sup(5..1)` | refused: ∅ has no greatest element |

## 10. Not built

- **A union of two sorts**, `String ∪ Int`: which it is of has to be known when the program runs, so it needs a constructor each (ADR 0308).
- **A `case` in a set's condition**: `set { p ∈ Int × Int : (case p { (a, b) -> a < b }) }` is refused, `case` being bound by nothing there.
- **A static set claimed of a definition's own binder**: in `fn id(E) { fn(v) { x ∈ E = v; x } }` E is read as a set's name and refused as
  none.
- **Inference of a host's static argument**: `slices.Max(xs)`, its set xs's elements'.
- **A set with a condition given to a definition that goes by the cases of its set**, or whose body claims a value to be in it ([ADR 0319](../decisions/0319-a-set-given-to-a-call-may-have-a-condition.md)); given to any other it is built, `f(Even, n)`.
- **Sets of types** (Go's `cmp.Ordered`, `comparable`), a host's generic types, and a static parameter inside a callback's set.
