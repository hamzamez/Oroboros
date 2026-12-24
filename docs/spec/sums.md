# Variants

Status: built 2026-08-22; closed, finite, not recursive. The research is [sums-research.md](../sums-research.md) and the algebra
[type-algebra.md](../type-algebra.md). Rewritten in J 2026-12-12; the document in the notation J replaced, with how the rules were found
and measured, is in git, at 5982cfeb. How a variant is taken apart is [choice.md](choice.md) §3–5. A block marked `oro` is read, and one
with an entry point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
set Answer = 'ok(Int) ∪ 'late ∪ 'bad(String)

fn ask(a ∈ 0..99, b ∈ 0..9) (Answer) {
    case {
        b == 0 -> 'bad("no divisor")
        a > 50 -> 'late
        else   -> 'ok(a / b)
    }
}

export fn size(a ∈ 0..99, b ∈ 0..9) (Int) {
    case ask(a, b) {
        'ok(n)  -> n
        'bad(s) -> len(utf8_encode(s))
        'late   -> -1
    }
}
```

---

## 1. The one sentence

**A variant is Σ over a finite set of tags, the dual of a table's Π, and the difference is the design**: a Π can be given by a rule and
store nothing, where a Σ must carry **which**.

The tag is information its reader does not have, so it is passed on. A variant's value is a **tag and a payload**, a product, and products
were built on every target already.

## 2. The declaration

```
set S = 'c₁ ∪ 'c₂(T) ∪ … [success 'c] [relevant]
set S(T, …) = …
```

A tag is written with its quote, where it is made and where it is tested, so it is never taken for a name
([ADR 0059](../decisions/0059-a-tag-is-a-quoted-symbol-and-collections-have-one-former.md)). A constructor with no payload is the case with
nothing to carry, so an enumeration needs nothing more.

**A variant is named and a product is not.** `'ok(3)` does not say whose `'ok` it is, so a tag belongs to one variant of its module; another
module's is written with its module, `result.'ok`. Its arguments are sets: `set Maybe(T) = 'just(T) ∪ 'nothing`, used as `Maybe(Int)`
([typevalues.md](typevalues.md)). `Option(T) = 'some(T) ∪ 'none` is the language's.

**A plain value given where an `Option` is taken is `'some` of it** (ADR 0282): at a parameter in `Option(T)`, a definition's or a host's, an argument of T that is no `Option(T)`
is `'some` of itself, so `f(3)` is `f('some(3))`. Nothing is put where T is itself an `Option`, whose `'none` is of both; and an answer, an entry and a field say which they are.

**A payload may be any set** ([ADR 0247](../decisions/0247-a-payloads-set-is-the-variants-parameter.md)), and of several arguments
it is their product, `'c(a, b)` = `'c((a, b))` ([ADR 0271](../decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md)). A variant is a polynomial
functor, and a payload written as a set of its own, a range or a separation, is that functor applied to it: the reader writes

```oro
set I = 'byte(0..255) ∪ 'choice(-9..9) ∪ 'commit(-9..9) ∪ 'call(0..5) ∪ 'ret
```

as a generic variant with one parameter for each distinct payload set (`'choice` and `'commit` share one, as one slot), and `I` its
instance at those sets. Membership in `I` is the predicate lifted tag by tag ([ADR 0228](../decisions/0228-a-separation-inside-a-former-is-its-predicate-lifted.md)):
`tag(y) = call ⇒ payload(y) ∈ 0..5`, owed where a value is claimed in `I` (a parameter, a result, a binder's set) and known in the arm
of a `case` that takes it apart. A constructor alone owes nothing: `'call(9)` is a value of the generic variant, and refused only where
it is said to be in `I`. A message names the set `I`. A `pub` variant, and one with parameters of its own, write the parameter form,
`set R(T) = 'call(T) ∪ …` and `R(0..5)` where it is claimed.

**A table of a variant is a set like any other table's**, `t ∈ Array(I)`, a definition's parameter, its answer or its `inout`: a column of tags and one of each slot,
each entry's payload in its tag's set. At an entry point it is refused, the caller being of another language, which would need a table for each column.

**Two roles** may follow the tags ([errors.md](errors.md) §2, ADR 0040). `success 'c` names the constructor that is the value of the
exception monad A + E: `try` continues on it and returns every other unchanged. `relevant` denies weakening: one of the variant's values
must be used on every path, and `ignore(e)` is the discard made on purpose.

## 3. A tag is an element of its variant's set

The tags of S are a set T_S, and two variants' tags meet in no test, whatever their shapes: a `case` on one variant's constructor applied to
another's value is refused ([ADR 0196](../decisions/0196-a-tag-is-an-element-of-its-variants-set.md)). Emitted, a tag is its place in the
declaration, an integer, and a declared variant's result claims its tag is one of them.

## 4. What one costs inside a program

Nothing that the program's own tests do not pay.

- **The tag known while compiling**: the `case` is its arm.
- **The tag chosen at run time**: the choice's test is the case's, so a value made by an `if` and taken apart after it is one branch, with
  no tag and nothing made ([choice.md](choice.md) §5, `eval/join.go`'s laws L4 to L6).
- **A variant in another's payload**: the same, as the coproduct's associativity says.
- **Carried by a loop**, where one round's tag is read in the next: a variable for the tag and one for each payload's type.

```oro
set State = 'start ∪ 'sum(Int)

export fn total(t ∈ Array(0..99)) (Int) where len(t) < 1000 {
    loop i = 0, s = 'start {
        i >= len(t) -> case s { 'start -> -1; 'sum(n) -> n }
        else -> case s {
            'start  -> again(i + 1, 'sum(t[i]))
            'sum(n) -> again(i + 1, 'sum(n + t[i]))
        }
    }
}
```

```go
	var v8 int = 0
	var v9 int = 0
	var v10 int = 0
	for ; ; v8 = (v8 + 1) {
		…
		if (v9 == 0) {
			v9, v10 = 1, int(v0[v8])
			continue
		}
		v9, v10 = 1, (v10 + int(v0[v8]))
		continue
	}
```

## 5. What one is at a boundary

A variant that crosses an entry point, a kept call or a join is **its tag and one slot for each payload type**
([ADR 0042](../decisions/0042-a-variants-value-is-its-tag-and-its-slots.md)), and the slots its tag does not select hold their type's zero:

```oro
set Reply = 'fine(Int) ∪ 'wrong(String) ∪ 'nothing

export fn reply(a ∈ 0..99, b ∈ 0..9) (Reply) {
    case {
        b == 0 -> 'nothing
        a > 50 -> 'wrong("big")
        else   -> 'fine(a / b)
    }
}
```

```go
func PReply(v0 int, v1 int) (int, int, string) {
	if (v1 == 0) {
		return 2, 0, ""
	}
	if (v0 > 50) {
		return 1, 0, "big"
	}
	return 0, (v0 / v1), ""
}
```

several results on Go, an object's fields on JavaScript, a `record` on the JVM, registers on windows. No target declares any of it.

**As a parameter** a definition of the program takes one, and it is reduced away with the call
([ADR 0165](../decisions/0165-a-sum-at-a-definitions-parameter-is-reduced-away.md)); an entry point does not, its tag and slots as several
parameters not built.

**A host's own encoding of one** is a niche, a value of the payload's type that is no payload: Go's nil `error`, C's NULL and −1
([errors.md](errors.md) §4, ADR 0146, 0164).

## 6. Equality

`==` on a variant is its diagonal ([ADR 0186](../decisions/0186-equality-is-the-diagonal.md)): the tags equal, and the payloads the tag
selects.

## 7. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `set Tree = 'leaf ∪ 'node(Tree)` | *"constructor node carries a Tree, so the type contains itself. That is a recursive type, which is refused; recursive data is a flat table plus indices"*, measured 2.02× faster on irregular access ([indexgraph](../../gauntlet/results/indexgraph-2026-08-21.md)) |
| `set One = 'only(Int)` | *"a variant type has two or more constructors; one is just the payload"* |
| `set U = 'a(Int) ∪ Int` | *""Int" where a tag was expected in a set of tags"*: `∪` of sets that share values is no coproduct, and no host can say which |
| `'x` in two variants of one module | *"x is defined twice — sum B declares a variant of that name"* |
| `'x` twice in one | *"variant A: x is declared twice"* |
| `'a(1, 2, 3)` of `'a(Int, Int)` | *"a value is of 3 values, but Int × Int is required here, of 2"* |
| another variant's value at a `case` | *"two variants are two sets, whatever their shapes"* |
| a variant at an entry point's parameter | *"as a parameter it is not built. Inside the program a definition may take one"* |
| a relevant value as a statement | *"the result of g is a value of a relevant type, and it is discarded: use it, or discard it with ignore(…)"* |

## 8. Deliberately not specified

- **Recursive variants.** μ buys nothing here and costs the argument that loops end.
- **Untagged unions.** A union of two sets is a set, and which of them a value came from is not in it; a run-time test for it is one three
  of four hosts do not have.
