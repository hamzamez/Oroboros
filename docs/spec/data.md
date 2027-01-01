# Data: functions on a domain

Status: built, but for what §11 names ([ADR 0042](../decisions/0042-a-variants-value-is-its-tag-and-its-slots.md),
[0059](../decisions/0059-a-tag-is-a-quoted-symbol-and-collections-have-one-former.md),
[0128](../decisions/0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md),
[0196](../decisions/0196-a-tag-is-an-element-of-its-variants-set.md),
[0227](../decisions/0227-a-variants-claim-is-its-payloads-each-under-its-tag.md)). Rewritten in J 2026-12-12, section numbers kept; the document in
the notation J replaced is in git, at 5982cfeb. A block marked `oro` is read, and one with an entry point compiled, by
`TestTheSpecificationsBlocksAreJ`. The surface is [j.md](j.md)'s; arrays are [tables.md](tables.md)'s, maps [maps.md](maps.md)'s, and a variant's
elimination [sums.md](sums.md)'s and [choice.md](choice.md)'s.

```oro
set Size = record { w ∈ Int, h ∈ Int }
set Shape = 'circle(Int) ∪ 'box(Size)

fn area(s ∈ Shape) (Int) {
    case s {
        'circle(r) -> 3 * r * r
        'box(b)    -> b.w * b.h
    }
}

export fn f(n ∈ 0..99) (Int) { area('circle(n)) + area('box(record { w : n, h : 2 })) }
```

---

## 1. Everything is a function

A value of every form here is a function, and the forms differ in their domain and in when it is known (Lamport, *Specifying Systems*, 2002):

| form | its domain | known | reading it | what makes the reading defined |
|---|---|---|---|---|
| `fn(x) { e }` | a whole set | while compiling | `f(a)` | its header |
| a tuple `(a, b)` | 0..n−1 | while compiling | `p[0]` | the number written |
| a record `record { l : e }` | a set of labels | while compiling | `r.l` | the label written |
| a table `array { … }` | 0..len−1 | at run time | `t[i]` | a proof, 0 <= i < len(t) |
| a map `map { k : v }` | a finite set of keys | at run time | `m[k]` | a value: the answer is an `Option` |
| a variant `'c(x)` | one label of several | at run time | `case` | a branch |

**A variant is a function defined at one point.** (l, t) ↦ {l ↦ t} is a bijection of Σ_l T_l with the functions f whose domain is one l of L and f(l) ∈ T_l:
the function says its one point and its value there, and nothing else. So a record is defined at every label and a variant at one, which is why a record is
read by `.` and a variant by `case`: which label it has is not known, and is asked.

**Not here**: a set defined by itself, since recursive data is a flat table and indices into it (type-algebra.md §3.1); a union that does not say which
side it is of, A ∪ A being A; and a record of more labels where fewer are asked.

## 2. Labels and tags

A label is a name written where a name is wanted, `r.w`, `record { w : 3 }`. **A tag is a quoted symbol**, `'circle`, written so wherever it is, its
module's name before it, `result.'ok`.

### 2.1 A tag is of its own sort

A binder binds names, and a tag is none: `blue = 'red; 'blue` is the tag `'blue`, whatever the name `blue` is. A function and a tag may share a spelling.

### 2.2 Why `'`

It is quotation, the symbol itself and not what the name stands for, as Lisp has it. `'` is followed by an identifier; nothing else is quoted.

### 2.4 What staging leaves of them

Nothing of a label. Of a tag, its place in its set's declaration, an integer (§5.5.5), which no program sees.

### 2.5 Their order

Labels are ordered by their spellings, as sequences of characters: §4.4 needs one order, and not the order something was written in.

## 3. Tuples

### 3.1 Surface

```oro
fn divide(a ∈ Nat, b ∈ 1..) (Nat, Nat) { (a / b, a % b) }

export fn f(a ∈ 0..999, b ∈ 1..99) (Int) {
    (q, r) = divide(a, b)
    p = (q, r)
    q * b + r - p[0]
}
```

`(a, b)` is a tuple, A × B or `(A, B)` its set, `(x, y) = p` its taking apart and `p[0]` a component. One component is no tuple, `(a)` being a; none is
the unit, §3.6.

### 3.2 Two ways to take one apart

They are a product's two eliminations: its projections, `p[0]`, and the universal property, `(x, y) = p`, a name for each. A component is asked for by a
number written out: each is of a set of its own, so an index known only at run time would have no set. Where every component is of one set, the value
is a table.

### 3.3 Where a product may appear

| position | how it is held |
|---|---|
| made and taken apart inside the program | not at all |
| a definition's parameter or result | not at all |
| an entry point's result | several results: Go's, a generated class on the JVM, an object on JavaScript, an aggregate on windows |
| an entry point's parameter, where it is a record | a parameter a component |
| a table's element | its components, one after another ([tables.md](tables.md)) |
| a map's value | a struct on Go, a record on the JVM, an array on JavaScript, cells of the slot on windows |
| a component of another | flattened, A × (B × C) ≅ A × B × C |
| a variant's payload | its components, a slot of the variant's parameter; §5.4 |

### 3.5 Laws

`(e₀, …, eₙ₋₁)[k]` is eₖ; `(x₀, …, xₙ₋₁) = (e₀, …, eₙ₋₁); b` is b with each xᵢ bound to eᵢ, in order; and `(t[0], …, t[n-1])` is t. A component with an effect
is evaluated once, where the tuple is written ([effects.md](effects.md)).

### 3.6 The unit

`()` is the product of no factors, the set of one element, and for every A there is one function A → `()`. So A × () ≅ A, and it is held by nothing:

| position | the unit |
|---|---|
| an entry point's result | no result |
| a variant's payload, `Result((), error)` | a slot that holds 0 |
| a table's element, a map's value | refused: such a table is its length, and such a map its keys |

It is the value of a statement, of `ignore(e)`, and of a host's operation that answers nothing.

## 4. Records

### 4.1 Surface

| | |
|---|---|
| a set | `record { l ∈ S, … }`, a label or more, each once |
| a value | `record { l : e, … }`, every label of its set |
| a component | `r.l`, and through nested records `r.l.m` |
| an update | `r with { p : e, … }`, each p a path, `l` or `l.m` |
| the zero | `zero(T)` |
| in a cell | `p.l := e`, and of a table that is a component, `p.l[i] := e` |

```oro
set Point = record { x ∈ Int, y ∈ Int }
set Line = record { from ∈ Point, to ∈ Point }

export fn slide(l ∈ Line, d ∈ 0..9) (Line) {
    l with { from.x : l.from.x + d, to.x : l.to.x + d }
}
```

`∈` after a label makes a set, a family of claims, and `:` a value, a graph; one former with both is refused (X9). `a.b` is a component where a is a value and a
module's member where a is a module.

### 4.2 Well-formedness, derived rather than listed

A record is a function on its label set. Each rule below is what that sentence means:

- **A label may not appear twice** in a set, a value or a `with` (X1). A function has one value at
  each point.
- **A value gives every label** (X2). A record is *total* on its labels; a partial one would be a
  map. A default is written `zero(T) with` (§4.6), never as an omitted label.
- **A record with more labels, given to a call, is cut to those its parameter asks** ([ADR 0308](../decisions/0308-a-record-set-is-exact-and-a-law-is-said-once.md)), of data as of functions, and inside a record that is given too. The set is exact all the same: a claim
  `p ∈ S = …`, an answer, a table's entry and what is lent have its labels and no more. A label cut away whose value is of a relevant type is refused.
- **Projection of a label not in the set is refused** (X3). It is application outside the domain,
  and the domain is known statically.
- **A label is an identifier, never computed** (X4). A label computed at run time would be a dynamic
  index, which forces homogeneity (§3.2): that is a `map`.
- **A component may be any set**, a variant's included, `record { hwnd ∈ Option(windef.HWND) }`
  ([ADR 0164](../decisions/0164-an-option-at-a-pointer-field-is-a-niche-at-null.md)): a record is a
  product, whose factors are sets; a product factor alone is flattened (§4.7).

### 4.3 Update is override, along paths

`r with { l : e }` is the record equal to `r` at every label except `l`, where it is `e`. That is
**function override**:

```
(f ⊕ g)(x) = g(x)   for x ∈ dom g
           = f(x)   otherwise
```

It is TLA+'s `[r EXCEPT !.l = e]`, Z's ⊕ and B's `<+`.

Its operand is a family of (path, value) pairs:
- **A path composes lenses** (Foster et al., TOPLAS 2007: lenses compose). `r with { l.m : e }` is
  `r with { l : r.l with { m : e } }`, TLA+'s `!.l.m`.
- **The paths are prefix-free**: none repeats, and none is another's prefix (X10). The pairs then
  touch disjoint parts of `r` and commute (records-research Lemma 3.1), so their order is irrelevant.
  A prefix is put–put on one component, and is refused as a repeated label is.
- **The result has `r`'s set.** Each `e` owes its component's set, like any value flowing into a
  declared set.

`with` is not a store:
- `b[i] := v` writes a **linear buffer** in program order (ADR 0052);
- `with` builds a **new value** and consumes nothing;
- a cell's component write `p.l := e` is that cell's `with` in program order, by the state
  translation (ADR 0047), of what the cell holds after `e` (local.md §2.1).

**Laws.** Override on the functions on L is a monoid, associative, with the empty family as its
unit. Projection and update are a *very well-behaved lens*:

```
(r with { l : e }).l                          = e                  put–get
(r with { l : e }).m                          = r.m       (m ≠ l)
r with { l : r.l }                            = r                  get–put
(r with { l : e }) with { l : f }             = r with { l : f }   put–put
```

### 4.4 Record sets are structural, and their order is canonical

Two record sets are **equal** when they have the same labels and equal sets at each label. The order
in which labels are written is not part of the set: `record { x ∈ Int, y ∈ F64 }` and
`record { y ∈ F64, x ∈ Int }` are one set. A record is a function, and a function has no order on
its domain.

**Why structural, and not nominal as in F#.** F# makes records nominal so that type inference can
tell which record a field name belongs to. This compiler never needs to know that before reduction:
the residual is monomorphic, so every record's set is known exactly by the time anything checks it.
`set point = …` names a record set as an **abbreviation** (ADR 0073) and creates no new set.

**Representation needs an order, and the order is canonical.** A record is lowered as the tuple of
its components **in ascending label order**. That order is a bijection from the label set to
`{0 … n−1}`, products.md §1's *"a record is a tuple up to a bijection on the index set"*. Once the
bijection is fixed, the tuple's positions and lowerings (§3.3) apply unchanged.

**The hazard, stated because a conformance case must catch it.** An emitter that used *written*
order would store a record value written `record { x : 1, y : 2 }` and read one written
`record { y : …, x : … }` at the wrong slots. That is a silent wrong answer on every target at once,
which comparing the targets would not show; the differential case `record-order` states the answer.

### 4.5 Where a record may appear

**Where a host's product is wanted, a record is one** ([ADR 0285](../decisions/0285-a-hosts-product-is-written-as-a-record.md)). A target says which of its sets are products, `repr D record` in D's companion: the
dictionaries of the web's standards. A record given as a D is what D's `new` makes of the members D must have, with every other written by its `set_l`:
`Request.new_String(url, record { method : "POST" })`. A label that is no member's, a member that must be there and is not, and a value outside its member's set are each refused by the
member's name. An array written of such records is one of D's. It is the argument that is so read; a record is otherwise the record it is.

Wherever a tuple may (§3.3).

**A record with functions among its labels is the set of a definition's parameter alone** ([ADR 0298](../decisions/0298-a-record-of-functions-with-laws-is-a-parameters-set.md)), and its laws are a separation over it: `set Monoid(S) = set { m ∈ record { unit ∈ S,
op ∈ fn(a ∈ S, b ∈ S) (S) pure } : … }`, `fn combine(t ∈ Array(Int), m ∈ Monoid(Int)) (Int)`. By currying it is one parameter a label, `m.unit` and `m.op`, and its laws the header's `where`: known in the body, owed at each call. A function is given while the
program is compiled and is no value of the run, so in a result, a table, a variant or a lent place such a set is refused.

### 4.6 The zero

`zero(T)` is the record whose every component is its set's zero:
- 0, where 0 ∈ S_l;
- `none`, where S_l is an `Option`;
- `zero(S_l)`, where S_l is a record.

It is defined iff every component has one, and is otherwise refused, naming the component (X11): a
default exists only where it is derived. `zero(T) with { … }` is C's `T x = {0}` followed by its
writes.
A table has none, as a string has none: its empty value is a real answer. A C struct's zero is its
bytes' (C's `{0}`), so a table field of one, a (pointer, count) of zeros, is the empty table there and
nowhere else (the book's finding 306).

### 4.7 When labels are gone

A record built and read inside the program leaves nothing. Elsewhere the evaluator holds it as its components in the labels' order, so no pass below and no
printer knows of records.

## 5. Variants

### 5.1 Surface

```oro
set Colour = 'red ∪ 'green ∪ 'blue
set Reading(T) = 'got(T) ∪ 'missing success 'got relevant

export fn code(n ∈ 0..2) (Int) {
    c = case n { 0 -> 'red; 1 -> 'green; _ -> 'blue }
    case c { 'red -> 10; 'green -> 20; 'blue -> 30 }
}
```

One tag or more joined by `∪`, each with a payload's set or none. `set M = 'm(Int)` is not `Int`: `3` is no value of it, and the one arm of its `case` is total ([ADR 0331](../decisions/0331-a-set-may-have-one-case.md)). `success` and `relevant` are roles a failure's set declares ([errors.md](errors.md) §2).

### 5.2 What it is called

A **variant**, the word for a choice that says which (Pierce, *Types and Programming Languages*, §11.10; C++'s, OCaml's, COM's). `union` is untagged in C,
`enum` is a list of integers in every host's headers here, and `sum` reads as arithmetic.

### 5.3 A variant is its declaration

Two sets with the same tags are two sets: `'ok(3)` alone does not say its set, its module does. A variant may be a function of sets, `Reading(T)`, and
`Reading(Int)` is its value at one.

### 5.4 Payloads

None, or one value of a set: `'circle(Int)`, `'box(Size)`, `'some(T)`, `'at((Int, Int))`, `'get(record { key ∈ String, from ∈ Int })`, `'data(Array(0..255))`. A set that
is not a name is the variant's parameter, applied (ADR 0247, [payloadparts](../../gauntlet/results/payloadparts-2026-12-23.md)). A range is claimed where the value is made, or of the whole, `Option(1..9)`.

A variant has no components a program may ask for: `o[0]` is refused, its tag and slots being how it is held.

### 5.5 Across modules and at boundaries

#### 5.5.1 Its identity

Its declaration's module and name, and the sets it is given: `a.Result(Int, String)` and `b.Result(Int, String)` are two sets, and `Option(Int)` is one wherever it is
written. `Option` is the language's; a module may declare its own, which is another.

#### 5.5.2 Its tags

A module's own and the language's are written bare, and an imported module's through it, `os.'not_found`. A `case`'s tags are of one set
([ADR 0196](../decisions/0196-a-tag-is-an-element-of-its-variants-set.md)). A module's tags are distinct, two of its sets sharing none.

#### 5.5.3 Its sets are given, never guessed

Inside the program nothing asks for them: `'some(3)` is of `Option(Int)` by its payload. A header says them, `(Option(Int))`, whole: `Option` alone is refused, and so is
the wrong number. A payload written as a set of its own, `'call(0..5)`, is a parameter the reader gives the variant and applies at that set
(ADR 0247, sums.md §2). **Of several arguments, a constructor is of their product**: `'at(Int, Int)` is `'at((Int, Int))`, declared, made and matched, `'at(x, y)` naming
the pair's two parts ([ADR 0271](../decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md)).

#### 5.5.4 A variant's parameter

It ranges over sets, not over functions of sets; it occurs in some payload, or two instances would differ in nothing; and no payload is a set the variant is
part of, nor a buffer, whose one name a `case` would copy.

#### 5.5.5 How a value is held

Where a variant must be held (an entry point's result, a loop's variable, a join of two arms, a table's element) it is **its tag and a slot for each distinct
payload set of its declaration**, in the order written (ADR 0042):

```
Result(T, E)  ↦  (tag, T, E)        Option(T)  ↦  (tag, T)        Colour  ↦  (tag, 0)
```

**It is faithful whatever the unused slots hold**: the tag says which constructor, the constructor which slot, and nothing reads another. They hold the zero of their
host's type, and nothing is claimed of them: `'none` is of `Option(1..9)`
([ADR 0227](../decisions/0227-a-variants-claim-is-its-payloads-each-under-its-tag.md)). Two constructors of one payload set share its slot.

A payload that is a variant or a record is held by its parts, so an entry point answering `Option(Option(Int))` gives the tag, the inner tag and the integer. A host that
has a spare value of its own is given it ([ADR 0164](../decisions/0164-an-option-at-a-pointer-field-is-a-niche-at-null.md)).

## 6. Tables and maps

A table's elements are of one set: `array { 1, "two" }` is refused, and a tuple holds the two. Their reading, making and writing are [tables.md](tables.md)'s and
[maps.md](maps.md)'s.

## 8. Laws

1. A record is the same whatever order its labels were written in.
2. Override's laws, §4.3.
3. A tuple's, §3.5.
4. A `case` on a constructor is its arm, and a `case` of a `case` is the cases of its arms ([sums.md](sums.md)).
5. No label and no set is left when staging is done.

## 9. Conformance

Each a differential case on every target, and each stating its answer: `record-order`, `record-lens`, `record-path`, `record-zero`, `record-loop`, `record-map`,
`product-nested`, `sum-slots`, `unit`, `tagname`.

## 10. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `p = (n, 2); p[n]` | *"a tuple's component is asked for by a number written out, p[0], and n is known only when the program runs"* |
| `p[2]`, of two | *"(Int, Int) has 2 components, and none numbered 2: they are from 0"* |
| `(a, b, c) = (n, 2)` | *"a pattern of 3 name(s) takes apart a value of 2 components"* |
| `array { 1, "two" }` | *"a table's elements are of one sort, and its entry at index 0 is an integer and its entry at index 1 a String"* |
| `record { x : 1, x : 2 }` | refused, X1: a function has one value at each point |
| `record { x : n }` where x and y are wanted | refused, X2: a record is total on its labels |
| `r.z`, `r with { z : 1 }` | *"a record of x, y has no z"*, X3 |
| `r with { y : e, y.z : 1 }` | refused, X10: one path writes part of what the other does |
| `zero(P)`, P with a `String` | refused, X11, naming the component |
| `'some(n)[0]` | *"an Option is taken apart by `case`, and is no function"* |
| `set L = 'nil ∪ 'cons(L)` | *"the set is defined by itself, which the language has not"* |
| two sets of a module with a tag `'a` | *"a tag is of one set"* |
| a header `(Option)` | *"which is a function of 1 set: write Option(T) with its set"* |
| `'x`, of no set in scope | *"'x is no constructor of a set in scope"* |

In the core a variant's declaration is `variant`, and a tuple `tuple`; no program writes either.

## 11. Not built

- A variant as an entry point's parameter.
- `Array(())`, `Map(K, ())`: refused by name, the length and the keys saying as much.
