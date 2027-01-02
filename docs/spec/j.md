# J — the language's surface

**Status, 2026-11-20: built, the computation's forms; the logic's not.** J is the surface
([ADR 0068](../decisions/0068-j-is-the-surface.md)) and the only notation: J's reader (`core/jlex.go`,
`core/jparse.go`, `core/jreadtarget.go`) reads every `.oro` file of the repository, 696 programs and 85
target files and fragments (`TestEveryCorpusFileReadsInJ`), the tests' snippets and the surveys' output.
What is built and what is not, read off the reader by a probe of each form through desugaring
(2026-10-25), with the forms built since: records (ADR 0128), the primed lent result (ADR 0140),
`inout` (ADR 0135), a C call's written arguments in a target file (ADR 0131, 0132, 0141) and `cpu`
(ADR 0142):

| | built | not built |
|---|---|---|
| §1 lexical | NFC, bidi refused, gaps, every token class, §1.6's symbols with their ASCII, §1.7's line rule | **§1.4's reservation**: a word is a keyword only where the grammar takes it, so `set`, `map`, `export` and others are accepted as names |
| §2.1–2.3 files | `use … as`, `module`, `provides`, companions, `pub`, `export`, `axiom` | |
| §2.2 declarations | `fn`, `set` (variants with `success` and `relevant`), `set N = S` (a set definition, unfolded where it is used, `pub` across modules; ADR 0084, 0271), a function of the logic, which is one that calls itself, and a proof, `fn L(x̄ ∈ S̄) () where φ ensure ψ { steps }` (ADR 0230, 0268), a target's symbol of the logic, a header with no body (ADR 0200), a value, a host constant | a function of the logic of another sort than ℤ (ADR 0230) |
| §2.4 headers | binders with sets and modes, a telescope, the three result forms, `where`, `ensure`, `pure`, `index`, `variadic`, `throws` (a host that signals failure by throwing, ADR 0222), `implicit` (a host call the compiler may write, ADR 0292); `x'` in a host result (ADR 0070) and a program's, the `inout` parameter x handed back, `(x' ∈ Array(V))` (ADR 0140); the arrow as a binder's set, at a host's callback parameter (ADR 0175) and a program's definition (ADR 0178) | **a ⊆-binder in a program** (built in a target file's host declaration, `errors.AsType(E ⊆ error)`); **`x'` of an `inout` cell in a program's `ensure`**, refused as what the body does not establish; an `inout` table's `b'` is built (ensured-2026-11-30) |
| §2.6 blocks | `=`, `var … :=`, writes, concurrent (G5) and into a record (G6), a binder's claim, `expect`, a one-armed `if`, `assert φ` (ADR 0145 stage 2), a local named `fn` (ADR 0064) | |
| §2.7 expressions | application, indexing, a segment `b[lo:hi]` and `b[lo:]`, tags, tuples, a record `record { l : e }`, `r.l`, `r with { p : e }` and `zero(T)` (ADR 0128), `++`, `!=`, `out S` (G1; on a set of tables, a fresh region, ADR 0084), `xs...` (G2), `fn(a, b) { e }` and its header, a claimed parameter or result on an anonymous `fn` (ADR 0158: lifted to a definition), `inf(S)` and `sup(S)` of a range; `round(S, e)`, `round(S, e, 'mode)`, `a ÷ b` (`\div`) at a rounding's root, and the scope `round(S) { … }` (ADR 0086, numbers.md §3), membership `e ∈ S` and `e ∉ S` as a test on a set of integers, χ_S(e) (ADR 0061) | **membership in a set of tags or of products**, refused with what it is |
| §2.8 choice and iteration | `case` with and without a scrutinee, a pattern a tag, `_`, a name, an integer or Boolean literal, `x ∈ S`, a tag with a pattern on its payload, a tuple of patterns, a tag or a tuple at any depth, any of them under a guard `p if φ` (ADR 0162), or `else`; `loop`, `again`; a case in a tail (ADR 0076); `try` without a handler, with several binds; `invariant`, Hoare's rule (a cell in scope only as its `len`), a formula invariant over a frozen table's elements (ADR 0145 stage 3) and over a buffer the loop writes, its version at the head (ADR 0177) | **an obligation before a jump** (ADR 0162); **`try`'s handlers** (`else`, ADR 0057); **an invariant over a cell's value** |
| §2.9 sets | names, ranges, `Array`, `Map`, `∪`, `×`, `array { … }` both shapes, `map { k : v }`, `map(cap)`, separation `set { x ∈ S : φ }` (ADR 0061, 0084), inside a tuple, a record, a variant and a table its predicate lifted (ADR 0228), and F64 by constant bounds its interval, F64 ∩ [lo, hi] (numbers.md §2); replacement `set { e : x ∈ S, … }`, e of integers or a grid's (ADR 0229) | a separation **among a map's values, and in a variant's own constructor** (ADR 0228 item 4) |
| §2.10 formulas | the computation's boolean expressions; `∀ x ∈ S : φ`, `∃`, `⇒`, `⇔` in `where`, `ensure`, `assert` and `invariant`, a table's reads under a `∀` (ADR 0145 stages 2–3), and in a host declaration's `ensure`, believed with its evidence (L5); several binders, `∀ a, b ∈ S, c ∈ T : φ` (2026-12-28) | |
| §6 printing | §6.1, show_J for messages | **print_J**, the lossless printer: it was the translator's and went with it |

Static argument inference (ADR 0066 item 2) is built in a program's definitions ([ADR 0311](../decisions/0311-a-definition-over-sets-is-a-family.md)); a host's are given their sets.
§7's translator is deleted (step 5b); its transitional spellings are still read and no corpus file uses
them (§7).

This document is its one grammar, consolidated from the decisions of surface-design.md's eight
installments, ADRs 0050–0067. It specifies **R_J**, a rendering of [abstract.md](abstract.md) in that
document's sense (§9): a language L_J ⊂ Σ*, and maps

```
parse_J : L_J ⇀ CST_J        print_J : CST_J → L_J        abs_J : CST_J → A
```

where a concrete tree is an abstract tree decorated with layout and gaps (comments), satisfying

```
(R1)  parse_J(print_J(c)) = c          print is lossless: layout, gaps and spelling survive
(R2)  abs_J(parse_J(s)) is defined and well formed (abstract.md §3) for every s ∈ L_J
```

The semantics is abstract.md's and is not restated: this document says how each operator of Σ is
written, and nothing about what it means. Where a form is new to the abstract syntax (a nested static
λ, a primed name, a named splice), the ADR that decided it is named.

---

## 0. Sources, conflicts and gaps

### 0.1 What each decision fixes

| ADR | fixes in J |
|---|---|
| [0050](../decisions/0050-the-abstract-syntax-fits-the-semantics.md) | modes on binders; one definition with its claims; sets formed explicitly (amended, §0.2 C1); pairs; one guarded choice; indexing marked |
| [0051](../decisions/0051-a-definition-is-a-named-lambda.md) | a definition is a named λ; the result is one binder, its pattern possibly a tuple |
| [0052](../decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md), [0058](../decisions/0058-a-map-buffer-is-a-state-binder-holding-a-map.md) | a buffer and a map buffer are state binders, written in program order: `b[i] := v`, `m[k] := v`; R0–R4 |
| [0053](../decisions/0053-the-arrow-is-a-claim-on-a-host-parameter.md) | the arrow is a claim used as a set |
| [0054](../decisions/0054-let-and-local-are-one-scope.md), [0055](../decisions/0055-a-loop-variable-is-bound-by-application.md) | one scope, its binders definitional or state; J writes no head; a loop's variables are definitional |
| [0056](../decisions/0056-the-surface-is-d-or-j-and-its-choice-and-iteration.md) | one arm grammar; `again` positional; `var x := e`; a one-armed `if` |
| [0057](../decisions/0057-the-handled-bind-and-its-tail.md) | `try p = e [else arms], … { body } [else arms]`; `expect p = e else w` |
| [0059](../decisions/0059-a-tag-is-a-quoted-symbol-and-collections-have-one-former.md), [0061](../decisions/0061-separation-and-replacement-by-the-binders-place.md) | tags `'name`; one former shape `former { … }`; `Array(V)`, `Map(K, V)`; separation and replacement by the binder's place; a map's graph `map { k : v }` |
| [0060](../decisions/0060-j-set-operators-and-qualified-tags.md) | membership `∈`; an imported tag qualified `alias.'tag`; no `exposing` |
| [0062](../decisions/0062-a-header-is-a-membership-statement-and-the-logic-has-three-definitions.md) | the header as a membership statement; telescopes; one equality; `fn`, `spec`, `lemma`; `assert` and `expect`; `the` gone |
| [0063](../decisions/0063-a-type-is-a-static-value-and-instantiation-is-application.md), [0066](../decisions/0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md) | a definition over sets is a λ returning a λ, `E ⊆ S`; inference; the arrow's header; `x'`; named splices `${x}`; Code_T |
| [0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md) | files, modules, fragments; imports; `private` (item 4, superseded by [0078](../decisions/0078-a-modules-interface-is-what-it-marks-pub.md): `pub`) and `export`; one declaration form; `set`; variants as unions of tagged sets; `axiom` |
| [0065](../decisions/0065-j-writes-sets-in-tla-symbols.md), [0067](../decisions/0067-the-lexical-level.md) | TLA+'s set and logic symbols with TLA+'s ASCII; the lexical level; precedence |

### 0.2 Conflicts between the decisions, and their resolution

The installments were written over five days, each binding on the next, and consolidating them found six
places where a later decision changed an earlier one without saying so, and the translator a seventh. **The later decision governs**,
as ADR 0064's opening rule of the surface ("what comes after has to fit with what we pick now") makes
the earlier ones binding only until revised. **Confirmed by hamza, 2026-10-15** ("agree with all").

| | earlier | later | resolution in J |
|---|---|---|---|
| **C1** | ADR 0050 item 4: "a literal is never its own singleton by position" | ADR 0064 item 8: "in a set position a value denotes its singleton" (`'not_found ∪ 'exists`), decided with its derivation (the powerset monad's unit, coherent by naturality) | **ADR 0064**: in a set position (§2.9) a value denotes its singleton. The explicit former, `set { 'not_found }`, stays legal and denotes the same set. |
| **C2** | ADR 0054 item 3: "K and J write none" (no scope head); installment 2's J is "statements + braces", and `let … { }` was candidate L, not kept | ADR 0064 item 7: `let` "stays the head of a scope with a body (ADR 0054)"; ADR 0067 item 2 lists `let` as reserved | **ADR 0054**: J has no `let`. A scope is a block of statements (§2.6). 0064's sentence misread 0054; `let` leaves 0067's reserved list. |
| **C3** | ADR 0052 and 0047: a buffer from `table(n, 0)`, a copy `table(len(xs), xs)`; ADR 0056 item 8: `array(n, f)` | ADR 0059 item 3: one former shape, `array(n, f)` gone; ADR 0061 item 3: `array { e : k ∈ 0..n-1 }` | **ADR 0059/0061**: `var b := array { 0 : _ ∈ 0..n-1 }`; a copy is `array { xs[k] : k ∈ 0..len(xs)-1 }`. `table` is no word of J. |
| **C4** | ADR 0056 item 9: the set of tables is `Seq(S)` | ADR 0059 item 4: `Array(V)` | **ADR 0059**. |
| **C5** | ADR 0059 item 3 and installment 4: a map's pair `k ↦ v` | ADR 0061 items 4–5: `map { k : v }`, the colon a pair's separator in a map | **ADR 0061**. |
| **C6** | ADR 0060 item 2 (Python's set operators); ADR 0062 item 4 (`forall`, `exists`, `==>`, `<==>`) | ADR 0065, ADR 0067 item 7 | already superseded, each by name. |
| **C7** | ADR 0064 item 6: a host constant `MaxRune ∈ {1114111} = host …`, written with bare braces | ADR 0065 item 4: a set former always has its keyword, and braces with none are a block | **ADR 0065**: `MaxRune ∈ set { 1114111 } = host "utf8.MaxRune" …` (found by the translator, step 2d). |

### 0.3 Gaps: forms no decision fixed

Writing the grammar found three operators of Σ with no decided J spelling. This document proposed one
for each; **decided by hamza, 2026-10-15** ("agree with all"):

| | operator | where it occurs | proposed |
|---|---|---|---|
| **G1** | out(S), a fresh cell at an `out` parameter (ADR 0048 §6) | 37 `(out τ)` sites in the corpus | **decided:** `out Int` as an argument, the mode word before the set: `fmt.Sscan(s, out Int, out String)`. Ada writes `out` on the parameter and nothing at the call; the call needs the set, since the cell is made there. |
| **G2** | spread(e), a table passed as a variadic list (ADR 0046) | `(spread xs)` | **decided:** `xs...` as the last argument, Go's own spelling of exactly this call: `fmt.Println(xs...)`. `...` is one token, so `..` and `...` never meet (§1.6). |
| **G4** | a number unique to each use of a template, x86's labels, today's `%u` (30 sites) | `targets/windows/x64.oro` | **decided** (hamza, 2026-10-15): `${#}`, a splice no binder can be named, since `#` starts no identifier: `jno Lok${#}`. Found by the translator, step 2d. |
| **G5** | a buffer moved between places, today's `(again (mpass s a b w) a (* 2 w))`: two buffers swap each pass | 3 loops (merge-sort, freq, tally; gauntlet/surface/stores.go) | **decided** (hamza, 2026-10-15): the concurrent assignment `a, b := b, a`, Dijkstra's (1975), every right side in the state before. ADR 0052's R0 admits only a fresh table, so as written it refuses the three; a permutation of places keeps each table at one place, which is what R0 protects. Found building ADR 0052. |
| **G6** | a store into a record of a table of tuples, today's `(set (dt s) 1 v)` | 2 sites (freq, tally) | **decided** (hamza, 2026-10-15): `dt[s][1] := v`, the place extended to an index chain: the curried store is the point update at (s, 1) of the uncurried function [0,n) × Fin k → V. Found building ADR 0052. |
| **G7** | a growth call, `strconv.AppendInt(b, k, 10)`, written `b := f(b, …)` by ADR 0052's R0 | 7 growth calls, against 11 write-borrows | **decided** (hamza, 2026-10-15): one rule for every borrow: a call at a `linear` parameter rebinds the buffer, and its value is the rest of the declared result, so growth is the statement `strconv.AppendInt(b, k, 10)`, as `n = f.Read(buf)` is. Under ADR 0052's spelling, B ⊸ B would return the buffer and B ⊸ B ⊗ R would not, two readings of one shape. Found building ADR 0052. |
| **G3** | a lemma's proof steps beyond `assert` and `if` (ADR 0062 item 5) | installment 5's G4 only | **decided:** a lemma's body is a block whose statements are `assert` statements, `if`/`case` over formulas, and lemma uses `assert L(ā)`; nothing else is a proof step until a lemma needs one. |

---

## 1. Lexical structure

ADR 0067, unless named otherwise.

### 1.1 Characters

A source file is UTF-8 in Unicode Normalization Form C. **Bidirectional controls (U+202A–202E,
U+2066–2069) are refused anywhere**, comments and strings included: they make a text display otherwise
than it parses (Trojan Source, CVE-2021-42574). Line endings are LF.

### 1.2 Gaps

A gap is whitespace or a comment. **A comment is `//` to the end of the line**; there is no other kind.
A gap is never a token: the lexer erases it, and parse_J factors through Text/≡ where s ≡ s′ iff
tokens(s) = tokens(s′) (comments.md §1). The concrete tree keeps each gap on a position (abstract.md
§9.1), so print_J restores it and a translator transports it (§7).

### 1.3 Tokens

The lexer is maximal munch over these classes, in this order of precedence where two could start at
one character:

| class | spelling |
|---|---|
| **identifier** | UAX #31: a letter or `_`, then letters, digits, marks and `_`; optionally ending in one `?`. Case is significant for identity and carries no meaning (§1.5). |
| **quoted name** | `` `…` ``: any characters except a backquote, a newline and a bidirectional control, between backquotes. It names what an identifier cannot: a host operator, `` go.`>=` ``, a representation operation, `` `big+` ``. A `#` is refused in one: the names the compiler makes have it (a generated binder, a variant, a raw call), and a program's have not. |
| **integer** | decimal digits. |
| **numeral** | digits `.` digits, optionally `e`/`E`, a sign and digits; or digits and an exponent: `0.5`, `1.5e-3`, `1e9`. A `.` not followed by a digit ends the number, so `0..n` is a range. The value is the element of ℤ[1/10] the numeral denotes, exactly, at sort N (ADR 0086, numbers.md §1): `0.1` is one tenth. A `-` before a numeral is part of it, as before an integer: `-0.5` is one literal. |
| **string** | `"…"` with string-literals.md's six escapes, `\t \n \r \\ \"` and `\u{H…}`; an unknown escape is an error. A host template is a string (§2.11). |
| **tag** | `'` followed directly by an identifier: `'none`, `'other`. |
| **prime** | `'` directly after an identifier, with no space, and not followed by an identifier character: `x'`. |
| **symbol** | the operators and punctuation of §1.6. |
| **block** | after a notation's name and its arguments (ADR 0251): `{` and the text to the brace that balances it, or `#ⁿ{` and the text to the first `}` followed by n `#`, any text, no escapes. Where the opening ends its line and the closing begins one, the text is the lines between, less their common indentation. A file's notations are `m.k` for each `pub notation` k of a module m its first `use` lines name, and bare those a line asks for, `use m (k)`, and those the file declares (ADR 0258); a bare one is a keyword, but on a `use` line, after `/` or `.` and before `.`, where it is a path or a member. |

**The prime and the tag share `'`** and are told apart by one character before and one after: after an
identifier a `'` is a prime and may not be followed by an identifier character; anywhere else it begins
a tag and must be.

### 1.4 Words

**Reserved**, never an identifier: `fn set array map var loop again case if else try expect
assert use module provides pub export axiom true false`.

**Contextual**, keywords only in the clause positions the grammar gives them, identifiers everywhere
else: `where ensure invariant pure implicit index variadic throws inout out as host expr stmt call stdcall import lib checked
comma_ok success relevant calls ordered ctx receive`; `optional` after a host parameter's set, one a call may leave out (ADR 0280); `ordered` there too, of an object whose methods the host calls one after another (ADR 0284); `notation` before a name and an open parenthesis where a declaration begins, a notation's
definition (ADR 0251); `mod`, an operator only between two operands (ADR 0082); `record`
before a brace, a record's former, and `with` between a value and a brace, override (ADR 0128); and the
model's data words (`repr word pair niche narrow segment big limbs divide emulated double scalar shift wrap backend printer link build artifact data
underlying read write realize glue triple cpu runtime window console c pack size len by`, §2.12; `NULL` among a C call's arguments, C's null pointer (ADR 0131); `realize` states which declarations
interpret a language name, ADR 0088; `glue` glues another target's fragments into this one, and
`triple` is an LLVM target's triple, ADR 0093; `cpu` the CPU its ISA is taken at, ADR 0142; `runtime` names the module its code generator calls
into, ADR 0123, or a symbol it leaves free and the DLL that defines it, ADR 0194; `window` and `console` name the calls that make a program a window's or a console's, ADR 0264).

**Read and refused**, each with a message naming what replaced it (inventory.md §4): `the`, the core's
ascription, refused for a binder's claim (ADR 0069); `private`, the default since ADR 0078; and among a C call's arguments `elem`, `ref` and
`null`, which C's notation replaced, &b[lo], &x and `NULL` (ADR 0131); `cdecl`, C's default
convention, which a declaration states by naming none, and `jump`, MASM's predicate retired with it
(ADR 0174, the words audit's second pass); and `over`, ADR 0172's spelling of the arrow §2.4 already
decided, refused naming it (ADR 0175). And `_` is the wildcard (§1.5). `linear` and `kept`, a parameter's modes until ADR 0268, are refused
naming `inout` and the claim that says what is given back.

These three paragraphs are the reader's words: `TestJsKeywordsAreTheReadersKeywords`
(emit/inventory_test.go) reads every word a token is compared against in core/jparse.go and
core/jreadtarget.go, and requires the paragraphs to list that set, less the two operands of repr the target loader reads (word, narrow). `assert` is built
(ADR 0145, stage 2): `assert φ` a statement of a block, a sequent at its point, φ assumed after it. It is said of the
definition at every value its header takes, and refused where a run finds it false, whatever the calls are (ADR 0337).
The logic's symbols are `∀ x ∈ S : φ`, `∃ x ∈ S : φ`, `⇒` (right-associative) and `⇔`, below `||`,
in `where`, `ensure`, `assert` and `invariant`, and in a host declaration's `ensure` (ADR 0145 L1,
L2, L5); a formula's conjunction, disjunction and negation are the computation's `&&`, `||`, `!`. **Not built:
the reservation**: the reader takes a word as a keyword only where the grammar meets it (the status,
above).

**After `.`, any word is a member**, reserved ones included: `` java.List.set ``.

### 1.5 Spelling

A name of abstract.md's carrier 𝒩 is spelled by σ_J, which is injective per program (abstract.md §9.3):

- **`-` becomes `_`**, and a final `?` stays: `text-of` is `text_of`, `not-found?` is `not_found?`.
- **A name outside the identifier alphabet is quoted**: `` `+` ``, `` `big%-small` ``.
- **A name already holding `_` is quoted**, so that an unquoted `_` is always 𝒩's `-` and σ_J is
  invertible, not only injective: the reader's σ_J⁻¹ turns `_` back into `-` (step 3, jread-2026-10-15).
  No program name holds one; four host names do (`` `ERROR_FILE_NOT_FOUND` `` and its kin). The
  wildcard `_` is itself.
- **A program whose spelling collides** (`best-name` and `best_name`) is refused by the translator,
  naming the pair.

**Conventions**, which carry no meaning (the reader reads nothing from case): a set's name is
UpperCamelCase (`Int`, `Nat`, `Bool`, `F64`, `String`, `Array`, `Map`, `Option`, `result.Result`); values and
functions are snake_case; a host's names are spelled as the host spells them (`error`, `DirEntry`,
`ReadFile`).

### 1.6 Symbols

Each mathematical symbol has one ASCII spelling, TLA+'s; the file stores the symbol, the reader accepts
both, and print_J writes the symbol (ADR 0065).

| symbol | ASCII | | symbol | ASCII |
|---|---|---|---|---|
| `∈` `∉` | `\in` `\notin` | | `∀` `∃` | `\A` `\E` |
| `∪` `∩` `∖` | `\cup` `\cap` `\` | | `⇒` `⇔` | `=>` `<=>` |
| `⊆` `⊂` | `\subseteq` `\subset` | | `×` | `\X` |
| `⊕` | `\oplus` (xor, ADR 0082) | | | |

The ASCII operators and punctuation:

```
+  -  *  /  %  ^  ++          arithmetic, concatenation, power (ADR 0185)
&  |  ~  <<  >>  mod          the Boolean operations, the shifts, the Euclidean remainder (ADR 0082)
==  !=  <  <=  >  >=           comparison (no chains)
&&  ||  !                      the computation's connectives
=  :=  ->  :  ,  ;  .  ..  ... binding, writing, arms, formers, separators, member, range, spread
(  )  [  ]  {  }               application and grouping, indexing, blocks and formers
```

Maximal munch decides `...` before `..` before `.`, `:=` before `:`, `==` before `=`, `<=>` before
`<=`, `=>` before `=`, `->` before `-`, `<<` before `<`, `>>` before `>`, `&&` before `&`, and `||` before `|`.
An integer literal may be hexadecimal, `0x` or `0X` and hexadecimal digits (`0xEDB88320`); it is the
same integer as its decimal spelling. `mod` is an operator only between two operands (§1.4). A backslash begins only a TLA+ ASCII name or set difference
`\` followed by a space.

### 1.7 Lines

**A newline ends a statement, unless it cannot** (Scala 3's rule): not inside `( )` or `[ ]`; not after a
token that cannot end an expression (a binary operator, `,`, `=`, `:=`, `->`, `:`, `(`, `[`, `{`); not
before a token that cannot begin a statement (`where`, `ensure`, `invariant`, `else`, `)`, `]`, `}`, a
binary operator, `->`). `;` separates statements on one line. Braces do not suppress newlines: a block
holds statements.

---

## 2. Grammar

EBNF, with `X?` optional, `X*` and `X+` repetition, `X ("," X)*` written `X,+`. Terminals are quoted;
`NL` is a statement-ending newline or `;` (§1.7).

### 2.1 A file

```
file        ::= item*
item        ::= use | module | provides | declaration | axiom | model
use         ::= "use" path ("as" ident)? ( "(" ident,+ ")" )?     the names in parentheses notations of the module, written bare in the file (ADR 0258); on one line
path        ::= ident ("/" ident)*
module      ::= "module" path "{" item* "}"
provides    ::= "provides" ident path "{" item* "}"
```

- **A library or entry file is one theory, named by its path**: it has no header (ADR 0064 item 1). A
  `module` inside it is a child: a companion (§2.3), an entry file's further module, or in a library
  file P its child P/X, reached by `use P/X`, a path naming one module (ADR 0166).
- **A target file is a set of fragments**: its outermost `module` names its module by absolute path, and
  the target is its directory; elsewhere a fragment is `provides TARGET PATH { … }` (ADR 0064 item 2).
- **`use p` binds p's last segment; `use p as a` binds a.** The tree always carries the alias; print_J
  omits one equal to the default (ADR 0064 item 3). In `use`, `/` separates path segments.

### 2.2 Declarations

```
declaration ::= markers ( fn_decl | set_decl | value_decl )
markers     ::= ( "pub" | "export" )*                 each at most once, in either order
fn_decl     ::= "fn" name params result? clause* body
set_decl    ::= "set" name params? "=" expr marker*
value_decl  ::= binder "=" ( expr | host_body )
marker      ::= "success" tag | "relevant"
axiom       ::= "axiom" expr
name        ::= ident | quoted
```

- **`pub` puts a name in its module's interface; private is the default** (ADR 0078): an importer sees
  the reduct to the `pub` names, a `pub` variant's tags among them, and an unmarked declaration is
  private to its file or nested `module`. `private` is refused, naming the rule.
- **`export` marks an entry point, and only that**: when its module is the one compiled, the build
  compiles it into a host function, and the host takes on its claim; in a file reached by `use` it is not
  the program's (ADR 0064 item 5, ADR 0078). `pub export fn f` is both.
- **`fn f(…) … { e }` is the tree of `f = fn(…) … { e }`**, def(f; λ); print_J writes the named form
  (ADR 0064 item 7).
- **`set S = e` is `S = e` with the claim S ∈ subsets(any)**, optional except on a host body, where it
  makes the body a carrier; `set F(T, …) = e` is a set-valued function, `fn F(T, …) (subsets(any)) { e }`
  (ADR 0064 item 7), built as an abbreviation unfolded at F(ā) by substitution, `pub` across modules
  (ADR 0180). A **variant** is a set definition whose right side is a union of tagged sets, its
  markers after it: `set Result(T, E) = 'ok(T) ∪ 'err(E) success 'ok relevant` (item 8).
- **A value**: `cap = 4096`, `C = 2^62 - 1`; a host constant's value is its claim,
  `MaxRune ∈ set { 1114111 } = host "utf8.MaxRune" import "unicode/utf8"` (item 6; §0.2, C7).
- **`axiom`** states an inclusion, `axiom NumError ⊆ error`, `axiom File ⊆ Reader ∩ Writer`; only in a
  target file or a fragment (ADR 0064 item 9).

### 2.3 Companions

A child `module` whose name is a set's in its parent is that set's companion (theories.md §3.3): its
definitions are the set's operations, its constructor among them as `new` (ADR 0063).
**What a construct binds is a name**: a definition's parameter, a loop's variable, a `var`, a table's index, a quantifier's variable. A literal there is refused, since a definition has one body and its cases are the arms of a `case`.

`self` is an ordinary parameter name, conventional for the value an operation acts on. `alias.T.m`
names member m of T's companion: `fs.DirEntry.Name(ent)`.

### 2.4 Headers and binders

```
params      ::= "(" binder,* ")"
result      ::= "(" ")" | "(" set_expr ")" | "(" binder,+ ")"
clause      ::= "where" formula | "ensure" formula | "pure" | "implicit" | "index" | "variadic" | "throws"
binder      ::= pattern ( "∈" set_expr | "⊆" set_expr )? mode?
mode        ::= "inout" | "out" | "optional"
arrow       ::= "fn" params result? clause*
```

- **The header is the membership statement** f ∈ Π(x̄ ∈ {x̄ ∈ S̄ : φ}). {r ∈ U : ψ} (ADR 0062 item 1):
  binders with their sets, the result, `where φ`, `ensure ψ`, then markers. Each clause stands once: a second `where` or
  `ensure` is refused, and `&&` joins what two would say.
- **The result**: `()` the unit; `(U)` a set alone; `(r ∈ U)` a named result, which ψ may use; a group
  `(q ∈ Int, m ∈ 0..b-1)` the tuple pattern tuple(q, m) ∈ Int × 0..b−1. In the result position a lone
  name is a set; a named result needs `∈`.
- **A binder list is a telescope**: a binder's set may name the binders before it,
  `fn get(a ∈ Array(Int), i ∈ 0..len(a)-1)` (ADR 0062 item 2). A relation between binders is a `where`.
  So may a result's set, over every parameter, `(r ∈ 0..n-1)`, and a function's result, over the parameters before it and
  its own, `h ∈ fn(k ∈ 0..n-1, j ∈ 0..k) (0..k+n) pure`; and a table's elements, `Array(0..n-1)`, where the parameters'
  own sets bound the ends, since what an element is held in is chosen from them (`core/telescope.go`). A result's set may
  name the results before it, `(count ∈ 1..n, i ∈ 0..count-1)`, and any end the file's numbers, `0..CAP * n - 1`.
- **`x ∈ S` ranges over values, `E ⊆ S` over sets** (E ∈ 𝒫(S)), and a binder with neither claims
  nothing (ADR 0062 item 8; ADR 0066 item 1). Go's `[E any]` is `E ⊆ any`.
- **A mode follows the set**: `c ∈ Array(Bool) inout`, `x ∈ Int inout`. `inout`, a place lent for the
  call, only on a parameter (ADR 0052, 0268); a result that is its caller's own says `ensure r ↦ _`. A mode is what a program observes of a binder; how a C function receives a
  struct, its value or `const T*`, is not, and is the call's argument term `ref(x)` (ADR 0130).
- **The arrow is a λ's header without its body**, used as a binder's set:
  `cmp ∈ fn(a ∈ elems(x), b ∈ elems(x)) (Int) pure` (ADR 0066 item 4). **Built in a definition's
  arrow, a set given to another and a claim** (ADR 0231, `c ∈ order.Preorder(elems(t))`), **and at a host
  declaration's callback parameter** (ADR 0175): `f ∈ fn(x ∈ elems(a)) () ordered calls 0..len(a)`,
  `elems(a)` the image of an earlier binder a, its set a's element set, and `calls 0..len(a)` the
  host's count bounded by a's length. **At a program's own definition** (ADR 0178): `c ∈ fn(u ∈ S,
  v ∈ S) (R) pure`, its codomain the `where` sentence ∀ u ∈ S : ∀ v ∈ S : c(u, v) ∈ R, owed at
  each call with c the argument; `pure` makes c a function symbol of the logic (congruence, a ∀
  over its arguments instantiated at them, a let of its application a ground equation), owed at a
  call by a λ that writes no captured cell and runs no effect; what it writes in a table it makes is none (ADR 0315). A codomain `()` claims nothing.
  **A host's arrow may have a `where`** (ADR 0200), over its own parameters and the call's others, what the host promises of what it
  gives: `swap ∈ fn(i ∈ 0..2^63-1, j ∈ 0..2^63-1) () where i < n && j < n ordered`.
- **A function given to a host may be kept** unless its header says it is given back when the call ends, `ensure f' ↦ _`
  (ADR 0191, 0193, 0268; callbacks.md §9).

### 2.5 Bodies

```
body        ::= block | "{" host_body "}"
host_body   ::= "host" ( "expr" | "stmt" )? ( string | c_call ) host_clause*
host_clause ::= "import" string+ | "lib" string | "checked" ident | "jump" string string? | "comma_ok"
c_call      ::= "call" ident ( "(" ( c_arg ( "," c_arg )* )? ")" )? "stdcall"?
c_arg       ::= ident | "&" ident | "&" ident "[" ident "]" | "len" "(" ident ")" | "NULL" | "..."
```

A host body is a definition's body, in a target file or a fragment; it may sit only under ⊆-λs (ADR
0066 item 10). Its template is §2.11's. **A C function's body is its call** (ADR 0094, 0131): the C
identifier and its arguments as C writes them, each read as a term over the declaration's
parameters and results (llvm.md §6a): a parameter, `&x` (a struct parameter's `const T*`, or a
result's out-cell), `&b[lo]`, `len(s)` and `NULL`, and the prototype's own `...` where what follows it is the call's. With no argument list the arguments are the
parameters in order. An operation's body names its kind, `expr` or `stmt`; a set's
carrier and a constant's spelling have none: `set NumError = host "*strconv.NumError"`.

### 2.6 Blocks and statements

```
block       ::= "{" ( statement NL )* expr? "}"
statement   ::= binder "=" expr                       a definitional binder
              | "var" ident ":=" expr                 a state binder: a cell, a buffer or a map buffer
              | place ("," place)* ":=" expr ("," expr)*   a write; several, concurrent (G5)
              | "fn" name params result? clause* block a local named λ
              | "expect" pattern "=" expr "else" expr
              | "assert" formula
              | expr
place       ::= ident ( "[" expr "]" | "." ident )*    a whole value, an element, a record's component (G6, ADR 0128), an element of a table that is one (ADR 0310); not `b[i].l[j]`, b's elements being values
```

- **A block is scope(b̄; e)** (ADR 0054): its binders are definitional (`=`) or state (`var … :=`), in one
  sequence, and its value is its last expression, or `()` when it ends in a statement. **There is no
  `let`** (§0.2, C2).
- **A definitional binder may rebind a name**, a nested scope by the monoid action's law; a state
  binder's name is bound once in its region (ADR 0054 item 2).
- **`var b := e` makes a buffer when e is a fresh table, a map buffer when e is `map(cap)`, and a cell
  otherwise** (ADR 0052, 0058); R0–R4 hold of a buffer and a map buffer. `b[i] := v` and `m[k] := v` write
  an element, `dt[s][1] := v` a component of a table of tuples' record, `x := e` the whole value
  (spec/local.md §2.1).
- **`a, b := b, a` is a concurrent assignment**: every right side is evaluated in the state before,
  then every place written (Dijkstra 1975). It is how a buffer moves between places: the moves form a
  permutation, so no table has two places (R0).
- **A call borrows a buffer passed at an `inout` parameter** and the buffer holds the callee's last
  value of it after the call; the call's value is the rest of the result. `strconv.AppendInt(b, k, 10)`
  is a statement, and `n = f.Read(buf)` binds the count (G7).
- **A binder may carry a claim**: `b ∈ 0..255 = src[i]` (ADR 0062 item 7).
- **`fn f(x̄) H { e }` is the binding `f = fn(x̄) H { e }`** (ADR 0051, 0064), its header a λ's (ADR
  0158), with the premise f ∉ FV(λ): a binding's name is not in scope in its value, so a mention would
  be an earlier f where the form says a definition, which may not mention itself (ADR 0014). It is
  refused, and `f = fn …` states the other reading. A mode on its parameter is refused, as on any λ.
- **`expect p = e else w`** abandons with w when e does not match p (ADR 0057 item 4); **`assert φ`**
  proves φ from the path's facts and adds it, and is erased (ADR 0062 item 6).

### 2.7 Expressions

```
expr        ::= literal | name | qualified | tag_expr | prime
              | "(" ")" | "(" expr ")" | "(" expr "," expr,+ ")"
              | expr "(" arg,* ")"                     application
              | expr "[" expr "]"                      indexing
              | expr "." ident                         a record's projection (ADR 0128)
              | expr "with" "{" path ":" expr ("," path ":" expr)* "}"   override (ADR 0128)
              | "zero" "(" set_expr ")"                a record set's zero (ADR 0128)
              | lambda | former | "map" "(" expr ")"
              | if_expr | case_expr | loop_expr | try_expr | block
              | prefix expr | expr infix expr
              | quantified                             (in a claim position only)
              | notation ( "(" arg,* ")" )? block      a notation's application (ADR 0251), computed while compiling, whether or not anything reads it; a sum with a success is eliminated there, its failure refused at the byte it names. One declared `pub notation k(… w ∈ String, of) … { … }`, the two on the line of its name, is given `of` too: of(a, e) is the program's expression written at the text's bytes a..e − 1, read in the scope the block stands in, where k asks for it; what of k depends on the text alone is computed while compiling still (ADR 0304)
qualified   ::= ident ( "." member )+                  a module's member, when ident names a module
notation    ::= ident "." ident | ident                a `pub notation` of a module its first `use` lines name; bare, one a `use` line asks for or the file declares
path        ::= ident ( "." ident )*
member      ::= ident | quoted | reserved_word
tag_expr    ::= ( ident "." )? tag ( "(" expr,* ")" )?
prime       ::= ident "'"                              (in an `ensure` only)
arg         ::= expr | expr "..." | "out" set_expr     (G2, G1)
literal     ::= integer | numeral | string | "true" | "false"
lambda      ::= "fn" params result? clause* block
if_expr     ::= "if" expr block ( "else" ( block | if_expr ) )?
```

- **Application is `f(x)`, indexing `t[i]`**, two operators (ADR 0050 item 6); a static application is an
  application, `errors.AsType(strconv.NumError)(err)`, and an inferable static argument may be omitted
  (ADR 0066 item 2; [ADR 0311](../decisions/0311-a-definition-over-sets-is-a-family.md)).
- **A tuple is `(a, b)`, the unit `()`**; `(e)` is grouping. String concatenation is `++`.
- **A record is `record { l : e, … }`**, projected `r.l`, updated `r with { l : e, l.m : e }` along
  prefix-free paths, its zero `zero(T)` (ADR 0128, data.md §4). `a.b` is a projection when `a` is a
  value and a member when `a` names a module: one namespace, the binder decides.
- **A tag is `'name`**, an imported one `alias.'name`, a module's own and the language's unqualified
  (ADR 0059, 0060): `result.'err(e)`, `'some(v)`, `'none`.
- **A one-armed `if c { a }` is if(c; a; ())**, a statement whose value is the unit (ADR 0056 item 6).
- **A λ** `fn(a, b) { e }` written at a call takes its claim from the parameter it is passed to
  (ADR 0066 item 5). **A λ with a header**, `fn(a ∈ S) (R) where φ ensure ψ { e }`, claims what a
  definition's header does (ADR 0051, 0158): its domain an obligation at each application, its result
  decided for every argument the domain admits; at a host's callback parameter it meets the host's
  claim by the arrow's subsumption, the host's domain inside its own (contravariant) and its answers
  inside the host's result (covariant).

### 2.8 Choice, iteration and the handled bind

```
case_expr   ::= "case" expr? "{" ( arm NL )+ "}"
arm         ::= pattern ( "if" expr )? "->" expr       with a scrutinee
              | expr "->" expr                         without one: a guard
              | "else" "->" expr
loop_expr   ::= "loop" ( ident "=" expr ),* ( "invariant" formula )? "{" ( ( loop_arm NL )+ | block_body ) "}"
loop_arm    ::= ( expr | "else" ) "->" tail
tail        ::= expr | "again" "(" expr,* ")" | "round" "(" set_expr ")" block
              | "{" ( statement NL )* tail "}"
              | try_expr
try_expr    ::= "try" t_bind,+ block ( "else" handler )?
t_bind      ::= pattern "=" expr ( "else" handler )?
handler     ::= arm | "{" ( arm NL )+ "}"
pattern     ::= "_" | ident | literal | ( ident "." )? tag ( "(" pattern,* ")" )?
              | "(" pattern "," pattern,+ ")" | ident "∈" set_expr
```

- **One arm grammar** for `case` (ADR 0056 item 2): with a scrutinee an arm is a pattern with an optional
  guard; with none, `case { … }` is the guarded choice and an arm is a guard. `else` is the last arm.
- **A loop's variables are definitional**, bound at entry and at each `again` by application (ADR 0055):
  `loop i = 0, s = 0 { … }`; with none, `loop { … }`, its state is (). Its arms are guards over them, or it is a block that
  says `again` in its tail, the one arm `else`: `loop n = 0 { receive { 'add(k) -> again(n + k) } }`; `again(…)` is positional and appears only in
  a tail (abstract.md W3). An invariant is optional, `invariant I`, absent meaning ⊤. It is a claim
  decided at the loop by Hoare's rule: I(z⃗) on the initial values, and I(x⃗′) at every `again` assuming
  I and the arm's guard; then I holds at every iteration and is assumed in the body. Its variables are
  the loop's; a buffer or cell in scope appears in I only as `len(b)`, which no store changes. A
  claim never prints: I is logic, decided and erased (ADR 0049). It is said of the definition at every value its
  header takes, and refused where a run finds it false, whatever the calls are (ADR 0333).
- **A tail** is an expression, an `again`, a block whose statements end in a tail, a `try` whose body
  is a tail, or a `case` or an `if` whose arms are tails (ADR 0076, 0202): the tail sort is closed under a
  sum's eliminator, 𝔹's among them, each arm running once. A choice with an arm that jumps stands only where a tail may.
  So does a rounding's scope, `round(S) { t }` with t a tail (ADR 0328): it rounds what is written in t, `again`'s arguments too.
  A `try`'s handler arms leave the loop with their value (ADR 0057 item 5; by ADR 0076 item 5 they are
  tails too, when handlers are built).
- **`try p₁ = e₁ [else h₁], … { body } [else h]`** is the handled bind, a group of n binders n nested
  binds; with no handler a failure passes through re-built (ADR 0057 items 1–2). Bind is associative,
  so `try b₁, …, bₙ { e }` = `try b₁ { try b₂, …, bₙ { e } }`, each bᵢ seeing the names bound before it.
- **A pattern's name always binds and a tag never does** (ADR 0059 item 1); `x ∈ S` binds x at S's sort.
- **A pattern is a subset of the scrutinee's set and the arms a partition** (ADR 0162): arm i receives
  Dᵢ = Pᵢ ∖ (P₁ ∪ … ∪ Pᵢ₋₁). An arm with Dᵢ = ∅ on constant patterns is refused. With no `else`, the last
  arm has no test, and Dₙ ⊆ Pₙ is decided on the patterns or proven at that arm from the path's facts.

### 2.9 Sets

```
set_expr    ::= expr                                   an expression whose value is a set
former      ::= "array" "{" ( expr,* | expr ":" binder ) "}"
              | "set" "{" ( expr,* | binder ":" formula | expr ":" binder,+ ) "}"
              | "map" "{" ( expr ":" expr ),* "}"
              | "record" "{" ( ident "∈" set_expr ),+ "}"       a record set (ADR 0128)
              | "record" "{" ( ident ":" expr ),+ "}"           a record value, its graph
range       ::= expr ".." expr | expr ".." | ".." expr          an end omitted is unbounded (ADR 0077)
```

- **A set is a static value** (ADR 0063), so a set expression is an expression: a name (`Int`,
  `Array(E)`, `fs.DirEntry`), a range `0..255`, `-2^63..2^63-1`, an unbounded one `0..` or `..0`, `Nat` (↑0, `0..` by definition,
  TLA+'s; ADR 0079), `∅` or `\emptyset` (the empty set; a function into it never returns, ADR 0090),
  a former, the set operators `∪ ∩ ∖ ×`,
  a set-valued application (`result.Result(FileInfo, error)`, `elems(x)`), or an arrow (§2.4); a
  separation may range over an arrow, `set { c ∈ fn(u ∈ S, v ∈ S) (Int) pure : φ }` (ADR 0180), and a record set
  may have an arrow at a label, as a definition's parameter's set (ADR 0298, data.md §4.5).
- **A former always has its keyword**, and braces with none are a block (ADR 0065 item 4):
  `array { 2, 3, 5 }` a table's graph; `array { e : k ∈ 0..n-1 }` a table by a rule, the ordered image;
  `set { x ∈ S : φ }` separation, `set { e : x ∈ S }` replacement, by the binder's place (ADR 0061);
  `map { 1 : 10, 2 : 20 }` a map's graph; `map(cap)` an empty map buffer's value.
- **`S ⊆ T` is a test in a condition alone**, an `if`'s or an arm's, itself or under `&&`, `||`, `!`: S is known while compiling, and so is the answer ([ADR 0314](../decisions/0314-a-condition-may-ask-what-its-set-is-a-part-of.md)).
- **`case S { … }` of a set a definition is given has an arm for each way a set is made**: a set, read as `S ⊆ it`; `A × B`; `Array(T)`; `record { l ∈ T }`, where `array { e : l }`, `record { l : e }` and `x.l` go over
  the fields; `'c(T)`, where `case x { 'c -> d; 'c(y) -> e }` goes over the constructors, `case w { 'c -> d; 'c(U) -> e; else -> f }`, w a text, takes the one w names, U the set it holds, and `'c` in either's arms is that constructor; `Option(T)`; `D(k, T)` and `fixed(d, T)`, the numbers with a point, k and d a whole number there and T their range; and `else`, last. The first S fits is the body, chosen while compiling, and the definition may call itself at a
  part's set ([ADR 0317](../decisions/0317-a-definition-may-be-by-the-cases-of-its-set.md)).
- **A set position** is a binder's set, the right side of `∈`, `∉`, `⊆` and `⊂`, an operand of `∪ ∩ ∖ ×`,
  and a `set` definition's right side. **There a value denotes its singleton**, η(v) = {v}, and a tag
  applied to a set its image, 𝒫(c)(S) = {c(s) : s ∈ S} (ADR 0064 item 8; §0.2, C1):
  `'not_found ∪ 'other(error)`.

### 2.10 Formulas

```
formula     ::= expr                                   a boolean expression
              | quantified | formula "⇒" formula | formula "⇔" formula
quantified  ::= ( "∀" | "∃" ) binder,+ ":" formula
```

`∀ a, b ∈ S, c ∈ T : φ` is `∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ T : φ`: a set may name an earlier binder, `∀ a ∈ 0..n, b ∈ 0..a : φ`, and the one set of
several names names none of them. A name is bound once.

**A set is an argument of the logic's functions**, `associative(S, op)` with S a range, a named set, a union or a separation: the
parameter is written with no `∈`, and stands after `∈` in the body (ADR 0308). In a computation it is refused, a set having no representation.

A formula's own forms (quantifiers, `⇒`, `⇔`, membership in a set the computation cannot decide, a
call of a function of the logic, `==` at a sort the computation cannot compare, and a primed name) stand only in a claim
position: `where`, `ensure`, `invariant`, `assert`, the body of a function of the logic or of a proof, and a `set { … : φ }`
the program does not compute (abstract.md W6). `==` is the logic's ≐ in a claim and the computation's
equality elsewhere (ADR 0062 item 3). `&&`, `||` and `!` serve both. `a != b` is derived,
`!(a == b)`, and erased by the reader as `!` is (shape-2026-10-21: until then it read as an
application of a name `!=` that nothing binds).

### 2.11 Host templates

A template is a string whose holes are **named splices** (ADR 0066 items 9–10):

- `${x}` splices the binder x in scope: a value parameter by its argument's host code, a ⊆-binder by its
  host spelling in that position together with its imports, the result binder by its destination;
- `${#}` is a number unique to each use of the template, for a label (G4);
- a register view is a suffix, `${r:b}`, `${r:e}`;
- only `${` opens a splice; a lone `$` is text, and a literal `${` is `$${`.

The template denotes a concatenation in Code_T = Σ* × 𝒫(Requirement): text concatenated, requirements
united, rendered into the file once.

### 2.12 The model's data

In a target file or a fragment only, the model's declarations keep their words, with the notation's sets
(ADR 0064 item 10): `repr 0..2^8-1 host "byte"`, `repr -2^63..2^63-1 word`, `repr error niche host expr
"%s == nil"`, `backend go`, `link "kernel32"`, `axiom ∀ a ∈ Array(A) : len(a) <= N`, `underlying T 0..255`,
`repr big host`. Their grammar is target-files.md §1's; this document does not restate it. **A template in the model's data keeps
target-files.md's positional holes**, `%s`: the model's forms bind no names to splice, so §2.11's named
splices are a host declaration's. A name another module of the model declares is written with its path
quoted, σ_J's fallback for what is no identifier: `` axiom File ⊆ `go/io`.Reader ``; a name in the
fragment's own module is written bare.

---

## 3. Precedence

Highest first (ADR 0067 item 8):

| level | operators | associativity |
|---|---|---|
| 1 | application `f(…)`, indexing `t[i]`, prime `x'`, member `a.b` | left |
| 2 | `^` | right |
| 3 | prefix `-`, `!`, `~` | — |
| 4 | `*` `/` `%` `<<` `>>` `&` `mod` | left |
| 5 | `+` `-` `++` `\|` `⊕` | left |
| 6 | `..` | none |
| 7 | `×` | none |
| 8 | `∪` `∩` `∖`, one level, mixed only in parentheses | — |
| 9 | `==` `!=` `<` `<=` `>` `>=` `∈` `∉` `⊆` `⊂`, and `x ↦ _` (an `ensure`, of a result or of a parameter's `x'`: believed of a host's declaration, decided at a function's body; and in a host declaration's `where`, of a parameter the call takes; and `k ↦ x` in an `ensure`, of a result that holds the parameter x; ADR 0191, 0261, 0292) | none: no chains |
| 10 | `&&` | left |
| 11 | `\|\|` | left |
| 12 | `⇒` | right |
| 13 | `⇔` | none |
| 14 | `∀ … :` and `∃ … :`, their body as far right as it can extend | — |

`=`, `:=`, `->`, `:` and `,` are not operators: they belong to statements, arms, formers and lists.

---

## 4. From J to the abstract syntax

abs_J, operator by operator (abstract.md §2):

| J | Σ |
|---|---|
| `x`, `42`, `"s"`, `true` | variable, literal |
| `fn(b̄) (r ∈ U) where φ ensure ψ { e }` | lam(b̄; r ∈ U; φ; ψ; e) |
| `fn f(…) … { e }`, `f = …` at a module's level | def(f; e) |
| `fn f(E ⊆ B) { fn(…) … { e } }` | def(f; lam(E ∈ subsets(B); lam(…; e))) |
| `f(a, b)`, `f(T)(x)` | app(f; a, b), app(app(f; T); x) |
| `t[i]` | index(t; i) |
| `{ x = e; var y := e′; b }` | scope(x = e, y := e′; b) (ADR 0054; today let and local) |
| `y := e`, `b[i] := v` | assign(y; e), assign(b[i]; v) |
| `case e { p if φ -> a; else -> c }` | case(e; p if φ → a, _ → c) |
| `case { φ -> a; else -> c }` | case(tuple(); _ if φ → a, _ → c), cond's equation |
| `if c { a } else { b }`, `if c { a }` | if(c; a; b), if(c; a; tuple()) |
| `loop i = 0 invariant I { φ -> t; else -> t′ }` | loop(i = 0; I; _ if φ → t, _ → t′) |
| `again(a, b)` | again(a, b) |
| `try p = e else h { b }` | bind(p; e; h; b) (ADR 0057) |
| `expect p = e else w` | expect(p; e; w; …) over the rest of the block |
| `set { x ∈ S : φ }`, `set { e : x ∈ S }` | compr(x ∈ S; φ), image(x ∈ S; e) |
| `e ∈ S` in a computation, in a claim | mem(e; S), the formula e ∈ S |
| `assert φ` | assert(φ; rest of the block) |
| `b ∈ S = e` | the binder b ∈ S over e, a claim: an obligation (a range marked as a parameter's range is, ADR 0028), proven or refused, then the(S; e) the IR reads; built (ADR 0069). `the` itself is not J |
| `(a, b)`, `()` | tuple(a, b), tuple() |
| `'c(e)`, `alias.'c(e)` | the tag c applied, resolved in the module that owns it |
| `array { 2, 3 }`, `array { e : k ∈ 0..n-1 }` | Σ₀'s `array(2, 3)`, `table(n; λk. e)` |
| `map { 1 : 10 }`, `map(cap)` | Σ₀'s `map` graph, an empty map of capacity cap |
| `∀ x ∈ S : φ`, `φ ⇒ ψ` | the formulas ∀ x ∈ S. φ, φ ⇒ ψ |
| `x'` in `ensure` | the inout binder x's value on exit (ADR 0066 item 7) |
| `set S = e` | def(S; e) with the claim S ∈ subsets(any) |
| `set S = 'a ∪ 'c(T) success 'a relevant` | variant(S; ; a(), c(T); success a; relevant) |
| `{ host expr "t" import "p" }` | host(expr; t; import p) |
| `use p as a`, `module p { … }`, `provides T p { … }` | use(p; a), module(p; …), provides(T; p; …) |
| `pub`, `export` | the interface I, the reduct an importer sees; an entry point, in E (ADR 0078) |
| `axiom T ⊆ I` | the model's inclusion axiom (Σ_T) |
| `f(xs...)`, `f(out S)` | app(f; spread(xs)), app(f; out(S)) (G1, G2) |

The operators abstract.md derives (if, cond, seq, the connectives, try, expect, bind) are written as
their derived forms; the equation is applied by abs_J.

---

## 5. Well-formedness that belongs to J

abstract.md §3's conditions W1–W11 apply to abs_J's image. These are added, each checkable on the
concrete tree:

| | condition |
|---|---|
| **J1** | `again` appears only in a loop arm's tail (W3's sort, read off the grammar of §2.8). |
| **J2** | A primed name `x'` appears only in an `ensure`, and x is an `inout` binder of that header; and, in a host declaration's result, as `p' ∈ S`, the storage an `inout` table p hands back (ADR 0070). |
| **J3** | `^`'s exponent is a natural number: `x ^ n` owes `n >= 0` at the call, as a divisor owes being nonzero (ADR 0185). Both operands static, it folds. |
| **J4** | A ⊆-binder of a computation's λ takes only a static set (Law S); a host body lies only under ⊆-λs. |
| **J5** | A host body, an `axiom`, the model's data, a header with no body and a `where` after an arrow appear only in a target file or a fragment. |
| **J6** | `pub` and `export` appear only on a declaration at a module's level, each at most once. |
| **J7** | A quantifier, `⇒`, `⇔`, a primed name and a call of a function of the logic appear only in a claim position (W6); a header with no body, a target's symbol of the logic (ADR 0200), not in an `invariant`, which would keep a fact past the call it is of. |
| **J8** | A name is spelled by σ_J injectively: a program in which two names spell alike is refused. |
| **J9** | A `var` binder's initializer satisfies R0 when the binder is written element-wise (ADR 0052). |

---

## 6. Printing

print_J is the inverse of parse_J on concrete trees (R1). Where L_J has two spellings of one tree,
**print_J writes one, the canonical spelling**:

| spellings of one tree | print_J writes |
|---|---|
| `use go/os as os`, `use go/os` | `use go/os` |
| `f = fn(x) { e }`, `fn f(x) { e }` | `fn f(x) { e }` |
| `\cup`, `∪` (every §1.6 pair) | the symbol |
| `slices.SortStableFunc(Int)(idx, c)` with Int inferable, and without it | without it |

A spelling that reads to a different tree is not a synonym and is printed as written: `set S = e` and
`S = e` (a claim, and none), `b ∈ S = e` and `b = e`.

**Layout**: four spaces per level; one statement per line; a block's closing brace on its own line
unless the block fits on one line; arms aligned at `->`. Layout is decoration (abstract.md §9.1), so a
file printed in another layout reads to the same abstract tree.

### 6.1 Messages

A diagnostic is a function of the program, so what it quotes is J (jmsg-2026-10-20, `core/jshow.go`):

- **a name** by σ_J (§1.5): `io.print_line`, ``go.`>=` ``, a module path quoted, `` `go/fmt`.Println ``;
- **a set** by J's formers: `0..9`, `-2^63..2^63-1`, `0..`, `Array(0..255)`, `Map(Int, F64)`,
  `Int × Bool`, `()`; an end too long to read keeps its size, `1.234e400 (401 digits)`;
- **a term** of the core by J's expressions, the inverse of D on D's image: a redex is a block
  `{ x = e; b }`, a Church tuple its pair, the connectives and comparisons infix (`=` as `==`), a
  right-nested chain of `if` a `case { φ -> a; … }`, a loop `loop x = z { … }` whose negated guards
  D normalized come back as `!c -> …`, a store `b[i] := v`, an integer in decimal (a power folds
  with its neighbours when read); an indexing a message knows is one is `t[i]`.

The law, tested on every corpus definition: **parse_J(show_J(t)) = t** for each core term t that D
makes and that holds no name the compiler made (`#…`) or ascription. A message's own words name J's
forms: `` `use go` ``, `fn f() { … }`, `` `axiom T ⊆ I` ``, `` `repr LO..HI word` ``, `` `x := v` ``.
Not rendered: the prover's fact log after `known:` (the linear fragment's notation, `-i + n + -1 <= 0`),
an interval `[lo, hi]`, the IR's own messages about its text, and a raw form a loader quotes after
`got`.

---

## 7. From today's notation

**Historical**: the translator ran once, moving the corpus to J (jswitch-2026-10-16), and was deleted
with today's reader in step 5b (jswitch5b-2026-10-16). This section records what it did. The
transitional spellings of the last paragraph are still read; no corpus file uses them, and three tests do.

The translator was tr_{T→J} = print_J ∘ (id × transport) ∘ μ (abstract.md §9.2, §10). It carries every
gap to its abstract position, `;` becoming `//`, and a comment that quotes code stays as written. It
rewrites, mechanically:

| today | J |
|---|---|
| a name with `-` | σ_J: `_` |
| `(module X)` in a library file | nothing |
| `(target T (module P …))` | `module P { … }` |
| `(export f …)` in a library | public by default; `private` on each definition not listed (then: ADR 0078 made private the default, and `pub` marks the listed ones) |
| `(export main)` in an entry file | `export fn main()` |
| `(sig f …)` beside `(def f …)` | one `fn f(…) … { … }` |
| `(sig f … (host k "t" …))` | `fn f(…) … { host k "t′" … }`, t′ with `%s`, `%n`, `%r` and `%tᵢ` named, `%u` as `${#}`; a parameter given only its set named `a`, `b`, … |
| `(implements P.T I…)` beside `(module P …)` | `axiom T ⊆ I ∩ …` inside `module P { … }` |
| `(type N (host "s"))`, `(type N S)` | `set N = host "s"`, `set N = S` |
| `(const N v (host "s" …))` | `N ∈ set { v } = host "s" …` |
| `(variant (n T…) (c S…)… (success c) (relevant))` | `set N(T…) = 'c(S…) ∪ … success 'c relevant` |
| `(implements T I…)` | `axiom T ⊆ I ∩ …` |
| `(sig (f (E (subsets B))) …)`, `(def f (E) (fn …))` | `fn f(E ⊆ B) { fn(…) … }` |
| `(int lo hi)`, `(pow 2 k)` | `lo..hi`, `2^k`, a 2ᵏ-form literal as a power |
| `(local b (table n f) …)`, threaded `(set b i v)` | `var b := array { … }`, `b[i] := v` (ADR 0052, when built) |
| `((f a) (fn (q r) e))` | `(q, r) = f(a)` |
| a set's name | UpperCamelCase |

A program's definition in a target fragment (`provides … { fn f(x) { … } }`) is read by the
program reader, a host declaration by the target reader: the body's first token decides, `host` or a
λ returning one for the second.

---

## 8. Example

`lib/result`, complete, and a function over it:

```oro
// result: a computation that may fail, as a value (spec/errors.md §3, ADR 0040).

set Result(T, E) = 'ok(T) ∪ 'err(E) success 'ok relevant

fn err_map(f, r) {
    case r {
        'ok(v)  -> 'ok(v)
        'err(e) -> 'err(f(e))
    }
}
```
```oro
use go/os
use go/fmt
use result

fn size_or_zero(path ∈ String) (n ∈ 0..2^63-1) {
    case os.ReadFile(path) {
        result.'ok(data) -> len(data)
        result.'err(e)   -> { ignore(e); 0 }
    }
}

export fn main() {
    loop i = 0 {
        i >= 3 -> ()
        else   -> { fmt.Println(size_or_zero("notes.txt")); again(i + 1) }
    }
}
```

---

## 9. Not here

- **The semantics of every form**: abstract.md, the ADRs, and the specs they name.
- **The target files' model data in full**: target-files.md §1, operands written as J expressions.
- **An editor input method** for the symbols: tooling, with the reader.
- **A pipe** (`x |> f`), a receiver form, raw strings, digit separators, block comments: each refused or
  deferred by its ADR until a program asks.
