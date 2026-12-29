# A set as a parameter of a header

2026-12-29. What [ADR 0297](decisions/0297-the-librarys-design.md) asks next of the language. Most of it is decided already; one question is hamza's (§4).

## 1. What is missing, by example

`next/sequence` (then `next/list`) has a `push` whose header says everything: the list is one longer, the last is x, the others are as they were. It is proven once, for integers:

```oro
pub fn push(t ∈ Array(Int) inout, size ∈ Nat inout, x ∈ Int) ()
    where size <= len(t)
    ensure size' == size + 1 && t'[size] == x && (∀ k ∈ 0..size - 1 : t'[k] == t[k])
```

Nothing in it is about integers. A list of texts goes through another function, `put(t inout, n inout, x, e)`, that promises nothing. The same is so of `ring`, of `sort.by`, of the containers: of the library's 304 public functions 94 have a parameter that says no set.

What one wants to write is refused today, "names S, which is no set":

```oro
pub fn push(S, t ∈ Array(S) inout, size ∈ Nat inout, x ∈ S) ()
```

## 2. What is decided already

- **A set is a static value** and one given to a function is gone before the program runs ([0063](decisions/0063-a-type-is-a-static-value-and-instantiation-is-application.md)). A host's generic function has it: `errors.AsType(E ⊆ error)`.
- **A function over sets is an ordinary function given a set** ([0066](decisions/0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md)). `fn two(S, a, b)` with `two(0..9, 1, 2)` compiles today, as long as no header names S.
- **S is written bare**, as any parameter that takes whatever it is given ([0308](decisions/0308-a-record-set-is-exact-and-a-law-is-said-once.md)): `fn associative(S, op) { ∀ a, b, c ∈ S : … }`.

So the surface is there, and what is left is that a header may name a set it was given. It is a telescope, Π(S). Π(t ∈ Array(S)). …, each parameter's set naming what stands before it, which a header's sets do already of numbers (`Array(0..n)`).

## 3. What it means

**f is a family of functions, one for each set**, and its header a family of claims. `push(0..9, t, n, x)` is the member at 0..9: t is a table of 0..9, x owes 0..9, and what comes back is in 0..9. One application is one instance, named by its sets, as a host's is.

**S may be bounded**, `S ⊆ Int`, where the body adds or orders. Unbounded, a body may move its elements and ask whether two are equal, which every sort has ([0186](decisions/0186-equality-is-the-diagonal.md)), and no more; `x + 1` is then refused at the definition, not at some caller's.

**It can be proven once for all sets, and why.** Take S as a predicate of which nothing is known. A claim that follows then follows for every S: that is what an uninterpreted symbol is, and needs no theorem about programs. An element is a number under an injection ι, of which only equality is asked. This holds since today for texts (`ir/textno.go`); before, a text put into a table was not known to be there, and none of the headers of §1 could have been proven of texts.

What a body *is* still differs by sort, a table of pairs being two columns. So the proof is one, and the code one for each representation.

## 4. The question: may a call leave the set out?

`push(Int, t, n, x)` says what `t` says already. ADR 0066 item 2 decided that it may be found from the arguments, and "what is inferred is a sort". It is not built, and what it should be has two answers:

- **the least set that fits**, from what is known of the arguments. It says the most: `first(t)` of a table of 3 and 4 is in 3..4. But it depends on how much the compiler has found out. A better compiler would change what a call claims, and a claim would no longer be read off the program.
- **the whole sort**: `Int`, `String`, the record's own set. It is one, since two sorts have no common element, it is read off the text, and it claims the least.

**Recommended: the whole sort.** A caller who needs more writes the set, `first(0..9, t)`. Where a law is asked, the whole sort asks the most of it, and it may fail there:

```oro
both(algebra.monoid(0, fn(a, b) { if a > b { a } else { b } }), 3, 4)
```

The greatest of two with 0 for nothing is a monoid on Nat and not on Int, where the greatest of −1 and 0 is 0. Both ways are what the compiler says today where the set is written in the header. Left out, it would be refused, and the refusal should say *write the set*: `both(Nat, …)`.

A call that gives a set first has written it; one that gives no set has left it out. There is nothing in between, since a set is no value.

## 5. Edge cases

| written | what it is |
|---|---|
| `push(0..9, t, n, 12)` | refused: 12 is not in 0..9 |
| `joined(t, u)`, t of texts and u of integers, both `Array(S)` | refused: no one sort |
| S where a value is wanted, `x + S` | refused, as `Int` is |
| `export fn f(S, …)` | refused: no host gives a set |
| `sup(S)`, S given `0..9` | 9; given `Int`, refused, as `sup(Int)` is |
| a function lent on, `fn add(S, l ∈ List(S) inout, x ∈ S) { push(S, l.t, l.n, x) }` | the member of `push` at `add`'s set |
| `fn f(S)` called with a number | refused where S names a set in the header; as today where it does not |

## 6. In which order

Steps 1, 2 and 3 are built ([ADR 0311](decisions/0311-a-definition-over-sets-is-a-family.md)); §4 is answered by ADR 0066 item 2, the whole sort.

1. **A text, a record of texts, and what a table holds of them, known as integers are.** Built with this note.
2. **A header may name a set it is given**, each instance proven as a definition of its own.
3. **The set left out**, by §4's answer.
4. **Proven once for all sets**, where the body does no more than move and compare; an instance's proof otherwise. It changes no answer and no refusal, only the time.
5. The library: `sequence` (then `list`), `ring`, `heap` and `sort` once each, over S, and `put` goes.

## 7. Why not

- **A set found from the arguments and never written.** What occurs in the answer alone, `empty(S) (List(S))`, has nothing to be found from.
- **The nested form of 0066**, `fn push(S ⊆ any) { fn(t ∈ Array(S)) … }`. It is the same function, in two headers. The laws of the library have shown the flat one to read well, and it stays allowed.
- **No parameter, and algorithms on positions**, `sort.places`. It is right for sorting (std-compare §3.2). A container holds the things themselves.
- **Traits, type classes** (Rust, Haskell): a record of functions with its laws is the parameter already ([0298](decisions/0298-a-record-of-functions-with-laws-is-a-parameters-set.md)), and it is given, not looked up.
