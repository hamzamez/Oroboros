# Coming from another language

What other languages do about each of this book's subjects, and what this one gave up or kept. Each part
was the section "What other languages do" that closed its chapter until 2027-01-01, and stands under its
chapter's name, in the book's order.

## A tour

*For [chapter 1](tour.md).*

| elsewhere | here |
|---|---|
| `let x = e`, `const x = e`, `x := e` (Go) | `x = e` |
| `x = e`, an assignment | `x := e`, with `x` declared `var x := …` |
| `return e` | `e`, last in the block |
| `fn f(x: T) -> R`, `func f(x T) R` | `fn f(x ∈ T) (R)` |
| `x: u8`, `x uint8` | `x ∈ 0..255` |
| `x: i64`, `x int64` | `x ∈ -2^63..2^63-1` |
| `big.Int`, `BigInt`, `BigInteger` | `Int`: nothing to write |
| `assert(n > 0)` at the top of a function | `where n > 0` in its header, proven at each call |
| `assert(φ)` in a body | `assert φ`, proven when compiled |
| `c ? a : b` | `if c { a } else { b }` |
| `if … else if … else …` | the same, or `case { φ -> a; else -> b }` |
| `for (i = 0; i < n; i++) acc += i` | `loop i = 0, acc = 0 { i < n -> again(i + 1, acc + i); else -> acc }` |
| `while (c) { … }` | `loop … { c -> { …; again(…) }; else -> … }` |
| `[1, 2, 3]` | `array { 1, 2, 3 }` |
| `[f(k) for k in range(n)]` | `array { f(k) : k ∈ 0..n-1 }` |
| `Vec<T>`, `[]T`, `T[]` | `Array(T)` |
| `a[i]`, `len(a)` | `a[i]`, `len(a)`, the index proven |
| `enum E { A, B(T) }` | `set E = 'a ∪ 'b(T)` |
| `match e { … }`, `switch` | `case e { 'a -> …; 'b(x) -> … }` |
| `Option<T>`, `T?` | `'some(v)`, `'none` |
| `e?` (Rust) | `try 'ok(x) = e { … }` |
| `e.unwrap()`, `panic("why")` | `expect 'ok(x) = e else "why"` |
| `s + t` on strings | `s ++ t` |
| `strconv.Itoa(n)`, `str(n)`, `n.toString()` | `decimal(n)` |
| `a ^ b`, xor | `a ⊕ b`; `2^10` is 1024 |
| `(a * b) & 0xFFFFFFFF`, or a `uint32` | `(a * b) mod 2^32` |
| `import m`, `import m as a` | `use m`, `use m as a` |
| `pub`, `public`, a capital letter (Go) | `pub` |
| `main`, `#[no_mangle]`, `module.exports` | `export` |
| `x.method(y)` | `module.method(x, y)` |
| `// comment` | `// comment` |

## Effects

*For [chapter 30](function-values.md), [chapter 34](effects.md).*

The problem of this chapter is every language's problem. The answers fall in three families.

**Fix the order of everything.** C, Java, Go, Python, JavaScript: a program is a sequence of
steps, and the compiler must prove that a step has no effect before it moves it. That proof is
hard in a language where any call might do anything, so such compilers move less than they could.

**Put the effect in the type.** Haskell's answer (Moggi 1991, Wadler 1992): a function that
prints does not return an `Int`, it returns an `IO Int`, a different type, and the type checker
keeps the two worlds apart. You can read a function's type and know it cannot print. The price is
a second way of writing programs, for the effectful half, and the work of moving between them.
Effect systems (Lucassen and Gifford 1988) are relatives: a function's type lists the effects it
may have, and the list is checked.

**Mark the operations, and constrain the rewriting.** This language. An effect is not in any
type. It is a word on a host operation, and one condition on the compiler's tidying. What that buys: there is
nothing to write, no wrapper around a value, no second notation, and no cost at run time, since
an effect is simply left where it was. What it gives up is the thing the second family has: here
no header can promise that a function is free of effects.

For a language whose commitment is that the code it emits is the code you would have written by
hand, that is the right side of the trade. For proving that a database layer never sends mail, it
would be the wrong one.

There is a pleasant footnote. Logics that give up some of Gentzen's three rules have been studied
for most of a century, and they are called **substructural**:

| logic | drop | copy | reorder | a thing is used… |
|---|---|---|---|---|
| ordinary | yes | yes | yes | any number of times |
| affine (Rust's ownership) | yes | no | yes | at most once |
| linear (Girard 1987) | no | no | yes | exactly once |
| ordered (Lambek 1958) | no | no | no | exactly once, in place |

The bottom row is this chapter's rule, word for word. Lambek invented it to describe the order of
words in a sentence, twenty years before anyone applied it to programs. The rule here was not
taken from him; it was arrived at from three ways a compiler could get a program wrong, and
turned out to be something with a name. Expressions with no effect live in the top row, those
with an effect in the bottom, and one word in a target's file says which.

## Integers

*For [chapter 5](integers.md).*

| | `n + 1` at the top of the word | to compute it exactly |
|---|---|---|
| C | undefined: the compiler may assume it never happens | a library |
| Java, Go, C# | wraps to the most negative number | a library: `BigInteger`, `math/big` |
| JavaScript | a nearby number that is not `n + 1` | `BigInt`, a separate type that does not mix with numbers |
| Rust | stops the program in a debug build, wraps in a release build | a library |
| Swift | stops the program | a library |
| Python, Lisp, Haskell's `Integer` | exact, always | nothing: every integer may be big, and every operation checks |
| Ada, SPARK | a range on the type, checked at run time, or proven by a separate tool | a library |
| this language | exact: the next integer | nothing: a word where it is proven to fit, the host's big integer where not |

Three positions, really. *Fast and sometimes wrong* (the first three rows). *Right and always
paying for it*, a test on every operation (Swift, Python). And the one taken here, which Ada
and SPARK came closest to: say what the numbers are, and let a proof decide, operation by
operation, whether the machine's own instruction is the right answer. Where the proof succeeds,
which in the programs written so far is nearly always, the cost is the same as C's and the
answer is Python's. Where it does not, the answer is still Python's, and the compiler says
what it cost.

The price is the one you have seen all chapter. To get the machine's instruction, you have to
say what your numbers are.

## Bits

*For [chapter 38](bits.md).*

| | xor is written | `~12` | `-7 >> 1` | `1 << 64` | `5 >> 100` | wrapping |
|---|---|---|---|---|---|---|
| C, C++ | `^` | −13 | −4 or 2147483644, the compiler's choice until C++20 | undefined | undefined | unsigned types always wrap; signed overflow is undefined |
| Java | `^` | −13 | −4 (`>>`), a huge positive (`>>>`) | 1: the count is taken mod 64 | 0 only by luck: it is `5 >> 36` | always, silently |
| Go | `^` | −13, written `^12` | −4 | 0 | 0 | always, silently |
| JavaScript | `^` | −13 | −4 | 1: the count is taken mod 32 | 0 only by luck: it is `5 >> 4` | everything is cut to 32 bits |
| Python | `^` | −13 | −4 | 18446744073709551616 | 0 | never; you write `& 0xFFFFFFFF` |
| this language | `⊕` | −13 | −4 | 18446744073709551616 | 0 | where you write `mod 2ⁿ` |

Python is the nearest relative: its integers are unbounded, its bit operations work on the
infinite numeral, and a Python programmer who wants 32-bit wrapping writes `& 0xFFFFFFFF`
exactly as you write `mod 2^32`. The difference is the cost. Python really does compute the
104-bit product and then cut it down. Here the same source compiles to the single machine
multiply, because the compiler can prove the high bits are never looked at.

So the position is the one [chapter 5](integers.md) took, carried one step further. The meaning is the
mathematical one, with no width in it. The width is something you state, once, where it
matters. And the machine's fast, narrow, wrapping instruction is what runs, wherever a proof
says it computes that meaning.

## Numbers with a point

*For [chapter 7](numbers.md).*

| | Oroboros | C, Java, JavaScript, Python | Go |
|---|---|---|---|
| the literal `0.1` | one tenth | the double nearest to one tenth | one tenth as a constant; a double once stored in a variable |
| `0.1 + 0.2 == 0.3` | true | false | true for constants, false for variables |
| mixing an integer and a fraction | allowed; integers are numbers | converted silently to a double | a compile error without a conversion |
| `1 / 3` on non-integers | written `÷`, and it is one third | 0.3333333333333333, silently | 0.3333333333333333, silently |
| exact decimals | the default | a library: `BigDecimal`, `decimal.Decimal`; allocated objects, slower | a library |
| rounding a half | you say; ties-to-even by default | differs by language and by function | away from zero (`math.Round`) |
| overflow of a double | must be proven impossible | becomes infinity | becomes infinity |
| `float` | a set inside the doubles; a value enters it by a `round` that is written | a type; a double given for one is narrowed silently | a type, `float32`; a conversion is written, its rounding is not |
| 0 ÷ 0 | the divisor must be proven nonzero | NaN, which is not equal to itself | NaN |

Three notes on that table.

Go's constants are the nearest relative: Go computes constant expressions exactly, so
`0.1 + 0.2 == 0.3` is true there too, until the values are stored in variables. This language
extends that idea from constants to every value whose denominator it can track.

"Differs by function" is literal. Python's `round(2.5)` is 2 (ties to even) and JavaScript's
`Math.round(2.5)` is 3; `Math.round(-2.5)` is −2 (a half goes *up*, toward +∞), where C's
`round(-2.5)` is −3 (away from zero). Four functions called "round", three rules.

Java's `BigDecimal` is a library of decimals and not of fractions: `new BigDecimal(1).divide(new
BigDecimal(3))` throws an exception, "non-terminating decimal expansion", unless you pass a
rounding mode. Here one third is a number like any other.

## Text

*For [chapter 8](text.md).*

| | a string is | `length` counts | `s[i]` gives | can hold ill-formed text? |
|---|---|---|---|---|
| Oroboros | a sequence of Unicode scalar values | not in the language | not in the language | no |
| C | bytes up to the first 0 | bytes (`strlen` walks them) | a byte | yes |
| Go | bytes, by convention UTF-8 | bytes | a byte | yes |
| Java, JavaScript, C# | UTF-16 units | UTF-16 units | a unit, maybe half a character | yes, a lone surrogate |
| Python 3 | code points | code points | a code point | yes, a lone surrogate |
| Rust | bytes, always valid UTF-8 | bytes | a compile error | no |
| Swift | graphemes | graphemes, by walking the string | a grapheme, by a special index type | no |

Rust is the nearest relative. Its strings are guaranteed well-formed, and `s[0]` on a string
does not compile there either, for the reason given here: there is no one right answer, so
the programmer is asked which they mean (`.bytes()`, `.chars()`).

Swift went the other way and chose the answer a person would give, graphemes, and paid for
it: counting is a walk of the whole string, and the answer can change when the operating
system updates its Unicode tables.

Python 3 counts code points and so nearly agrees with this chapter's "character", except that
it lets the hole in: `'\ud83d'` is a Python string, and writing it to a file raises an error
far from where it was made.

## Tuples and variants

*For [chapter 11](data.md).*

| | "and" | "or" | must a choice cover every case? | "nothing" |
|---|---|---|---|---|
| Oroboros | tuple | variant | yes, or `else` | `'none`, a case you must handle |
| C | `struct` | `enum` plus `union`, tag kept by hand | no | `NULL`, any pointer |
| Go | `struct`, multiple results | constants, or an interface | no | `nil`, any pointer or interface |
| Java | class, `record` | `enum`; `sealed` types since 17 | in a `switch` over a sealed type | `null`, any reference |
| TypeScript | object | union of object types with a `kind` field | if you ask for it | `null` and `undefined`, declared |
| Rust | tuple, `struct` | `enum` | yes | `Option`, a case you must handle |
| Haskell, ML | tuple, record | `data` | a warning | `Maybe` |

Rust is the nearest again: its `enum` and `match` are this chapter, and `Option<T>` is
`'some`/`'none`. The difference is in what remains afterwards. Rust lays an `enum` out in
memory, a tag and a union of the payloads. Here it has no layout inside the program at all:
it is nothing where its tag is known and a few local integers where it is not, at the price of
the restrictions in 11.12: no recursion, and nothing stored except in tables.

C has every ingredient and none of the guarantees: an `enum` for the tag, a `union` for the
payloads, and a comment asking you to check the tag before reading the union.

## Records

*For [chapter 13](records.md).*

| | a record is | a field the type lacks | update | two types, same fields |
|---|---|---|---|---|
| C | a `struct`, laid out in declaration order | refused | assignment, in place | different types |
| Go | a `struct` | refused | assignment, in place; a copy if passed by value | different types |
| Java | a `record` class (since 16) or a class | refused | none for `record`: a new one, by hand | different types |
| JavaScript | an object, a dictionary | `undefined`, at run time | in place, or `{ ...r, x: 5 }` | the same, nobody checks |
| TypeScript | an object, typed by its shape | refused | `{ ...r, x: 5 }` | the same type |
| OCaml, F# | a record | refused | `{ r with x = 5 }` | different types, and the field name picks one |
| Elm | a record | refused | `{ r \| x = 5 }` | the same type |
| TLA+ | a function on its labels | refused | `[r EXCEPT !.x = 5]` | the same set |
| here | a function on its labels, erased into its parts | refused, before it runs | `r with { x : 5 }` | the same set |

The shared word is *with*: OCaml and F# have the same `{ r with x = 5 }`, and TLA+'s `EXCEPT` is
the same operation, written as the mathematics writes it.

**Nominal or structural.** C, Go, Java, OCaml and F# make two record types with the same fields
different, by name. That catches a `Celsius` passed where a `Fahrenheit` was meant, if you wrote
both as types. TypeScript, Elm and this language make them the same, which means a program never
converts between two identical definitions, and a function asks only for what it reads ([§13.4](records.md#the-order-is-not-part-of-it)).
The `Celsius` mistake is caught here another way: by a claim on the range, [chapter 5](integers.md), or by keeping
different quantities in different labels.

**More than was asked.** In 1984 Luca Cardelli wrote down a rule that many languages with typed
records follow today: a record with more fields may stand wherever one with fewer is expected. In
that reading a record type is *open*: `{ width, height }` means "at least these". TypeScript reads
its object types so, with one exception that shows the rule's cost: a record written out in full at
the call is checked for fields nobody asked for, because there an extra one is nearly always a
misspelling. TLA+ reads the other way: its set of records `[width : Int, height : Int]` holds the
records with exactly those two fields. This language takes TLA+'s reading for the set, so that a
set of records means one thing, and gets the convenience back at the call, where a larger record is
cut.

**In place, or a copy.** C and Go update a field in place. That is fast, and it is also how one part
of a program changes a value another part is still looking at. Here `with` always means a new
value, and the compiler is the one who decides, by the laws of [§13.6](records.md#four-laws), when nothing needs copying.
[Chapter 18](state.md) shows a record that *is* changed in place, in a `var`, where the language can see
nobody else is looking.

## `loop`

*For [chapter 9](loop.md).*

| | repetition | what changes | may leave from the middle? | is stopping checked? |
|---|---|---|---|---|
| Oroboros | `loop` / `again` | nothing; variables are rebound together | yes: any arm without `again` | proven where possible, and counted |
| C, Java, Go, JavaScript | `while`, `for` | variables are assigned, one at a time | `break`, `return` | no |
| Python | `while`, `for … in` | assignment | `break` | no |
| Scheme, Haskell, ML | a function calling itself | nothing | it is a function's result | no (Haskell, ML); proper tail calls are guaranteed in Scheme |
| Clojure | `loop` / `recur` | nothing; rebound together | yes | no |
| Rust | `loop`, `while`, `for` | assignment, checked by the borrow rules | `break` with a value | no |
| Coq, Agda, Lean | recursion on a shrinking argument | nothing | — | **required**: a function that is not proven to stop is refused |

Clojure's `loop` and `recur` are the same construct as this chapter's, for the same reason:
its host, the JVM, cannot make a self-call free, so the language gives the free kind its own
keyword and refuses it anywhere but last. Scheme's "named `let`" is the ancestor of both.

The proof assistants at the bottom take the other road on Turing's theorem: every function
*must* come with a proof that it stops, and the price is that some ordinary programs need a
real mathematical argument before they compile. This language sits between them and the
rest: it proves what it can, lets the program run either way, and tells you the score. Only where
a *claim* rests on a loop must the loop be proven to stop ([chapter 52](induction.md)).

## Tables

*For [chapter 14](tables.md).*

| | a position outside the table | where the check happens | a chain of maps | the first position |
|---|---|---|---|---|
| Oroboros | the program is refused | when compiling | one loop, always | 0 |
| C, C++ | reads or writes other memory | never | what you write by hand | 0 |
| Go | panic | at run time, each access | what you write by hand | 0 |
| Java, C# | exception | at run time, each access | streams: objects per stage | 0 |
| Python | exception; negative counts from the end | at run time | a new list per stage, or generators | 0 |
| JavaScript | `undefined` | none | a new array per `.map` | 0 |
| Rust | panic, or `get` returns an `Option` | at run time, removed where the compiler can | iterators: usually one loop | 0 |
| Haskell | exception | at run time | one loop where the rules fire | 0 |
| Fortran, Lua, MATLAB | varies | varies | varies | 1 |

Rust is the nearest again: `t.get(i)` returning `Option` is this chapter's `maybe`, and its
iterators are fused by construction. The difference is that `t[i]` in Rust still compiles
with an unproven index and checks at run time.

The table-as-function idea is from the mathematical specification languages (Z, TLA+), and
the rule that takes no memory until needed is from APL (1962) and its descendants.

## State

*For [chapter 18](state.md).*

| | a changeable variable | two names for one changeable table | may a function alter its caller's table? | when does a table stop changing? |
|---|---|---|---|---|
| Oroboros | `var`, and it is a notation for new names | the second is the old contents, unreadable after a write | only one lent `inout` | when its scope ends |
| C, Go | every variable | allowed | yes, through a pointer or slice | never |
| Java, Python, JavaScript | every variable | allowed, and the default | yes, always | never (`final`/`const` protect the name, not the contents) |
| Rust | `let mut` | refused while one can write | only through `&mut`, which is exclusive | when no `mut` name is left |
| Haskell | none; state is threaded or put in `ST` | cannot arise | no | at once |
| Clojure | none; "transients" for building | refused for transients | no | when made `persistent!` |

Rust is the nearest relative for the fourth chapter running. Its rule is "any number of
readers, or exactly one writer, never both", checked by the *borrow checker*; `&mut` is this
chapter's `inout`, and the thing it refuses is [§20.1](lending.md#one-name-that-writes)'s alias. Rust tracks this for every
value through the whole program, with lifetimes. Here the rule is narrower and needs no
annotations beyond the one word: a buffer is written through one name, in one scope, and then it
is frozen.

Clojure's transients are the closest match for [§19.2](buffers.md#freezing): build in place under one owner, then
freeze, and the freeze is free.

The idea that a buffer may be updated in place *because* nothing else can see it is from the
language Clean (1987), under the name *uniqueness*, and the theory behind it is linear logic,
which [chapter 34](effects.md) met: a thing that must be used exactly once.

## Failures

*For [chapter 23](failures.md).*

| | a failure is | passing it on | can it be silently dropped? | giving up |
|---|---|---|---|---|
| Oroboros | a value: a variant with a `success` case | `try` | no (`relevant`); `ignore` to mean it | `expect … else "why"` |
| C | a special return value, or `errno` | by hand | yes, and usually is | `abort`, `assert` |
| Go | a second result, `err` | `if err != nil { return err }` | yes: `_ =`, or just not naming it | `panic` |
| Java | an exception; some must be declared | automatic, invisible | no, but `catch (Exception e) {}` | an unchecked exception |
| Python, JavaScript | an exception | automatic, invisible | by an empty `except` / `catch` | let it propagate |
| Rust | a value: `Result<T, E>` | the `?` operator | a warning (`#[must_use]`) | `.expect("why")`, `.unwrap()` |
| Haskell | a value: `Either e a` | `>>=`, `do` | yes | `error` |
| Zig | a value: an error union | `try` | no | `catch unreachable` |
| Erlang | a tagged tuple, or an exit | pattern match | by matching loosely | let it crash; a supervisor restarts |

Rust is the nearest relative again, for the fifth chapter. Its `Result`, its `?` (this
chapter's `try`) and its `.expect("…")` are the same three ideas, and its `#[must_use]` is
`relevant` as a warning where here it is a refusal. Rust also has `.unwrap()`, an `expect`
with no reason given, and experienced Rust programmers will tell you to avoid it.

Go made the choice this chapter makes, that errors are values and exits are visible, and
stopped one step short: nothing in Go makes you look at the `err`, and the pass-it-on line
is written out every time.

Java's *checked exceptions* (1995) were the first serious attempt to put failure in the
header. They are widely disliked, mostly because the header became a list every caller had
to copy or swallow. The value-and-`try` design gets the same honesty with less ceremony: the
failure is part of the result's set, and a caller that does not care about the details
passes it on with one word.

## Proofs

*For [chapter 46](proofs.md).*

| | what can be stated | who checks | when | if it cannot be shown |
|---|---|---|---|---|
| Oroboros | sets, ranges, linear relations, `∀` and `∃` over them, and functions defined by recursion ([chapter 52](induction.md)) | the compiler's own procedures | compiling | refused; add a fact, a proof, a test or `-checked` |
| C, Go, Java | coarse types | a type checker | compiling | n/a: finer facts cannot be stated |
| Eiffel, and `assert` anywhere | any condition | the running program | at run time | the program stops |
| Ada SPARK, Dafny, Why3 | any formula | an external theorem prover (SMT) | compiling | a timeout or "unknown"; add annotations |
| Liquid Haskell, F* | types refined by formulas | an SMT solver | compiling | the same |
| Rust | types, ownership, lifetimes | the compiler | compiling | refused for ownership; bounds are checked at run time |
| Coq, Lean, Agda | anything | a small trusted kernel | compiling | you write the proof yourself |

The nearest relatives are in the fourth and fifth rows: languages where a claim is a
formula and a machine proves it. They state more than this language can (sets and sequences
as values of a proof, properties of linked structures), and they pay with an external
solver whose answers depend on its version and its time limit. A proof that went through
yesterday can time out today.

This language chose the other side of that trade. It decides a smaller class of statements,
with procedures that are part of the compiler, always finish and give the same answer every
time. What it cannot decide it says so, in a message that lists what it knew.

The idea that a type can be a set with a formula attached, checked by a decision procedure,
is called *refinement types* and dates from 1991 (Freeman and Pfenning). The procedure for
linear integer arithmetic that the compiler's is checked against is William Pugh's *Omega
test* (1991), a descendant of Fourier's.

## Induction

*For [chapter 52](induction.md).*

| | a function only proofs use | a theorem | who finds the steps |
|---|---|---|---|
| Oroboros | a `fn` that calls itself | a `fn` that answers `()` and has an `ensure` | you, and the compiler fills in the arithmetic |
| Dafny | `ghost function` | `lemma` | you, and a solver fills in what it can |
| Coq, Lean, Agda | any function | a theorem, proven by a term or tactics | you, every step checked by a small kernel |
| SPARK | a ghost function | a ghost procedure | you, and several solvers |
| C, Go, Java | a comment | a comment | nobody |

Dafny (Rustan Leino, 2009) is the nearest, and a reader of it will find this chapter familiar. Dafny has a
word for each column. Here both are `fn`, and what a definition is can be read off it: one that calls itself is
never run, and one that answers `()` has nothing to run for. The other difference is what fills the gaps. Dafny hands them to a general solver, which can do more and may, on another day or
another version, do less. Here the steps between two `assert`s are linear arithmetic, a table's reads, a
definition's equation and multiplying out, always the same way. You may have to write more steps. Once it is
proven it stays proven.

In the last row the theorem is there too. Every loop anyone has ever trusted had an invariant, and every
recursive definition a meaning. They were in somebody's head.

## A function for every set

*For [chapter 61](every-set.md).*

Every language with records has met [§61.1](every-set.md#the-same-line-again), and there are four answers in use.

**The programmer writes it, each time.** C, as told above, and for many years Java: a method
`toString` on every class, written by hand or by the editor. A
Java object that has none prints as its class's name and a number, such as `Person@1b6d3586`,
which has disappointed every Java programmer once.

**The compiler writes it, for a few functions it knows.** Haskell has had `deriving` since its
first report in 1990: after a type's declaration, `deriving (Show, Eq)` asks the compiler for a
function that prints its values and one that compares them. It is free and it is right. The list
of functions is the compiler's, and JSON is not on it.

**The value is asked what it is, when the program runs.** Java's reflection, Python, and Go's
`fmt`: `fmt.Printf("%+v", p)` prints `{Name:Ada Born:1815}` for a struct it has never been told
about, by reading a description of the type that the program carries with it. Any function can be
written this way. It costs time at every call, and the mistakes come out when the program runs:
Go's `fmt.Printf("%d", "Ada")` compiles, and prints `%!d(string=Ada)`.

**A function is written by the shape of the type, and made while compiling.** This is the answer
here. It was worked out for Haskell in the 1990s: Patrik Jansson and Johan Jeuring's PolyP in
1997, and Ralf Hinze's paper of 2000, which gave the form used in this chapter: a function is
said for the simple types, for pairs and for alternatives, and from that it is known for every
type. Rust reaches the same place by another road, with `#[derive(…)]`: a program that reads the
declaration of a type and writes the function, which is how its libraries for JSON work.

What differs here is small. The thing in the `case` is a set, so an arm can be `0..255`, and the
function is an ordinary one with an ordinary header, whose claims are proven for each set it is
used at.

## Notations

*For [chapter 63](notations.md).*

**Strings, checked when the program runs.** This is what nearly everyone does. A regular
expression in Go or Java or Python is a string handed to a function, and a mistake in it is an
error, or a crash, the first time that line runs. Go's library has a function whose name admits
the arrangement, `MustCompile`: it stops the program if the pattern is wrong.

**One notation the compiler was taught.** C's `printf("%d items", n)` takes a string in a small
language of its own, and C compilers learned to read that one string and compare it with the
arguments. It works well and it is one notation, built into the compiler by its authors.

**A separate tool.** yacc and its descendants, and the tools that turn a database's queries or a
network's message formats into code. The notation is checked before the program is compiled,
which is right, by a second program with its own files, versions and error messages.

**Macros.** Lisp, and later Rust and others, let a program define new syntax: code that receives
a piece of the program and returns another piece. It is the most powerful answer and the
hardest to live with, because the result is code, and a reader must know what each macro expands
to before they can read the page.

A notation here is deliberately less than a macro. It receives text and returns a *value*: a
number, a table, a grammar. Where it asks for the program's expressions ([§64.3](grammars.md#a-block-that-uses-the-program-s-names)), it is given their
values and never their names. It cannot make new control flow or bind a name, and the words around
it mean what they always mean. What it shares with the compiler's own constructs is the two
things that matter for text in another language: it is read while compiling, and what is wrong
with it is said where it stands.

## State machines

*For [chapter 55](machines.md).*

| | what you write | how it is checked | is it the program that runs? |
|---|---|---|---|
| Oroboros | the machine, as functions; claims on their headers | invariants proven; a search you write, run while compiling | yes |
| TLA+ (Lamport) | a specification in mathematics: a first state, a step relation, properties in temporal logic | TLC visits every state of a small instance; TLAPS checks written proofs | no: the program is written separately |
| SPIN (Holzmann) | a model in its own language, Promela | visits every state; properties in temporal logic | no |
| Alloy (Jackson) | relations and constraints | a solver searches all instances up to a size | no |
| tests | the program | the runs you thought of | yes |

The tools in the middle of the table are far ahead on what can be *said*: fairness, "eventually",
"until", many processes at once, sets and sequences of any size as a state. This chapter's method
says less. What it has that they do not is the last column. The `step` that was proven is the
`step` in the binary, so there is no second text to drift away from the first.

## Targets

*For [chapter 65](targets.md).*

Calling code written in another language is called a **foreign function interface**, and
every language has to have one, because the operating system is foreign to all of them.

| | how a host function is described | who checks the description | one source, several hosts? |
|---|---|---|---|
| Oroboros | a header with sets, `where` and `pure`, and host text | nobody: it is the trusted base | per-target files providing one name |
| C | a prototype in a header file | the linker, loosely | `#ifdef` |
| Java (JNI), Python (ctypes), Go (cgo) | a signature and glue code | nobody; a mistake is a crash | separate glue per platform |
| Rust | an `extern` block; every call is `unsafe` | nobody; `unsafe` marks the spot | `#[cfg(...)]` |
| TypeScript | a `.d.ts` declaration file | nobody: it is believed | n/a: one host |
| Kotlin Multiplatform | `expect` in common code, `actual` per platform | the compiler checks they match | yes: exactly this |
| Java, C# | not needed: one virtual machine | the VM vendor | by having only one host |

Two of those rows are close relatives.

TypeScript's declaration files are this chapter's [§66.1](declarations.md#a-declaration-is-believed). A `.d.ts` file states the types of
a JavaScript library that was written without any, the compiler believes it, and a wrong
one makes the type checker confidently wrong. The TypeScript community's answer is the
same as this project's: write them carefully, keep them in one known place, and test them
against the real library.

Kotlin Multiplatform's `expect` and `actual` are [§65.4](targets.md#one-name-several-hosts): declare a name once, provide it
per platform. The difference here is that the provided thing may be one line of host text,
with no wrapper function left at run time. `io.print_line("hello")` on Go *is*
`fmt.Println("hello")`, and nothing stands between them.

Java took the opposite road, and it is the famous one: define one virtual machine, run it
everywhere, and let every program be portable by having only one host to be portable to.
It works, and the price is that a Java program is a guest on every system it runs on. It
cannot be a Go library, or a browser module, or a Windows executable with no runtime. This
language's bet is the other way round: be a native of each host, and compute, program by
program, which hosts a given program is native to.

## A target of your own

*For [chapter 70](printer.md).*

**Most compilers have their printers inside.** GCC has had a new machine described in files of
its own since the 1980s, which was a large part of why it spread, but those files are read when
GCC itself is built. LLVM's backends are C++ in LLVM's tree. A new target for either is a change
to the compiler, reviewed by its owners, and shipped in its next release.

**Writing another language is the old way round that.** Cfront wrote C. So, since, have compilers
for Eiffel, for Scheme, for Haskell in its first years, and Nim does today. Many languages reach
the browser by writing JavaScript. In each case the "printer" is the whole compiler, and the
language underneath is treated as a machine.

**A text in the middle that anyone may read** is UNCOL's idea, and LLVM's IR is the nearest thing
to it that was ever widely used: many languages write it, and many tools read it. What is
different here is which side of the text the proof is on. The ranges, the `exact`, the loop that
`ends` are in the text because they were proven, and a printer may lean on them.

And the printer is a program in the language it prints. That is why the title of this chapter is
honest: making a target takes this book, a file of declarations, and a few hundred lines.

## Memory

*For [chapter 72](memory.md).*

| language | who may write | reading too late | giving back |
|---|---|---|---|
| C | anyone with the address; `const` and `restrict` are promises nobody checks | possible, and the usual source of the faults [§72.1](memory.md#a-value-that-changed) counted | by hand: `free` |
| Go, Java, JavaScript | anyone with a reference | not possible for memory; possible for *contents*, as [§72.1](memory.md#a-value-that-changed) and a scanner's bytes show | a collector |
| Rust | one writer or many readers, checked; how long a borrow lasts is part of a function's type | refused by the compiler | where the owner goes out of scope |
| Haskell | nobody: values do not change | not possible | a collector |
| this language | nobody, for a table; one scope, for a buffer; the host, for a window | refused by the compiler, naming the call | a collector where the host has one; at the last use where it has none |

The row that is nearest is Rust's, and the difference is where the knowledge is written. Rust
puts it in the types of your own functions, and you write and read it there. This language reads
your functions' bodies and asks you to write it once, where it cannot read: on a host's
declaration.

## Calling C

*For [chapter 75](c.md).*

| | a C function is declared | a struct | a pointer and a count | an out-parameter | a callback |
|---|---|---|---|---|---|
| C | by `#include`, the prototype | the struct | two arguments, unrelated | a pointer, by hand | a function pointer |
| Go | cgo, or `syscall` with every argument a `uintptr` | a Go struct, laid out by hand to match | `unsafe.Pointer(&b[0])`, `uintptr(len(b))` | `uintptr(unsafe.Pointer(&n))` | `syscall.NewCallback` |
| Rust | `extern "C"`, or generated from the SDK (`windows-sys`) | `#[repr(C)] struct` | `b.as_ptr(), b.len()` | `&mut n` | `extern "C" fn` |
| C# | `[DllImport]`, P/Invoke | `[StructLayout]` | an array, marshalled | `out int n` | a delegate, marshalled |
| Java | Panama's `Linker`, or JNI in C | a `MemoryLayout`, by hand | a `MemorySegment` | a segment for one value | an upcall stub |
| Python | `ctypes` | `ctypes.Structure` | `(c_char * n).from_buffer(b)` | `byref(n)` | `CFUNCTYPE` |
| here | by its prototype, in its header's module, checked against the SDK | a record and its C layout, checked against the C compiler | one table | a result | a `fn` at a field whose set is a callback's |

Rust's `windows-sys` is the nearest: it is generated from the same SDK metadata, so its prototypes
cannot drift from Microsoft's. The difference is what happens at the call. There, `b.as_ptr()` and
`b.len()` are two values that the programmer keeps in agreement, inside `unsafe`. Here they are one
value, and there is no `unsafe`: every shape a pointer may take is one the compiler can check.
