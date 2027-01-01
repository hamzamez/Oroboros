# What is not built, and the decisions

For each chapter, in the book's order: what is not in the language or is not built yet, and the decisions
behind what is, each with what was rejected. Each part closed its chapter until 2027-01-01. A chapter's
body links to no decision; this page is where they are.

## A tour

| you may look for | |
|---|---|
| `return`, `break`, `continue`, `for`, `while` | a block's last expression; `loop` and `again` ([§1.3](tour.md#a-block-s-value-is-its-last-expression), [§1.7](tour.md#one-loop-and-no-recursion)) |
| recursion | refused; a `loop` ([§1.7](tour.md#one-loop-and-no-recursion)). A claim's own functions, which never run, may recur ([chapter 20](induction.md)), and a function given a set may call itself at a part of the set ([chapter 21](every-set.md)) |
| `null`, `nil`, `undefined` | a variant: `'some(v)` or `'none` ([§1.8](tour.md#state-and-tables)) |
| exceptions, `try`/`catch`/`finally` | a failure is a value ([§1.10](tour.md#a-failure-is-a-value)) |
| integer overflow, `int32`, `uint8`, `BigInt`, casts | `Int` is ℤ; a range is a set, proven ([§1.4](tour.md#a-type-is-a-set), [§1.5](tour.md#an-integer-is-an-integer)) |
| implicit conversions, truthiness | none: an `if` takes a `Bool` |
| `NaN`, `Infinity`, `-0` | none: a number is a number ([§1.5](tour.md#an-integer-is-an-integer)) |
| an `assert` that runs | a claim, proven when compiled ([§1.4](tour.md#a-type-is-a-set)), or tested under `-checked` ([§1.13](tour.md#modules-and-the-host)) |
| generics, `<T>`, interfaces, traits | a definition is run where it is called, with what it is given ([§1.6](tour.md#functions-vanish-unless-the-compiler-keeps-one)) |
| classes, methods, inheritance, `this` | functions in modules; data is tables, tuples, records and variants |
| closures at run time | refused; a λ a host applies during its call is allowed ([§1.6](tour.md#functions-vanish-unless-the-compiler-keeps-one)) |
| mutable arrays, shared mutable state | `var`, local to a block ([§1.8](tour.md#state-and-tables)) |
| macros, annotations, pragmas, doc comments | none; a comment is erased and means nothing. A notation reads a block of text and answers a value ([§1.13](tour.md#modules-and-the-host)) |
| raw strings, a grammar in a file of its own | a notation: `text #{ … }#`, `peg { … }` ([§1.13](tour.md#modules-and-the-host)) |
| a string library (split, upper, format) | the host's, by name ([§1.13](tour.md#modules-and-the-host)); the language's own are `++`, `string_of` and `decimal` |
| operator overloading | none |
| a garbage collector or runtime of its own | none ([§1.1](tour.md#hello)) |

Specified and not built, so not in this chapter: handlers on `try` and a function a host returns.
Built, and not in this tour: many things at once, as processes that share nothing and send each
other messages, which is [chapter 28](processes.md).
[spec/j.md](../spec/j.md)'s status table is the exact list, and
[not-built.md](../decisions/not-built.md) the decisions' open items.

The decisions behind this chapter, for a reader who wants the argument and what was rejected:
a language that lives on its hosts ([ADR 0001](../decisions/0001-parasite-model.md)) and which
hosts ([ADR 0039](../decisions/0039-the-targets-are-go-windows-android-and-the-browser.md));
types as sets ([ADR 0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md));
`Int` as ℤ ([ADR 0026](../decisions/0026-an-int-is-an-integer.md),
[0147](../decisions/0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md)),
its constants ([0156](../decisions/0156-an-integer-constant-is-an-element-of-z.md),
[0157](../decisions/0157-a-constant-of-z-is-the-hosts-own.md)) and its representation chosen from
what is proven ([0079](../decisions/0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md));
exact numbers ([0086](../decisions/0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md),
[0188](../decisions/0188-the-numeric-sort-is-the-field-q.md));
staging as running the program ([0203](../decisions/0203-staging-is-evaluation.md)) and an
entry point stating its sets ([0206](../decisions/0206-an-entry-point-states-its-sets.md));
definitions kept as functions ([0113](../decisions/0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md),
[0214](../decisions/0214-legality-per-instance-representation-per-shape.md));
no recursion and one loop ([0014](../decisions/0014-recursion-is-not-in-the-language.md),
[0015](../decisions/0015-loop-and-again.md));
wrapping as `mod 2ⁿ` ([0082](../decisions/0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md));
`pub` and `export` ([0078](../decisions/0078-a-modules-interface-is-what-it-marks-pub.md)).

---

Next: [`fn`](fn.md), and how staging does all of this. From there the book goes one brick at a
time, each chapter using only what the ones before it introduced; [the book's README](README.md)
lists the chapters and says which are written.

## `fn`

Nothing this chapter teaches is waiting to be built. One limit stated above is deliberate and one
is open: a function the *host* returns to the program, to be applied later, is specified and not
built ([ADR 0053](../decisions/0053-the-arrow-is-a-claim-on-a-host-parameter.md)).

The decisions behind the chapter, each with what was rejected: integer constants are exact at any
size ([ADR 0156](../decisions/0156-an-integer-constant-is-an-element-of-z.md)) and computing ahead
of time never changes an answer ([0009](../decisions/0009-staging-preserves-results.md)); staging
is the compiler running the program ([0203](../decisions/0203-staging-is-evaluation.md)), and a
line owes what it says where it says it
([0204](../decisions/0204-a-line-owes-what-it-says-where-it-says-it.md)); an entry point states
its sets ([0206](../decisions/0206-an-entry-point-states-its-sets.md)); binders
are named apart in what staging leaves
([0036](../decisions/0036-a-residuals-binders-are-named-apart.md)); no binder takes one of the
language's own names
([0159](../decisions/0159-no-binder-binds-a-symbol-of-the-languages-signature.md)); work stays where
it was written ([0071](../decisions/0071-work-stays-where-it-was-written.md)); a statement whose
value is a function is refused
([0116](../decisions/0116-a-statement-whose-value-is-a-function-is-refused.md)); a claimed λ is a
definition ([0158](../decisions/0158-a-claimed-lambda-is-a-definition-with-a-name-of-its-own.md));
functions the host calls
([0143](../decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md),
[0133](../decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md)).

---

Next: [definitions](def.md), what it means to give a term a name.

## Definitions

Everything in this chapter is built. What it leaves open is a matter of where, not whether: only
the windows targets keep a definition as a function today, since only their output is
printed with functions of the compiler's own; Go, JavaScript and Java copy every definition.

The decisions behind the chapter, each with what was rejected: a file is a set of declarations
([ADR 0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md)) and
a definition is a named λ ([0051](../decisions/0051-a-definition-is-a-named-lambda.md)); no module
defines one of the language's own names, and no binder takes one
([0159](../decisions/0159-no-binder-binds-a-symbol-of-the-languages-signature.md),
[0160](../decisions/0160-the-language-signature-is-the-names-the-language-interprets.md)); a
program and its target share only the language's names
([0161](../decisions/0161-a-program-and-its-target-share-only-the-language.md)); recursion is not
in the language ([0014](../decisions/0014-recursion-is-not-in-the-language.md)) and `loop` is
([0015](../decisions/0015-loop-and-again.md)); a definition may be kept as a function where that
changes nothing
([0113](../decisions/0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md),
[0102](../decisions/0102-factoring-never-changes-an-answer-or-a-verdict.md),
[0214](../decisions/0214-legality-per-instance-representation-per-shape.md)). Shadowing without a
warning is argued in [def.md §11](../spec/def.md).

---

Next: [modules](modules.md), how a name in another file is reached.

## Modules

Not built, and not designed: separate compilation, versions, and fetching a module from anywhere
but the search path ([§4.11](modules.md#what-a-module-is-not)). One rule is built and not taught above because a program meets it only
when writing a library for several targets: a `provides TARGET MODULE { … }` block is read only
from a file in that module's own package, the first segment of its path
([ADR 0184](../decisions/0184-a-fragment-is-its-packages.md)).

The decisions behind the chapter, each with what was rejected: modules are resolved before
staging ([ADR 0011](../decisions/0011-modules-add-nothing-to-the-reducer.md)); a module's
interface is what it marks `pub`, and `export` is the host's
([0078](../decisions/0078-a-modules-interface-is-what-it-marks-pub.md)); a file is a module and a
declaration a header and a body
([0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md)); a
block in a library file is its child
([0166](../decisions/0166-a-block-in-a-library-file-is-its-child.md)); a block's definitions end
with it ([0271](../decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md));
a host module keeps its
host's path ([0025](../decisions/0025-a-module-path-is-the-hosts.md)); a name is looked up from
where it is written ([0326](../decisions/0326-the-library-leaves-next.md)); a target and a library write
into one namespace ([0021](../decisions/0021-declarations-are-theories.md),
[0002](../decisions/0002-capability-graph.md)).

---

Next: [choice](choice.md), the first piece of data: a value that is one of two, and what a
program does with it.

## Choice

Not built: a guard chain's dead arm is not refused. `wrong_order` in [§5.8](choice.md#more-than-two-ways) compiles though two of
its arms can never be taken; the rule that would refuse it is decided for a `case` on patterns
([ADR 0162](../decisions/0162-a-pattern-is-a-subset-and-the-arms-a-partition.md), [chapter 11](data.md)) and
is owed for guards.

The decisions behind the chapter, each with what was rejected: booleans and `if` are the
language's ([ADR 0017](../decisions/0017-booleans-are-in-the-language.md)); one grammar of arms
for choice and iteration, the last arm `else`
([0056](../decisions/0056-the-surface-is-d-or-j-and-its-choice-and-iteration.md)); equality is the
diagonal of each kind of value ([0186](../decisions/0186-equality-is-the-diagonal.md)); the order
on text and tables is the library's
([0187](../decisions/0187-utf-8-is-an-isomorphism-and-the-order-is-its-pullback.md)); an operation
owes its domain where it is used, as `/` owes a divisor that is not zero
([0088](../decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md)).

---

Next: [effects](effects.md), what it means for an expression to *do* something, and why that
is the one thing staging may not move.

## Effects

Not built, by decision: an effect in a type. No header of a definition says "this does not
print", and none is planned. The one checked use of the word outside a target's file is a
parameter that must be a pure function
([ADR 0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md)).

The decisions behind the chapter, each with what was rejected: effects are a condition on
what the compiler may rearrange and not a form ([ADR 0010](../decisions/0010-effects-as-structural-rules.md), whose
"Why not" is the case against effect types); work stays where it was written
([0071](../decisions/0071-work-stays-where-it-was-written.md)) and a line owes what it says there
([0204](../decisions/0204-a-line-owes-what-it-says-where-it-says-it.md)); a fold is an equation between pure
terms ([0114](../decisions/0114-a-fold-is-an-equation-between-pure-terms.md)); a top-level constant
is a value
([0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md)); a
statement whose value is a function is refused
([0116](../decisions/0116-a-statement-whose-value-is-a-function-is-refused.md)).

---

Next: [chapter 7](integers.md), Integers. Part I was about how a program is run before its inputs exist; part II
is about what it computes with, starting with the numbers that have been standing in the examples
since [chapter 1](tour.md).

## Integers

Not built, each waiting for a program that needs it:

- **An integer of any size at a Windows export.** A C caller has no such type, so an exported
  parameter that is any integer is refused there, and the format a library would hand one to C in
  (digits and a count, or text) is undecided. [Chapter 27](c.md) [§27.10](c.md#your-own-functions-called-from-c).
- **On JavaScript**, the unsigned word as two halves does not yet divide by a small constant or
  shift by a variable, outside a `mod 2^64`; those values are `BigInt`s, correct and slower.
- **A dead guard** is not refused ([chapter 5](choice.md)).

The decisions behind the chapter, each with what was rejected: an `Int` is an integer
([ADR 0026](../decisions/0026-an-int-is-an-integer.md)), at an entry point too
([0147](../decisions/0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md));
bounded by default, proven or refused ([0019](../decisions/0019-precision-by-declaration.md)); a
declared result is a claim decided at its definition
([0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md)), above the
word like any other
([0179](../decisions/0179-a-claim-above-the-word-is-decided-like-any-other.md)); a set is a claim
and the facts choose the representation
([0213](../decisions/0213-a-range-is-a-static-set-and-erased-or-refused.md): a range is a static set;
[0079](../decisions/0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md),
[0150](../decisions/0150-a-set-is-a-claim-and-rho-alone-chooses.md)); the unsigned word
([0033](../decisions/0033-an-integers-representation-is-chosen-on-the-ir.md)) and JavaScript's two
halves ([0083](../decisions/0083-a-representation-is-an-abstraction-function-chosen-by-place.md),
[0151](../decisions/0151-a-representation-holds-a-value-only-where-it-computes-its-uses.md)); the
double word ([0103](../decisions/0103-an-intermediate-above-the-word-is-computed-in-the-double-word.md),
[0149](../decisions/0149-the-double-word-is-every-hosts.md),
[0153](../decisions/0153-the-double-word-holds-a-loops-variable.md)); where intervals forget a
relation, Presburger arithmetic decides
([0148](../decisions/0148-where-the-box-forgets-a-relation-presburger-arithmetic-decides.md)); an
integer with no host bignum is the language's own digits
([0099](../decisions/0099-an-unbounded-integer-is-a-numeral-of-any-length-with-its-signed-size-last.md));
constants are exact ([0156](../decisions/0156-an-integer-constant-is-an-element-of-z.md),
[0157](../decisions/0157-a-constant-of-z-is-the-hosts-own.md)); `mod` and the power
([0182](../decisions/0182-mod-is-the-languages-definition-over-rem.md),
[0185](../decisions/0185-the-power-is-the-monoid-homomorphism-of-n-into-z.md)); an operation's
domain is its `where` ([0088](../decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md));
a header's sets are claims at each call
([0028](../decisions/0028-a-definitions-contract-is-checked-at-its-calls.md),
[0154](../decisions/0154-a-calls-sort-claim-is-decided-at-the-call.md),
[0197](../decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md)), a λ's too
([0158](../decisions/0158-a-claimed-lambda-is-a-definition-with-a-name-of-its-own.md)); an
unbounded end is omitted ([0077](../decisions/0077-an-unbounded-end-is-omitted.md)); the lexical
level, with no digit separator ([0067](../decisions/0067-the-lexical-level.md)).

---

Next: [chapter 8](bits.md), Bits. The same integers, looked at as the machine holds them: `&`, `|`, `⊕`,
shifts, and arithmetic that wraps on purpose.

## Bits

Not built: on JavaScript, a shift by a count that is not a constant is done on a `BigInt` (correct,
slower) unless it stands under a `mod 2^64`. And a rotation has no operator of its own: it is written
with two shifts as in [§8.9](bits.md#the-complement-with-a-width-and-a-rotation).

The decisions behind the chapter, each with what was rejected: wrapping is `mod 2ⁿ` on the
integers and no type, and the bit operators are the integers' own
([ADR 0082](../decisions/0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md)); a
result's set is a claim
([0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md)); the meet of
the targets' words is computed ([0026](../decisions/0026-an-int-is-an-integer.md)); JavaScript's
two halves ([0083](../decisions/0083-a-representation-is-an-abstraction-function-chosen-by-place.md),
[0151](../decisions/0151-a-representation-holds-a-value-only-where-it-computes-its-uses.md)). The
measurements of the bit operations past the word are in
[bigbits-2026-11-19](../../gauntlet/results/bigbits-2026-11-19.md) and
[split53-2026-11-21](../../gauntlet/results/split53-2026-11-21.md).

---

Next: [chapter 9](numbers.md), Numbers with a point. What 0.1 + 0.2 is, and the one operation that is
allowed to lose anything.

## Numbers with a point

Not built, each waiting for a program that needs it:

- **A format that is not inside `F64`**: decimal floating point, `float(10, 16, -383, 384)`, and
  the 128-bit binary format. Each is refused. A format inside `F64` is a set and can be rounded
  onto, and only C's `float` has a place where it is stored at its own width.
- **A literal in another base**: `num.base` makes a number from its digits in any base ([§9.4](numbers.md#division)),
  and there is no way to write one as a literal, such as a binary or hexadecimal fraction.
- **A number with a point in a map, or in a cell that a host writes**: it lives in bindings,
  parameters, a `var` and a table ([§14.6](tables.md#functions-over-tables)).
- **`sqrt`, a fused multiply-add, and the directed rounding modes onto `F64`**: only rounding to
  the nearest is realized on every target.
- **A sum or a dot product rounded once**, exactly: the terms can be held exactly, and the single
  correct rounding at the end is not an operation yet.

The decisions behind the chapter, each with what was rejected: a number is exact and `round` is
the one place precision is lost
([ADR 0086](../decisions/0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md));
the numbers are the fractions, `÷` is exact, and `fixed` names a grid
([0188](../decisions/0188-the-numeric-sort-is-the-field-q.md), with
[bases-research.md](../bases-research.md) for why a number has no base); a double is written
as its shortest decimal ([0274](../decisions/0274-a-double-is-written-as-its-shortest-decimal.md));
a format within `F64` is a set, held as a double and narrowed where it is stored
([0291](../decisions/0291-a-format-within-f64-is-a-set-held-as-a-double.md)).
The specification is
[spec/numbers.md](../spec/numbers.md).

That a set of numbers declared as a result is a claim like a range, and that a float's
negative is a float, are measured in
[numbersets-2026-12-25](../../gauntlet/results/numbersets-2026-12-25.md); findings 376 and
378 to 382 in the [index](README.md) were the float's, and are mended.
The decimal formats came with IEEE 754-2008. That the first C computed every `float` in double precision
is B. Kernighan and D. Ritchie, *The C Programming Language*, 1978, appendix A; that rounding
twice is harmless for the four operations is S. Figueroa, "When is double rounding
innocuous?", *SIGNUM Newsletter* 30(3), 1995.

---

Next: [chapter 10](text.md), Text. What a string is made of, and why its length is a harder question than
it looks.

## Text

Not built, each waiting for a program that needs it:

- **Walking a string**: a length in characters, the n-th character, a loop over characters. Text
  a program examines is bytes (`utf8_encode`, [chapter 14](tables.md)), made a `String` at the end.
- **Graphemes**, what a reader calls a character (a flag, an accented letter in two parts), and
  the rest of Unicode's tables: case, normalization, collation by language. A host's library has
  them ([§10.12](text.md#the-host-s-own-strings)).
- **Windows' text in a code page**: a C string read from one of Windows' `A` functions goes back
  to Windows as bytes, and is not turned into a `String`. Its UTF-16 text is: [chapter 27](c.md) has the
  four definitions that go between the two.
- **A regular pattern as a set of strings**, so that "a date" or "an identifier" could be a
  claim, is in the research and not in the language.

The decisions behind the chapter, each with what was rejected: a host's string is the host's,
and ours is entered by one decode
([ADR 0030](../decisions/0030-a-hosts-string-is-the-hosts.md)); UTF-8 is a one-to-one
correspondence between strings and valid bytes, and the order on strings comes from it
([0187](../decisions/0187-utf-8-is-an-isomorphism-and-the-order-is-its-pullback.md)); equality is
each kind's own ([0186](../decisions/0186-equality-is-the-diagonal.md)), and between a `String` and a
host's string it is the host's
([0283](../decisions/0283-two-values-are-compared-over-the-set-both-lie-in.md)), whose set in
JavaScript is `js.DOMString`
([0281](../decisions/0281-javascripts-string-is-javascripts.md)); text from ASCII bytes
([0095](../decisions/0095-text-from-ascii-is-the-inclusion-and-rendering-is-integers-at-every-sort.md));
a C string is a string with no character 0, and that property is proven piece by piece
([0091](../decisions/0091-a-c-string-is-the-kernel-of-the-nul-homomorphism.md),
[0163](../decisions/0163-a-list-of-c-strings-is-a-prefix-codes-concatenation.md),
[0168](../decisions/0168-a-buffer-holding-a-c-string-is-one.md)). The specification is
[spec/strings.md](../spec/strings.md).

---

Next: [chapter 11](data.md), Tuples and variants. Two values at once, and one value out of several
kinds.

## Tuples and variants

Not built, each waiting for a program that needs it:

- **A variant as an entry point's parameter** ([§11.12](data.md#what-is-not-here)): a definition takes one, an `export`
  does not yet.
- **A guard chain's dead arm** is not refused, though a pattern's is ([§11.8](data.md#a-pattern-is-a-set), [chapter 5](choice.md)).
- **Symbols**, tags that belong to no declared variant, are specified and not built.

Deliberately not in the language: a variant that contains itself, and a variant of one case
([§11.12](data.md#what-is-not-here)).

The decisions behind the chapter, each with what was rejected: a tag is a quoted symbol and a
variant a union of them ([ADR 0059](../decisions/0059-a-tag-is-a-quoted-symbol-and-collections-have-one-former.md),
[0060](../decisions/0060-j-set-operators-and-qualified-tags.md)); a variant's value at the
program's edge is its tag and one slot per kind of payload
([0042](../decisions/0042-a-variants-value-is-its-tag-and-its-slots.md)); a plain value where an
`Option` is taken
([0282](../decisions/0282-a-plain-value-given-where-an-option-is-taken-is-some-of-it.md)); a tag belongs to its own
variant's set ([0196](../decisions/0196-a-tag-is-an-element-of-its-variants-set.md)); a pattern is
a subset and the arms a partition
([0162](../decisions/0162-a-pattern-is-a-subset-and-the-arms-a-partition.md)); a variant at a
definition's parameter ([0165](../decisions/0165-a-sum-at-a-definitions-parameter-is-reduced-away.md));
a scope's value may be several values at once
([0031](../decisions/0031-a-builds-result-is-a-product.md)); what a tag carries may be a range or
any set written in place ([0247](../decisions/0247-a-payloads-set-is-the-variants-parameter.md));
a tag's several arguments are one pair, and a module's set is its definition wherever it is named
([0271](../decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md)). The specifications are
[spec/products.md](../spec/products.md) and [spec/data.md](../spec/data.md).

---

Next: [chapter 12](records.md), Records. A tuple whose parts have names.

## Records

Not built, each waiting for a program that needs it:

- **A zero for a record with a table in it**: only an integer set holding 0, an `Option` and a
  record have a zero, so `zero` of a record with a table part is refused, even where the part's set
  says its length, `set { b ∈ Array(0..9) : len(b) == 81 }`.
- **A record whose layout the program chooses** (which part first, how many bytes each) exists
  only for a C struct, declared by a target ([chapter 27](c.md)). A program's own record has no layout,
  because it has no existence at run time.

Deliberately not in the language: a record whose labels depend on a run-time choice, and a
record that contains itself ([§12.10](records.md#what-a-record-cannot-do)).

The decisions behind the chapter, each with what was rejected: a record is built whole, with
`with`, paths and `zero`
([ADR 0128](../decisions/0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md), with
[records-research.md](../records-research.md)); a binder's claim is checked whoever reads it
([0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md),
[0137](../decisions/0137-an-unread-binders-typing-claim-is-checked.md)); equality part by part
([0186](../decisions/0186-equality-is-the-diagonal.md)); a variant's payload
([0042](../decisions/0042-a-variants-value-is-its-tag-and-its-slots.md)), which may be any set
([0247](../decisions/0247-a-payloads-set-is-the-variants-parameter.md)); a set of records is exact,
and a larger record is cut where it is given
([0308](../decisions/0308-a-record-set-is-exact-and-a-law-is-said-once.md), hamza's decision of
2026-12-27). The specification is [spec/data.md](../spec/data.md) §4.

Cardelli's rule is in *A Semantics of Multiple Inheritance* (1984, the journal version 1988). That
TLA+'s `[a : S, b : T]` is the set of records with exactly those fields is in Lamport's *Specifying
Systems* (2002). TypeScript's check of a record written out at a call is its "excess property
check"; I state it from use and did not look up when it was added.

---

Next: [chapter 13](loop.md), `loop`. Doing something more than once, and knowing that it stops.

## `loop`

Not built, each waiting for a program that needs it:

- **A measure that is none of the loop's own numbers.** The compiler asks of each number a loop
  carries whether it falls, knowing what the program has claimed ([§18.5](claims.md#where-facts-come-from), [§19.3](proofs.md#assert)). A loop that stops
  because some other quantity falls has to carry that quantity: there is no word yet for *this
  falls each trip*.
- **A pattern in a loop's arm**, as `case` has them, and a loop over the elements of a table
  without an index.
- **An unproven loop is reported and not refused** ([§13.8](loop.md#does-it-stop)), except where a claim rests on it; there is
  no flag yet that refuses it.

Deliberately not in the language: `break`, `continue`, `while`, `for`, and recursion.

The decisions behind the chapter, each with what was rejected: recursion is not in the language
([ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md)); `loop` and `again`
([0015](../decisions/0015-loop-and-again.md)), a loop's variables bound as a function's
parameters are ([0055](../decisions/0055-a-loop-variable-is-bound-by-application.md)); where
`again` may stand ([0027](../decisions/0027-a-host-calls-continuation-is-a-tail.md),
[0041](../decisions/0041-a-success-arm-is-a-tail.md),
[0076](../decisions/0076-a-case-in-a-tail-is-a-tail-when-its-arms-are.md),
[0139](../decisions/0139-a-tuple-pattern-over-a-loop-is-a-let-of-several-names.md)); a loop's
variable held in the double word
([0153](../decisions/0153-the-double-word-holds-a-loops-variable.md)); a text that grows in a
loop is written in place
([0295](../decisions/0295-a-text-that-grows-is-written-in-place.md), measured in
[concat-2026-12-25](../../gauntlet/results/concat-2026-12-25.md): 10,000 rounds of four letters
took 83 ms on Go before it and 0.07 after); where nothing is seen to shrink, a loop's end is a
question asked of what the program claims
([0329](../decisions/0329-a-loops-end-is-a-claim.md)). That what a compile computes is bounded by its
digits as well as its rounds is
[digits-2026-12-25](../../gauntlet/results/digits-2026-12-25.md): squared forty-five times, a
constant had the compiler never end.

Shlemiel the painter is from J. Spolsky, "Back to Basics", *Joel on Software*, 11 December
2001.

---

Next: [chapter 14](tables.md), Tables. Many values of one kind, and how an index is proven to be inside.

## Tables

- **A table cannot be changed.** Building one a piece at a time, or updating a position, is
  [chapter 15](state.md).
- **A table does not grow.** Its length is fixed when it is made.
- **A table of a variant does not cross the program's edge.** A definition takes one; an entry
  point does not yet ([§14.11](tables.md#lists-records-and-grids-from-tables)).

Not built, each waiting for a program that needs it:

- **A store into one cell of a table of tables**, `g[1][2] := 5` ([chapter 15](state.md)): a whole row is stored at a
  time.
- **A fold run several elements at a time.** A sum or a comparison over a table is the kind of
  loop a processor's vector instructions do four or eight elements at once; the rule that says
  when that is correct is decided
  ([ADR 0085](../decisions/0085-a-vector-is-a-representation-of-a-table-and-a-fold-vectorizes-iff-it-is-a-homomorphism.md))
  and not built.
- **A part of a buffer as a loop's variable** ([§14.10](tables.md#thirty-steps-to-search-a-billion)): a part of a table is a value and may
  be one; a buffer, [chapter 15](state.md)'s table that is written, is a place, and its part may not yet
  ([spec/tables.md](../spec/tables.md) §14.5).
- **A table of a variant at an entry point** ([§14.11](tables.md#lists-records-and-grids-from-tables)): what crosses is not decided for each host.
- **A loop over a table's elements without an index**, and the comprehensions other languages
  have (filter, group), are researched and wait for programs that ask
  ([formers-research.md](../formers-research.md)).

The decisions behind the chapter, each with what was rejected: a table is a function on its
positions, and every data form is a function with a different domain
([spec/tables.md](../spec/tables.md), [spec/data.md](../spec/data.md)); one former for
collections ([ADR 0059](../decisions/0059-a-tag-is-a-quoted-symbol-and-collections-have-one-former.md));
a rule is stored at the program's edge, or where the author writes `alloc`
([0115](../decisions/0115-a-rule-at-an-exports-boundary-is-its-extension.md),
[0176](../decisions/0176-a-rule-at-a-hosts-argument-is-its-extension.md)); a table's set is a
claim about each element, owed at a call
([0170](../decisions/0170-a-tables-set-is-a-formula-at-a-call-and-in-a-body.md),
[0197](../decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md)); each element is held
as narrowly as its set is proven
([0189](../decisions/0189-a-table-is-represented-position-by-position.md)); a part of a table
([0074](../decisions/0074-a-segment-is-its-function-restricted-wherever-its-table-is.md)); the
midpoint decided in Presburger arithmetic
([0148](../decisions/0148-where-the-box-forgets-a-relation-presburger-arithmetic-decides.md)); the
order on tables ([0187](../decisions/0187-utf-8-is-an-isomorphism-and-the-order-is-its-pullback.md));
a table of numbers has one denominator
([0318](../decisions/0318-a-table-of-numbers-has-one-denominator.md)).

The table of [§14.11](tables.md#lists-records-and-grids-from-tables) is in Note G of A. A. Lovelace's notes to her translation of L. F. Menabrea,
"Sketch of the Analytical Engine Invented by Charles Babbage", *Scientific Memoirs* 3, 1843.

A set as a function's parameter is [ADR 0311](../decisions/0311-a-definition-over-sets-is-a-family.md),
and one that ends at a length or has a condition is
[0319](../decisions/0319-a-set-given-to-a-call-may-have-a-condition.md).
Strachey's notes are *Fundamental Concepts in Programming Languages*, lectures at the International
Summer School in Computer Programming, Copenhagen, August 1967, first printed in *Higher-Order and
Symbolic Computation* 13, 2000. Go's argument is Russ Cox's note *The Generic Dilemma* of 2009, and
generics came with Go 1.18 on 15 March 2022. What ML, C++, Rust and Java do I state from use, and did
not look up.

---

Next: [chapter 15](state.md), State. Building a table a piece at a time, and why a table still never
changes under you.

## State

- **A cell or a buffer has no name outside its block.** A function may read and write the block's
  `var` ([§15.2](state.md#what-a-cell-really-is), [§15.3](state.md#building-a-table-in-place)), and where a block answers such functions the cell lives on with the block
  that receives them ([§15.2](state.md#what-a-cell-really-is)). Nothing the run decides may hold one: no entry point answers it, and
  no `if` on the program's input chooses it. A function handed to a platform may write one only where the platform promises the order of
  its calls ([§24.6](targets.md#a-function-the-host-calls)). To give state to a definition, lend it, a buffer or a cell, with
  `inout`. (A window procedure, a function Windows calls back with each message, keeps its state
  in a cell of the block around it. [Chapter 27](c.md).)
- **No growing.** A buffer's length is fixed where it is made ([§15.8](state.md#a-buffer-and-a-count)). Appending to a table
  that grows is not in the language.
- **No global variables.** There is nowhere outside a block to put a `var`. Everything a
  function can change is in its parameter list.

That last one is the rule that makes a function's header honest. In a language with global
state, a call `f(x)` may change anything, and you have to read `f`, and everything `f` calls,
to know what. Here a function changes what it is lent and nothing else, and what it is lent
says `inout`.

Not built, each waiting for a program that needs it:

- **A table that grows.** A buffer's length is fixed where it is made.
- **A number with a point in a buffer** ([chapter 9](numbers.md)). A cell holds one.
- **A store into one cell of a buffer of tables**, `g[1][2] := 5`: store the row.
- **A borrow that a later call ends**, such as a lock held until an unlock, and a buffer handed
  to something that keeps it; [chapter 27](c.md) has the one case built, a window's state.
- **Two things writing one buffer at the same time.** There is no way to say it. A program does
  many things at once as processes that share nothing and send each other messages, and a `var`
  never crosses from one to another: [chapter 28](processes.md).

Deliberately not in the language: a global variable, and a second name for a cell or a buffer.
(Two names for the functions that reach a cell are two names for one thing, [§15.2](state.md#what-a-cell-really-is).)

A place, a cell or a buffer, is a value the compiler holds while it runs the program, under three
rules: it does not leave its block, it is not lent twice to one call, and a buffer's old contents
are not read once written over
([ADR 0205](../decisions/0205-a-place-is-a-static-value.md)). That decision replaced the five
older restrictions this chapter used to teach. The first rule was amended on 2026-12-27: a place
lives to the end of the innermost block in which a function reaches it
([ADR 0307](../decisions/0307-a-blocks-cell-lives-with-what-reaches-it.md)), which is the
associativity of a block's bindings. Until then `counter` was refused, *a place is read out of its
scope*, and a library lent its cell to a function it was given.

The bank account is in Abelson, Sussman and Sussman, *Structure and Interpretation of Computer
Programs* (MIT Press, 1985), [§3.1](def.md#naming-a-term).1, "Local State Variables": `make-withdraw` and the two
processors `W1` and `W2`. Anton van Straaten's story is a message to the ll1-discuss list in the
thread "What's so cool about Scheme?", early June 2003; its master is named Qc Na, after Christian
Queinnec and Norman Adams, to whom the two sayings are credited.

The decisions behind the chapter, each with what was rejected: values do not change, and one
scoped buffer does ([ADR 0018](../decisions/0018-immutable-values-linear-buffers.md),
[0020](../decisions/0020-uniqueness-on-parameters.md)); local state is a scope and a cell is a
loop's variable
([0047](../decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md),
[0054](../decisions/0054-let-and-local-are-one-scope.md)); a buffer and a map buffer, written in
program order ([0052](../decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md), with
[storeorder-research.md](../storeorder-research.md)); a store owes its position
([0119](../decisions/0119-a-store-owes-its-tables-domain.md)); lending: `inout`, of a
buffer as of a cell ([0268](../decisions/0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md)),
a part of a buffer, and what a call gives back
([0070](../decisions/0070-a-header-is-the-callers-view-of-a-borrow.md),
[0074](../decisions/0074-a-segment-is-its-function-restricted-wherever-its-table-is.md),
[0135](../decisions/0135-a-cell-parameter-is-the-mode-inout-not-the-set-cell.md),
[0140](../decisions/0140-a-lent-buffer-handed-back-is-a-primed-result.md),
[0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md)); a function that writes a cell
([0144](../decisions/0144-a-definition-applied-to-a-lambda-is-expanded-before-the-state-translation.md));
a conditional that writes ([0198](../decisions/0198-a-conditional-that-writes-is-a-join-point.md));
a table held position by position
([0189](../decisions/0189-a-table-is-represented-position-by-position.md)); the sort
([0173](../decisions/0173-a-sort-by-a-comparator-is-the-languages-and-stable.md)). The
specification is [spec/local.md](../spec/local.md).

---

Next: [chapter 16](maps.md), Maps. A table whose positions are not 0, 1, 2 but whatever you
choose: a number, a word.

## Maps

Not built, each waiting for a program that needs it:

- **An integer past the word as a key stored** ([§16.1](maps.md#a-table-with-keys-you-choose)): reading at one is built, and so is a value past the word.
- **A key that is neither an integer nor text**: a pair, a record, a Boolean, a table.
- **A map with no bound at all.**
- **That a key is there, as a fact.** So a `remove` is not known to make room ([§16.6](maps.md#taking-a-key-out)), and a
  store under a key just looked up is still asked for room.
- **A key taken out of a map that is a part of a record** ([§16.6](maps.md#taking-a-key-out)): `remove` is lent a map by
  its name.
- **A number with a point as a map's value** ([chapter 9](numbers.md)).
- **A map of pairs handed to an entry point by its host.** One of integers or text is: Go's own
  `map[string]int` is a `Map(String, Int)`.
- **A set with a property among a map's values** ([chapter 19](proofs.md)).

The decisions behind the chapter, each with what was rejected: a map is state in a scope, as a
buffer is ([ADR 0058](../decisions/0058-a-map-buffer-is-a-state-binder-holding-a-map.md)); its
capacity is a claim about how many keys it holds
([0121](../decisions/0121-a-maps-capacity-is-a-claim-on-its-len.md)); to remove a key is total, and means that the key is absent
([0279](../decisions/0279-a-key-is-removed-by-writing-that-it-is-absent.md)), and it is done by a function that is lent the map
([0288](../decisions/0288-a-key-is-removed-by-a-function-that-is-lent-the-map.md)); on the hosts without a
map it is a table of cells, made after everything is proven
([0120](../decisions/0120-a-map-on-the-llvm-layer-is-realized-after-the-decision.md)), which
grows with what it holds
([0215](../decisions/0215-a-maps-table-grows-with-its-contents.md)); a map value put into a
`var` is its copy
([0216](../decisions/0216-a-map-value-into-a-buffer-is-its-copy.md)); a map is
held position by position as a table is, and its key may be anything with an equality every
host can decide, which today is integers and text
([0189](../decisions/0189-a-table-is-represented-position-by-position.md)); equality of maps
([0186](../decisions/0186-equality-is-the-diagonal.md)). The specification is
[spec/maps.md](../spec/maps.md).

---

Next: [chapter 17](failures.md), Failures. What a function says when it cannot do what it was asked.

## Failures

Not built, each waiting for a program that needs it:

- **A handler on `try`**: doing something with a failure on its way out (adding where it
  happened, releasing something) without writing the `case` by hand.
- **A crash that another part of the same process survives.** `expect` stops the process it is
  in, which in the programs of this chapter is the whole program. A part that may fail without
  taking the rest with it is a process of its own, watched and begun again by another:
  [chapter 28](processes.md).
- **The reasons a host can give are four**, not found, exists, permission and other; a host's
  finer reasons are read through the host's own module.

Deliberately not in the language: exceptions, and a `null`.

The decisions behind the chapter, each with what was rejected: a failure is a value of a marked
variant, `try` passes it on and `expect` gives up with a reason
([ADR 0040](../decisions/0040-a-failure-is-a-value-of-a-marked-sum.md),
[0057](../decisions/0057-the-handled-bind-and-its-tail.md)); a success arm may hold `again`
([0041](../decisions/0041-a-success-arm-is-a-tail.md)); a `relevant` value is used on every path
([0043](../decisions/0043-relevance-is-checked-where-a-binder-meets-its-value.md),
[0044](../decisions/0044-a-partial-successs-error-is-relevant.md)); a function that never returns
([0090](../decisions/0090-a-function-into-the-empty-set-never-returns.md)). The specification is
[spec/errors.md](../spec/errors.md).

---

Next: [chapter 18](claims.md), Claims. How the compiler proves what a header says.

## Claims

Not built: an invariant that speaks of a cell's value across a loop, and a word for a measure
that is none of the loop's own numbers ([chapter 13](loop.md)). What a claim can say beyond a range is the next two
chapters'.

The decisions behind the chapter, each with what was rejected: types are sets, and the claims
are a second language that never runs
([ADR 0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md), with
[settypes-research.md](../settypes-research.md)); a header is a statement of membership
([0062](../decisions/0062-a-header-is-a-membership-statement-and-the-logic-has-three-definitions.md));
a parameter's set is owed at each call and a result's decided at its definition
([0028](../decisions/0028-a-definitions-contract-is-checked-at-its-calls.md),
[0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md),
[0197](../decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md)); every obligation is in
the program and decided by one procedure
([0037](../decisions/0037-a-programs-obligations-are-in-its-residual.md)); a claim on a binding
is checked whoever reads it ([0137](../decisions/0137-an-unread-binders-typing-claim-is-checked.md));
a condition narrows what is known, case by case
([0183](../decisions/0183-a-condition-is-refined-as-the-join-of-its-disjuncts.md)); where
intervals forget a relation, Presburger arithmetic decides
([0148](../decisions/0148-where-the-box-forgets-a-relation-presburger-arithmetic-decides.md));
a loop's end is asked of what the program claims
([0329](../decisions/0329-a-loops-end-is-a-claim.md)).
What may be claimed, who owes it and what each refusal says is
[spec/claims.md](../spec/claims.md).

Running a function on drawn arguments before proving anything of it is the idea of QuickCheck (Claessen
and Hughes, 2000); what it gave here is measured in the compiler's result `runfalse-2026-12-29`. A
refusal whose `false at:` stood under a claim that is true was finding 395 in the [index](README.md);
such a line now ends *for all that is known of* the function whose value it leaves free ([§19.10](proofs.md#sound-and-not-complete)).

---

Next: [chapter 19](proofs.md), Proofs. Saying more than a range: what a function promises
about its result, statements about every element of a table, and where the method stops.

## Proofs

Not built, each waiting for its turn in the plan or for a program that needs it:

- **A set with a property among a map's values**, or in a constructor you declare: give the variant a
  parameter, as `Option` has, and put the set there.
- **Sets of text.** A claim such as "this string is a date" needs sets of strings described by
  patterns, which are in the research and not in the language.
- **A dead guard** is not refused ([chapter 5](choice.md)).
- **An order of texts in a claim.** `<` and `+` take numbers in a claim as in a program, and
  between two texts they are refused. [Chapter 10](text.md)'s `order.compare_strings` is the order of texts.

The decisions behind the chapter, each with what was rejected: the logic's formulas, `assert`,
and what is proven by which procedure
([ADR 0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md),
with [logic-research.md](../logic-research.md)); a table's set is a statement about each element
([0170](../decisions/0170-a-tables-set-is-a-formula-at-a-call-and-in-a-body.md)); a function as
a parameter, its set an arrow, and a pure one something the logic can reason about
([0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md));
a named set of functions, an order read through its rank, and what a sort owes
([0180](../decisions/0180-a-preorder-is-read-through-its-rank-licensed-by-a-proof.md),
[0181](../decisions/0181-a-sort-owes-its-comparators-law-over-its-elements.md),
[0177](../decisions/0177-the-sorts-ensure-is-a-theorem-in-the-theory-of-a-preorder.md)); a square
is one number twice ([0110](../decisions/0110-a-square-is-the-products-quadratic-form-by-polarization.md));
a record of functions with its laws
([0298](../decisions/0298-a-record-of-functions-with-laws-is-a-parameters-set.md)); a law said once by its name, the
set operators by membership on every kind of set, and a set of records exact
([0308](../decisions/0308-a-record-set-is-exact-and-a-law-is-said-once.md), hamza's decisions of 2026-12-27); own decision procedures and no external prover, with what that gives up
([0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md)); a claim not proven is run where it can
be, when asked ([0232](../decisions/0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md)), and a draft
names what cannot be ([0321](../decisions/0321-a-draft-runs-what-is-not-quickly-proven.md)); a set with a
property inside another, and a set by its elements' formula
([0228](../decisions/0228-a-separation-inside-a-former-is-its-predicate-lifted.md),
[0229](../decisions/0229-a-replacement-is-a-separation-of-the-least-set-that-holds-its-image.md));
a set given to a call may have a condition, and why one proof serves every such set
([0319](../decisions/0319-a-set-given-to-a-call-may-have-a-condition.md)).

Haskell's laws for `Monoid` are in the documentation of `Data.Monoid`, in its `base` library. That the
loop over a `Monoid(Nat)` had to say `a >= 0` until 2026-12-28 is finding 392 in the [index](README.md),
and the `case` over a difference is finding 396. That a law of `&`, `|` and `⊕` is decided on one bit
is the compiler's result `onebit-2026-12-28`.

The theorem behind [§19.11](proofs.md#a-type-is-a-set)'s last pages is J. C. Reynolds, "Types, Abstraction and Parametric
Polymorphism", *Information Processing 83*, 1983, and its name is from P. Wadler, "Theorems for
free!", *Functional Programming Languages and Computer Architecture*, 1989.

---

Next: [chapter 20](induction.md), Induction. Over the wall of [§19.9](proofs.md#the-edge-of-the-method): proofs with a name, and a way to
say what a loop computes.

## Induction

Not built, each waiting for a program that needs it:

- **A function of the logic whose values are tables, or anything but numbers, truths and texts.**
- **Two functions of the logic that use each other**, and an induction in which several parameters fall
  together.
- **A choice before a proof's end.** The cases of a proof are its last step.

The decisions behind the chapter, each with what was rejected: a function of the logic may take
a function ([ADR 0299](../decisions/0299-a-function-of-the-logic-may-take-a-function.md)); it says the set of its
values ([0320](../decisions/0320-a-function-of-the-logic-says-the-set-of-its-values.md)); a function of the logic is a name with its
equation, and a theorem a definition never run ([ADR 0230](../decisions/0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md),
which gave each a word of its own, `spec` and `lemma`); both are written `fn`, and the old words are refused
with the new spelling ([0268](../decisions/0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md));
what a sort asks of its comparison, and that a body is proven once
([0231](../decisions/0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md)); that it gives
back its table's own elements ([0233](../decisions/0233-a-spec-has-a-frame-and-a-sort-promises-its-elements.md)); ties,
and the positions ([0236](../decisions/0236-a-stable-sort-is-a-sort-of-the-positions.md)); an equation speaks of its
header's sets only, and a proof may be by cases
([0237](../decisions/0237-a-specs-equation-is-of-its-sets-and-a-proof-may-be-by-cases.md)); no axioms in a program
([0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)); a draft, and
what it names ([0321](../decisions/0321-a-draft-runs-what-is-not-quickly-proven.md)). The rules and every
refusal are in [spec/claims.md](../spec/claims.md) §7 and §8.

MapReduce is Dean and Ghemawat, *MapReduce: Simplified Data Processing on Large Clusters*, OSDI 2004;
its section on the combiner function is where the operation is asked to be commutative and
associative. Steele's talk is *Organizing Functional Code for Parallel Execution; or, foldl and foldr
Considered Slightly Harmful*, ICFP 2009.

---

Next: [chapter 21](every-set.md), A function for every set. One function that writes out a value of any set, made while compiling.

## A function for every set

- **Three in a row.** `A × B` takes pairs. `(1815, "Ada", 36)` is of `Int × String × Int`, which
  needs an arm of its own, `A × B × C`.
- **A set written with `×` at a call.** `text(Int × String, p)` is refused. A set of pairs is
  given by a name, `set Dated = Int × String`, or left out.
- **Reading back.** `show` writes. The function that reads a text and answers a value of `S`, or
  says that the text is none, is written the same way, by the cases of `S`, and is longer: it has
  to say what happens when the text is wrong. [§21.9](every-set.md#other-functions-for-every-set)'s `named` is its smallest piece, a variant
  from one word.
- **An entry point is given no set** ([§14.6](tables.md#functions-over-tables)). A function for every set is called from the
  program's own code.

Not built: a set written with `×` as an argument; a text of a module's own for a set of its own,
which would be given to `show` and not found by it; a set with a condition given to a function
that goes by the cases of its set ([§21.11](every-set.md#what-it-costs-and-what-a-set-cannot-say)); and one proof of a claim for all sets of a function
that goes by cases, as [§19.11](proofs.md#a-type-is-a-set)'s `last` has for being one that only moves its elements.

Three things this chapter met are in the [findings](README.md): a value whose header says
`Option(Int)` still has to have its set written at the call (398), a `case` on a set the function
was not given is refused in words that are the compiler's own (399), and a `case` on a text that
names every constructor of a set is told that its `else` is dead (413).

Decisions: a definition over sets is a family, and a call makes its member
([0311](../decisions/0311-a-definition-over-sets-is-a-family.md)); a condition may ask what a
given set is a part of
([0314](../decisions/0314-a-condition-may-ask-what-its-set-is-a-part-of.md)); a definition may be
by the cases of its set, and may call itself at a part's
([0317](../decisions/0317-a-definition-may-be-by-the-cases-of-its-set.md)); a set given to a call
may have a condition, and where that is refused
([0319](../decisions/0319-a-set-given-to-a-call-may-have-a-condition.md)); recursion is not in
the language ([0014](../decisions/0014-recursion-is-not-in-the-language.md)). The derivation is
[parts-research](../parts-research.md), and what was measured is in
[setcase](../../gauntlet/results/setcase-2026-12-29.md) and, for a value made by its name,
[jsonvariants](../../gauntlet/results/jsonvariants-2026-12-30.md).

Sources. R. Hinze, "A new approach to generic functional programming", POPL 2000, checked. The
rest is from memory and was not looked up again: P. Jansson and J. Jeuring, "PolyP: a polytypic
programming language extension", POPL 1997; R. Lämmel and S. Peyton Jones, "Scrap your
boilerplate: a practical design pattern for generic programming", TLDI 2003, whose company and
whose names the example borrows; J. McCarthy, "Recursive functions of symbolic expressions and
their computation by machine, part I", 1960; the Haskell report of 1990. What Go prints was run:
`{Name:Ada Born:1815}` and `%!d(string=Ada)`. *Adventure*, its year, its commands of a word or
two and `xyzzy` were looked up for this chapter.

---

Next: [chapter 22](notations.md), Notations. Text written in another language, read while compiling.

## Notations

Not built, each waiting for a program that needs it:

- **Names for a grammar's parts.** A fold over a parse compares event numbers, 6 and 7, counted by
  hand from the order of the rules.
- **A promise from the parse** that its positions lie inside the text and that a token's bytes are
  the ones its rule allows ([§22.7](notations.md#a-grammar)): today the fold tests them again.
- **A notation for regular expressions**, and for dates, colours and the other small languages a
  program carries.
- **A notation's answer as the end of a header's range**, `x ∈ 0..numerals.roman { M }`, or written directly
  inside a claim.
- **New syntax for the language itself.** Deliberately not: a program cannot add a construct, and
  a notation's block is the only place where another language's rules hold.

The decisions behind the chapter, each with what was rejected: a notation is a keyword applied to
a block of text while compiling
([ADR 0251](../decisions/0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md));
its text may hold the program's expressions, and it is one function of the text and of them
([0304](../decisions/0304-a-notations-text-may-hold-the-programs-expressions.md));
its name is its module's, and short only where a file asks
([0258](../decisions/0258-a-notations-name-is-its-modules.md));
a grammar is a module a program calls, and there is no user syntax
([0246](../decisions/0246-a-grammar-is-a-module-a-program-calls.md)); a loop whose inputs are all
known is run while compiling, after its proof
([0250](../decisions/0250-a-closed-loop-is-run-on-the-ir-after-the-decision.md),
[0217](../decisions/0217-a-loop-whose-state-stays-static-is-run-by-staging.md)).

The article of 1998 is rain.forest.puppy, *NT Web Technology Vulnerabilities*, Phrack 54, of 25
December; it is widely credited with bringing the fault to the public, and nobody claims it was the
first to know of it. The comic is xkcd 327, *Exploits of a Mom*, of October 2007. Tagged templates
are in ECMAScript 2015. How the passage on a guard came to say "known while compiling" is finding
394 in the [index](README.md).

---

Next: [chapter 23](machines.md), State machines. A program that waits, and what can be proven of every step it will ever take.

## State machines

Not built, each waiting for a program that needs it:

- **Processes as machines.** Here two processes are two fields of one record and a `who`. A
  process as a thing of the language, with messages and a supervisor that restarts it, is
  [chapter 28](processes.md)'s. Searching every order in which such processes may take their
  steps, as this chapter searches a machine's states, is not built.
- **"Eventually", "until" and fairness**, the statements of temporal logic, and a check of them
  over a finite machine.
- **The state that breaks a claim.** A refused `ensure` names the claim and not a state; a refused
  `where` or index does say where it is false ([chapter 18](claims.md)).
- **A search the compiler writes.** [§23.9](machines.md#looking-at-every-state)'s is a program, with the states numbered by hand, and
  nothing checks that it visits them all.
- **Sets and sequences as states**, such as "the messages in flight": a state here has a fixed
  shape, of records, variants, and tables and maps of a stated size.
- **Requiring that a loop ends.** It is counted ([§23.11](machines.md#it-gets-there)).

The decisions behind the chapter, each with what was rejected: a header's sets are claims, and a
declared result is decided at its definition
([ADR 0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md)); the
logic is the language's own and its procedures decide what they can
([0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md),
[0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)); a
notation is computed while compiling
([0251](../decisions/0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md));
and concurrency is typed processes, each a machine of this chapter's kind
([0081](../decisions/0081-concurrency-is-typed-processes.md)), with its reasons in
[concurrency-research](../concurrency-research.md). What the design took from TLA+, and what it
declined, is in [settypes-research](../settypes-research.md) §4.1.

The sources of the chapter's history: G. H. Mealy, "A Method for Synthesizing Sequential
Circuits", *Bell System Technical Journal* 34(5), 1955; E. F. Moore, "Gedanken-experiments on
Sequential Machines", in *Automata Studies*, Princeton, 1956; R. W. Floyd, "Assigning Meanings to
Programs", *Proc. Symposia in Applied Mathematics* 19, 1967; E. W. Dijkstra, "Solution of a Problem
in Concurrent Programming Control", *Communications of the ACM* 8(9), 1965; L. Lamport, "Proving the
Correctness of Multiprocess Programs", 1977, and *Specifying Systems*, 2002; B. Alpern and F. B.
Schneider, "Defining Liveness", *Information Processing Letters* 21(4), 1985; N. G. Leveson and C.
S. Turner, "An Investigation of the Therac-25 Accidents", *IEEE Computer* 26(7), 1993; C. Newcombe
and others, "How Amazon Web Services Uses Formal Methods", *Communications of the ACM* 58(4), 2015.

---

Next: [chapter 24](targets.md), Targets. Where `io.print_line` comes from, and how to describe a host's
function so that the compiler can check what you say about it.

## Targets

Not built, each waiting for a program that needs it:

- **An object the host calls, on another target than Go**; a method that answers an object; a
  kept object that writes a table.
- **A function the host gives back**, to be called later, as Go's `bufio.ScanWords` is handed to
  a scanner. A named host function passed along as a value works; one the program applies does
  not.
- **A function called on another thread while the call waits**, as Go's `testing` and Java's
  parallel streams do: it waits for concurrency.
- **Android's own toolkit.** The Java target reaches the Java library; the classes an Android
  app is made of (an activity, a view) need decisions that are written down and not taken
  ([android-research.md](../android-research.md)).
- **A chapter on the browser's page.** The browser target is built and checked against the browser's
  own interface descriptions, and [§24.6](targets.md#a-function-the-host-calls) uses an element and its events; a chapter of their own is
  owed.
- **Linux, macOS and ARM** have no targets.
- **A host's reflection** is set aside.

The decisions behind the chapter, each with what was rejected: a language that lives on its
hosts ([ADR 0001](../decisions/0001-parasite-model.md)), by a graph of what is required and
provided ([0002](../decisions/0002-capability-graph.md)); declarations as theories and a target
as a chain of layers ([0021](../decisions/0021-declarations-are-theories.md),
[spec/target-system.md](../spec/target-system.md)); host declarations written by hand and
checked by a tool that claims nothing it cannot justify
([0022](../decisions/0022-host-declarations-are-written-by-hand.md),
[0023](../decisions/0023-a-generator-does-not-make-a-claim-it-cannot-justify.md)); a host
module keeps the host's path ([0025](../decisions/0025-a-module-path-is-the-hosts.md)) and a
library's part for one target lives in its own package
([0184](../decisions/0184-a-fragment-is-its-packages.md),
[0195](../decisions/0195-an-arguments-error-is-reported-at-its-call.md)), where it calls what its
target already declares ([0221](../decisions/0221-a-library-fragment-is-a-module-of-the-targets-colimit.md)); a name
that two scopes give is refused where it is written, and a `use` is its module's and that of
the modules inside it ([0218](../decisions/0218-a-bare-name-two-scopes-give-is-refused-where-it-is-written.md),
[names-2026-12-25](../../gauntlet/results/names-2026-12-25.md)); a host
that fails by throwing ([0222](../decisions/0222-a-throwing-method-is-a-kleisli-arrow-and-its-run-is-the-targets.md)); a function the host
calls during the call, and its promises
([0143](../decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md),
[0171](../decisions/0171-a-buffer-written-in-an-ordered-hosts-lambda-is-lent-to-the-call.md),
[0175](../decisions/0175-a-callbacks-tables-are-its-arrows-sets.md),
[0192](../decisions/0192-a-visitors-calls-are-its-answer.md)); what a call is lent, keeps and
gives back ([0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md),
[0190](../decisions/0190-a-value-reaches-a-host-by-a-stated-representation.md)); the targets
([0039](../decisions/0039-the-targets-are-go-windows-android-and-the-browser.md)) and the browser
as a layer over JavaScript ([0193](../decisions/0193-the-browser-is-a-layer-over-js-declared-by-its-own-names.md));
a target states how it realizes each of the language's names
([0088](../decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md),
[0089](../decisions/0089-a-realization-is-a-term-over-the-hosts-operations.md)); a pure call of
an object is of the object as it is
([0256](../decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md)); an argument
left out ([0280](../decisions/0280-a-hosts-function-may-be-given-fewer-arguments.md)),
JavaScript's strings ([0281](../decisions/0281-javascripts-string-is-javascripts.md)), a plain
value where an `Option` is taken
([0282](../decisions/0282-a-plain-value-given-where-an-option-is-taken-is-some-of-it.md)), an
object the host calls
([0284](../decisions/0284-an-object-the-host-calls-is-a-record-of-functions.md), measured in
[objects-2026-12-24](../../gauntlet/results/objects-2026-12-24.md)), a host's options as a
record ([0285](../decisions/0285-a-hosts-product-is-written-as-a-record.md)), an object that
names itself in the functions of the object it answers
([0289](../decisions/0289-a-definition-may-name-itself-in-the-object-it-answers.md), where the
guard is T. Coquand's, "Infinite Objects in Type Theory", 1993), and whose a name is in a
module of Go's ([0290](../decisions/0290-in-gos-modules-a-capital-is-gos-name.md)).

The koan is A. van Straaten's, on the ll1-discuss list, June 2003, in the thread "What's so cool
about Scheme?".

---

Next: [chapter 25](printer.md), A target of your own. The directory of files and the printer, for a host the
compiler has never heard of.

## A target of your own

Not built: a way to run what such a target writes; a library that reads the IR's text into
values, so that a second printer need not begin with its words.

Five things this chapter met are in the [findings](README.md): a target that glues one with a
printer may not name its own (400); the text does not say whether a target's name is a statement
or an expression (401); `%0` marks an operand's place, and so does part of a C format such as
`%05d` (402); the refusal of a printer that is no function names a line of a file the reader has
not seen (403); and a statement's `val` carries the range of its operand (404).

Decisions: a target names its own printer
([0315](../decisions/0315-a-target-names-its-own-printer.md)); the IR's text is the printers'
whole input ([0038](../decisions/0038-the-irs-text-is-read-not-written.md)); a function's
parameter may be a function, and a pure one is asked to be pure
([0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md));
a target states its realization of each language name
([0088](../decisions/0088-a-target-states-its-realization-of-each-language-name.md)). What was
measured is in [ownprinter](../../gauntlet/results/ownprinter-2026-12-29.md).

Sources. Checked: J. Strong, J. Wegstein, A. Tritter, J. Olsztyn, O. Mock and T. Steel, "The
problem of programming communication with changing machines", *Communications of the ACM*, August
and September 1958; K. Samelson and F. L. Bauer, "Sequentielle Formelübersetzung", 1959, in
English as "Sequential formula translation", *Communications of the ACM*, February 1960, and
Bauer's Computer Pioneer Award of 1988; the Pascal-P compiler of Zürich, 1973; Cfront, around
1983, its first commercial release in October 1985. From memory, and not looked up again: the
count of languages that have compiled to C, and what GCC's machine descriptions are. A larger
printer, for the shading language of graphics cards, is in the raylib binding's repository.

---

Next: [chapter 26](memory.md), Memory. Who may write a table, until when it may be read, and
when it is given back.

## Memory

Not built, each waiting for the step that brings it:

- **One statement of ownership for every kind of thing**: tables, buffers, handles, a host's
  objects and a callback's state are each ruled by what this chapter showed, and the rules were
  built one at a time. A single account, in which each operation says once what it does with
  what it is given, is designed and not built.
- **Telling the code generator what a host call does with a pointer it is given.**

One thing above is not on this list, because it is decided and not waiting: a window may not
leave its function, an export's or any other's. A result lent to the caller until its next call
would be a new kind of answer, and no program has asked for one.

The decisions behind the chapter, each with what was rejected: values do not change and a buffer
is linear ([ADR 0018](../decisions/0018-immutable-values-linear-buffers.md),
[0020](../decisions/0020-uniqueness-on-parameters.md)); a header is the caller's view of a borrow
([0070](../decisions/0070-a-header-is-the-callers-view-of-a-borrow.md)); an address is an offset
in a region and ownership is a view in the logic
([0084](../decisions/0084-an-address-is-an-integer-and-ownership-is-a-view.md), with
[pointers-research](../pointers-research.md)); what a call is lent, keeps and gives back is a
formula, and the default is the weakest
([0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md), with
[window-research](../window-research.md)); and storage is released at a value's death
([0096](../decisions/0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md)).
What is designed and not built is in [ownership-research](../ownership-research.md) and
[carried-research](../carried-research.md). That what a host hands to a function, and what it
leaves in a cell, is anyone's was two faults found in the compiler by naming each state of a
thing that changes ([states-2026-12-25](../../gauntlet/results/states-2026-12-25.md),
[ADR 0294](../decisions/0294-a-thing-that-changes-has-a-name-for-each-state.md)): [§26.5](memory.md#memory-a-host-gives-you)'s
`no-shown.oro` printed `SECON` before it. That a rule's entries are rounds, and that a kept
function runs at any later call, came the same way
([epochs-2026-12-25](../../gauntlet/results/epochs-2026-12-25.md),
[oneowner-2026-12-25](../../gauntlet/results/oneowner-2026-12-25.md)): `no-entries.oro` was
accepted before them, and three false claims of `x' ↦ _` were believed. [§26.2](memory.md#nothing-changes-under-a-name)'s `no-put.oro`
was a wrong answer until 2026-12-26, finding 383 in the [index](README.md): it printed 7 where
it had put 5. What an answer holds, `k ↦ x`, is
[ADR 0292](../decisions/0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md),
built in [views-2026-12-26](../../gauntlet/results/views-2026-12-26.md) with `implicit`; the
reading of two parties who both only read is Bornat, Calcagno, O'Hearn and Parkinson's, and
writing the ending call at the last use is Reinking, Xie, de Moura and Leijen's Perceus (2021).

The sources of the chapter's history: J. McCarthy, "Recursive Functions of Symbolic Expressions
and Their Computation by Machine, Part I", *Communications of the ACM* 3(4), 1960; R. M. Burstall,
"Some Techniques for Proving Correctness of Programs which Alter Data Structures", *Machine
Intelligence* 7, 1972; P. Wadler, "Linear Types can Change the World!", in *Programming Concepts
and Methods*, North-Holland, 1990; M. Tofte and J.-P. Talpin, "Region-Based Memory Management",
*Information and Computation*, 1997; J. C. Reynolds, "Separation Logic: A Logic for Shared Mutable
Data Structures", *Proc. 17th IEEE Symposium on Logic in Computer Science*, 2002; R. Bornat,
C. Calcagno, P. O'Hearn and M. Parkinson, "Permission Accounting in Separation Logic", *POPL*,
2005; Red Hat Bugzilla
638477, "Strange sound on mp3 flash website", 2010, and Sourceware Bugzilla 12518, "memcpy acts
randomly (and differently) with overlapping areas", 2011; M. Miller's talk at BlueHat IL,
February 2019, and the Microsoft Security Response Center's "A proactive approach to more secure
code", July 2019; the Chromium project's page "Memory safety", 2020; Go's own documentation
of `append`, `bufio.Scanner.Bytes` and `bytes.NewBuffer`; and Java's documentation of
`java.util.ConcurrentModificationException`, for its note that one thread can cause it.

---

Next: [chapter 27](c.md), Calling C. The operating system's own functions, declared as C
declares them, and what this chapter's rules say of a pointer.

## Calling C

**A pointer that may be left out can only be left out.** A pointer to a struct that may be `NULL`, as
`CreateFileA`'s security attributes, is `Option(ptr)`, and `'none` is all a program has for it ([§27.4](c.md#a-handle-is-a-type-of-its-own)): the
struct itself is not passed there yet. And a window class's background may be a system colour instead of a brush,
`(HBRUSH)(COLOR_WINDOW + 1)` in C, a small number where a handle goes, which `Option(HBRUSH)` does not
allow. Windows' pseudo-handles, `HWND_TOPMOST` and the like passed where `SetWindowPos` takes a
window, are not built either.

**When a pen may be deleted.** A pen, a brush or a font is selected into a device context and drawn with,
and it must not be deleted while it is there: the one before it is selected back first. The compiler asks
that each be deleted once ([§27.5](c.md#a-struct-is-a-record)), and not that it be out of every device context by then. C's short form
`DeleteObject(SelectObject(dc, old))` is refused: what `SelectObject` answers is any object the context
had, and the line does not say that it is the program's. Select the old one back, then delete the pen by its own name.

**A struct's other pointers.** A pointer to another struct that may be `NULL` is not built, nor is an array of
anything but bytes inside a struct. A list of strings Windows hands back, an environment block, is not read into the program
either.

**A table of structs of several types.** A table of records is C's array of structs where the struct's
fields are all of one C type, as `POINT`'s are ([§27.5](c.md#a-struct-is-a-record)). A struct that holds an `int` beside a `float`
has fields at widths of their own, and a table of them is refused where it is declared.

**Text from an `A` function stays bytes.** A window's text comes back as a table of bytes proven to be a
C string ([§27.9](c.md#text-from-windows)), and goes out as it is, to a file or back to Windows. Taking it into a `String`
needs its bytes read in Windows' code page, and is not built. The `W` form of the same function
answers a wide text, which `narrow` does read into a `String` ([§27.9](c.md#text-from-windows)); no program of this chapter
asks a window for one.

**A wide text is not a `String`'s representation.** A program's strings are UTF-8, and it declares
UTF-8 its code page, so the `A` functions take them unchanged. A `W` function takes a copy that `wide`
makes ([§27.9](c.md#text-from-windows)), at each call.

**An integer of any size at a Windows export.** A parameter of any size is refused, and a result
past the word is returned as the program's own table ([§27.10](c.md#your-own-functions-called-from-c)). A boundary format for C callers waits on a program that needs it.

The list above is what a program meets as missing. Behind it, decided or being decided:

- **A kind for every class of window** ([§27.4](c.md#a-handle-is-a-type-of-its-own)): the rich edit control, a file search and a
  block of global memory have theirs; a button, a list, a status bar and the rest are plain
  window handles still, and a message for one can be sent to another.
- **A reader for every message that carries an address** ([§27.7](c.md#a-function-windows-calls)): the ones the programs here
  meet are declared, a few of several hundred.
- **Windows' text as a `String`**, and the `W` functions' UTF-16.
- **An integer of any size across an export** ([§27.10](c.md#your-own-functions-called-from-c)).
- **Other C libraries.** Everything here is Win32. The same declarations would describe any C
  library; there is no Linux or macOS target to link one on.

The decisions behind the chapter, each with what was rejected: a program that ends has given
back what it borrowed
([ADR 0302](../decisions/0302-a-program-that-ends-has-given-back.md)), and a kind the compiler
ends ([0292](../decisions/0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md));
a handle is closed where the call that gave it succeeded
([0306](../decisions/0306-what-a-call-gives-it-gives-where-it-succeeded.md)), and what another
function ends is a kind ([hkinds-2026-12-27](../../gauntlet/results/hkinds-2026-12-27.md)); what a C
struct owns is said of its part ([0305](../decisions/0305-a-c-struct-owns-what-its-parts-own.md)),
which no program of this chapter shows yet;
a C function is declared by its
prototype and the call derived from the platform's rules
([ADR 0094](../decisions/0094-a-c-function-is-declared-by-its-prototype-and-the-c-abi-is-derived.md),
[0118](../decisions/0118-a-c-calls-arguments-are-a-linear-term-over-its-parameters.md),
[0131](../decisions/0131-an-out-parameter-is-a-result.md),
[0132](../decisions/0132-a-c-functions-pointer-and-count-are-one-segment.md)); Win32 by header
([0126](../decisions/0126-win32-is-by-header-and-a-c-type-name-is-its-whole-value-set.md)) and
the family of Windows targets
([0122](../decisions/0122-the-windows-family-is-a-fibration-and-a-triple-is-a-model.md)); a C
string ([0091](../decisions/0091-a-c-string-is-the-kernel-of-the-nul-homomorphism.md),
[0163](../decisions/0163-a-list-of-c-strings-is-a-prefix-codes-concatenation.md),
[0168](../decisions/0168-a-buffer-holding-a-c-string-is-one.md)); a handle
([0146](../decisions/0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md));
a program has no addresses
([0084](../decisions/0084-an-address-is-an-integer-and-ownership-is-a-view.md)); a struct is a
record with a layout ([0128](../decisions/0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md),
[0129](../decisions/0129-a-struct-parameter-is-its-prototype.md),
[0130](../decisions/0130-const-t-star-is-the-calls-ref-x.md),
[0136](../decisions/0136-a-struct-field-is-a-value-and-its-pointer-is-the-layouts.md),
[0164](../decisions/0164-an-option-at-a-pointer-field-is-a-niche-at-null.md)); one function,
many messages ([0141](../decisions/0141-a-family-member-is-its-c-function-at-a-constant.md)); the
window procedure and what a window keeps
([0133](../decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md),
[0199](../decisions/0199-a-window-keeps-what-its-scope-could-and-a-definition-lent-it-is-specialized.md));
a function Windows calls during a call
([0143](../decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md));
what a window procedure is lent with a message, and which messages a program sends
([0200](../decisions/0200-what-a-callback-is-lent-is-a-fact-only-its-host-gives.md), with
[callback-lent-research.md](../callback-lent-research.md)); a handle's kind by what it is a
handle of ([0201](../decisions/0201-a-handle-of-what-follows-it-is-a-kind.md));
the toolchain, which needs only LLVM
([0167](../decisions/0167-the-windows-toolchain-is-a-function-of-the-triple.md),
[0169](../decisions/0169-an-import-library-is-a-function-of-the-program.md)); C's `float`, and
a struct answered
([0291](../decisions/0291-a-format-within-f64-is-a-set-held-as-a-double.md), measured in
[float-2026-12-24](../../gauntlet/results/float-2026-12-24.md)); UTF-16 as a table of bytes
([winfour-2026-12-24](../../gauntlet/results/winfour-2026-12-24.md)); a table of a C type's
elements as C's array of them, and what C writes read by one door
([0323](../decisions/0323-a-table-of-a-c-types-elements-is-cs-array-of-them.md),
[0322](../decisions/0322-a-table-of-cs-floats-is-checked-at-the-door.md), measured in
[ctables-2026-12-31](../../gauntlet/results/ctables-2026-12-31.md), where the cost of laying a
thousand points side by side is about a quarter of a microsecond).

That a `pure` function which answers a struct is called at all was finding 377 in the
[index](README.md), mended in
[numbersets-2026-12-25](../../gauntlet/results/numbersets-2026-12-25.md). That `/` of two negative
`int`s was the implementation's choice is the C standard of 1989, §3.3.5, and that it rounds
toward zero the standard of 1999, §6.5.5. Surrogate pairs came with Unicode 2.0, in 1996.

The limit on a process's handles is in Mark Russinovich's *Pushing the Limits of Windows: Handles*, of
2009: the Executive's ceiling is 16 × 1024 × 1024, less what it keeps for itself. The sentence on
`FindClose` is in Microsoft's page for `FindFirstFile`. That the refusal about the console's handle once
named a private definition is finding 393 in the [index](README.md).

Shimrat's Algorithm 112 is in the *Communications of the ACM* 5(8), August 1962, page 434, and
Hacker's certification in 5(12), December 1962, page 606; that the algorithm is the earliest
printed crossing test, and had a bug, is Eric Haines's *Point in Polygon Strategies* (1994, in its web edition). The
two fill modes are Microsoft's page for `SetPolyFillMode`, their numbers the SDK's `wingdi.h`, and
the six floats of a matrix its page for `D2D_MATRIX_3X2_F`. What writing the section met is findings
418 to 421 in the [index](README.md).

---

Next: [chapter 28](processes.md), Processes. Many things at once, with nothing shared.

## Processes

- **No shared memory, no lock, no thread.** A program cannot ask for them. How processes are
  run is the target's business: today a program of processes is one loop that gives each
  message to the process it is for, on every target. A consequence worth knowing: a step that
  takes long holds everyone else up meanwhile.
- **No stopping another process.** A process ends by finishing or failing. One that must stop
  when another does watches it.
- **No comparing two addresses.** `a == b` on addresses is not built.
- **No taking a message by who sent it.** A `receive` matches on what a message is. To know
  the sender, put an address in the message.
- **No `sleep`, and no taking back a message for later.** A wait is a message to oneself. One
  that is no longer wanted comes anyway: give it a number, and let who takes it look at the
  number.
- **No date, no zone, no time written out.** `time.unix()` is a number of milliseconds, and a
  calendar is an algebra of its own, waiting for a program.
- **No function kept on windows** after the call that was given it, so nothing sends from
  outside there. Messages for later are on every target.
- **No limit on waiting messages** that a program can state, and no way to ask how many wait.
- **No report yet of a message no arm takes**, of a process nobody watches, or of two
  processes that each wait for the other. The first two are quiet mistakes; the third is
  found when it happens, by the failure of [§28.6](processes.md#a-death-touches-no-one-else).
- **No step that goes on for ever, and no proof that a whole process ends.** A step is proven
  to end or the program is refused ([§28.9](processes.md#what-is-proven)). A process that sends itself a message in every round
  is accepted and may never stop: each of its steps ends.
- **Not on the plain JVM**: a program of processes is checked there and not built.
- **Go's own goroutines and channels** are Go's, and [chapter 24](targets.md) has them. A
  program that uses them runs on Go alone; a program of this chapter runs everywhere.

The specification is [spec/processes.md](../spec/processes.md), and the research behind the
surface is [messages-research.md](../messages-research.md) and
[concurrency-research.md](../concurrency-research.md). The decisions: what a process is and
what a death loses
([0270](../decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md)); the
clause on the header
([0272](../decisions/0272-what-a-process-takes-is-said-on-its-arrow.md)); `watch`
([0273](../decisions/0273-a-death-is-told-to-who-watches-and-touches-no-one-else.md)); what
`start` is given, and the supervisor as a definition
([0276](../decisions/0276-a-process-is-begun-with-a-computation-and-a-supervisor-is-a-definition.md));
a message for later
([0286](../decisions/0286-a-message-may-be-sent-for-later.md)), which of two arrives first
([0303](../decisions/0303-of-two-messages-for-later-the-one-due-first-arrives-first.md)), and one from outside
([0287](../decisions/0287-the-outside-is-a-sender.md)); what may be
shared
([0267](../decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md));
`remove`
([0279](../decisions/0279-a-key-is-removed-by-writing-that-it-is-absent.md),
[0288](../decisions/0288-a-key-is-removed-by-a-function-that-is-lent-the-map.md)); a run in another
order ([0301](../decisions/0301-several-processors-give-one-processors-run.md), built and held to a
second judge in [orders-2026-12-26](../../gauntlet/results/orders-2026-12-26.md), which also says
which orders are drawn and which are not). How it is built,
and what was measured, is in
[processes-2026-12-24](../../gauntlet/results/processes-2026-12-24.md).

Not built: the reports listed above, equality of addresses, the catch of a host's own failure
(which ends the program), and the plain JVM. Findings 360 to 362 in the
[index](README.md) are this chapter's, all three mended; 361 is the refusal of [§28.9](processes.md#what-is-proven). Findings
369 to 371 are [§28.8](processes.md#time)'s, all three mended: a process whose one message is `()`, which is
`wake.oro` now, and two refusals of a function the host keeps that said less than they could.
A number past the word in a message is
[bigmessages-2026-12-25](../../gauntlet/results/bigmessages-2026-12-25.md).

The history: the final report of the U.S.–Canada Power System Outage Task Force (April 2004)
for the blackout, and K. Poulsen, "Tracking the blackout bug", SecurityFocus, April 2004, where
the program's maker says what the spoiled data did to it; C. Hewitt, P. Bishop and R. Steiger, "A Universal Modular ACTOR Formalism for
Artificial Intelligence", IJCAI 1973; J. Armstrong, "A History of Erlang", HOPL III, 2007;
C. A. R. Hoare, "Communicating Sequential Processes", *Communications of the ACM* 21(8), 1978,
[§6.1](effects.md#a-value-and-something-else); M. D. McIlroy's note on the sieve, at cs.dartmouth.edu/~doug/sieve. For the order of causes: L. Lamport, "Time, Clocks, and the Ordering of Events in a
Distributed System", *Communications of the ACM* 21(7), 1978; that it is a law of this
language is hamza's decision of 2026-12-25, and the specification's §4 is to gain it. For the leap second:
J. Graham-Cumming, "How and why the leap second affected Cloudflare DNS", Cloudflare's blog,
1 January 2017, and R. Cox, "Proposal: Monotonic Elapsed Time Measurements in Go" (design
12914, January 2017), built in Go 1.9. Erlang's ports are in its reference manual, under
`open_port`. The limit of `setTimeout` is in MDN's page for it.

---

Next: [chapter 29](whole.md), a whole program, read line by line.

## A whole program

What this program had to work around is in its chapters' own lists: text is examined as bytes
([chapter 10](text.md)), a number with a point lives in bindings and cells of a fixed
scale ([chapter 9](numbers.md)), and the file is read whole, with a stated limit.

The decisions the program leans on: exact numbers and one written rounding
([ADR 0086](../decisions/0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md));
a failure is a value ([0040](../decisions/0040-a-failure-is-a-value-of-a-marked-sum.md)); local
state as cells ([0047](../decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md));
portability computed ([0026](../decisions/0026-an-int-is-an-integer.md)).

---

Next: [chapter 30](words.md), a second program: counting words, and an argument from 1986.

## A second program: counting words

What this program had to work around, each named in its own chapter: there is no way to walk a
string, so the text is handled as bytes and words are made with `ascii`
([chapter 10](text.md)); a map does not grow, so its capacity is chosen at the start
([chapter 16](maps.md)); and words with letters outside ASCII are cut at them, because the rest
of Unicode's tables (which characters are letters, how they fold) are the host's and not the
language's.

The decisions the program leans on: a map keyed by text
([ADR 0189](../decisions/0189-a-table-is-represented-position-by-position.md)) with a capacity
that is a claim ([0121](../decisions/0121-a-maps-capacity-is-a-claim-on-its-len.md)); the
language's own stable sort
([0173](../decisions/0173-a-sort-by-a-comparator-is-the-languages-and-stable.md)); text from
ASCII bytes ([0095](../decisions/0095-text-from-ascii-is-the-inclusion-and-rendering-is-integers-at-every-sort.md));
a rule stored where the author says
([0115](../decisions/0115-a-rule-at-an-exports-boundary-is-its-extension.md)).

---

A third program is too large for a chapter and has a tutorial of its own:
**[Windows programming in Oroboros](https://hamzamez.github.io/tinyretropad/)** reads a whole text editor, a window with menus,
dialogs, files and printing, 1,091 lines in twelve lessons. It picks up where
[chapter 27](c.md) stops.

This is the last chapter. The idea under all of them is small enough to say in a breath.
*Write what you mean: an integer, a set, a table, a failure. Let the compiler turn it into
what the host already does well. And have it prove, before the program exists, that the two
agree.*
