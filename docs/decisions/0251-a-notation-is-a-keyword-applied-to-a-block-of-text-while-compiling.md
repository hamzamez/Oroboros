# ADR 0251: A notation is a keyword applied to a block of text while compiling

Status: Accepted (hamza, 2026-12-18, in discussion: the keyword form, "a user defined one will just be another keyword distinct from
everything else"; "will take the recommendation" that a notation's value is computed while compiling; `notation` as its word; the
block's text as characters; no separate raw string; for `peg`, `rule`, `token` and `skip` and no labels: "agreed"). Amends
[ADR 0246](0246-a-grammar-is-a-module-a-program-calls.md) item 2. Research: [literals-research.md](../literals-research.md),
[flexibility-research.md](../flexibility-research.md) §1. Rests on [ADR 0250](0250-a-closed-loop-is-run-on-the-ir-after-the-decision.md).

## Context

ADR 0246 made the compiler-compiler a library and refused user syntax: a grammar never extends J. literals-research then found
that a notation needs no new syntax in that sense: J's forms are `keyword head { block }`, and a block of text applied to a static
function is an application, `f(args, w)`, whose value is spliced where it stands. What it waited on, compile-time evaluation over
tables, is ADR 0250's. hamza's reading of J settled the surface: every form of J is led by a keyword, so a notation is one more,
declared by a module.

## Decision

1. **The form.** `k args? { w }`, where w is text whose braces balance, or `k args? #ⁿ{ w }#ⁿ` for any text: the block ends at
   the first `}` followed by n `#`. For every text there is an n that does not occur in it, so the quoting is total and has no
   escapes. A notation's keyword is followed by its block on the same line as its arguments.
2. **The keyword** (amended by [ADR 0258](0258-a-notations-name-is-its-modules.md): written `m.k`, and bare only where the file asks). A module declares `pub notation k(p₁ ∈ S₁, …, w ∈ String) (R) { … }`, a definition whose last parameter is the
   block's text. `use m` makes each notation m exports a keyword of the importing file, `use m as a` renames them with the module;
   the reader learns those names from the `use` lines that begin the file, before reading the rest, and from each imported file's
   `pub notation` lines, without running anything. A keyword is the notation's bare name; two imports giving one name are refused.
   A keyword is reserved where it is in scope: no binder may bind it (ADR 0159's rule, extended to a file's notations), so
   `if json { … }` never asks whether json is a value.
3. **The meaning.** `k(a₁, …, aₙ) { w }` is `k(a₁, …, aₙ, w)`, a closed term: the arguments are static, the text a constant. **Its
   value is computed while compiling or the program is refused.** The evaluator stages the application in a region of its own and
   the IR's interpreter (`ir/run.go`, ADR 0250's, the analyses' oracle) runs that region at once, whole, however many loops and
   buffers it makes; the value it answers (integers, Booleans, tables of integers, and products and records of them) is spliced
   where the block stands as a **static value**, so what reads it is staged knowing it: `grammar.parse(json, src)` is the parser
   specialized to the grammar (Futamura's first projection). The region's statements are dropped; what the memory model asks of
   them was asked as they were staged. A region the interpreter cannot run (a host call, past its budget) or whose value is of
   another kind is refused, saying which. A notation reports a fault in its text as a value, `'err(at)` of a `Result` (ADR 0040),
   and the program is refused at the block's line and column plus `at`. (Built 2026-12-20,
   [notationfault](../../gauntlet/results/notationfault-2026-12-20.md): the failure of any sum with a marked success, its payload the
   place, a byte of the text, the words, or both.) **The run is the compiler's and not the target's**: on a target without texts it is declared by one that has the whole language, and the value alone comes to the target
   (built 2026-12-31, [notext](../../gauntlet/results/notext-2026-12-31.md)).
4. **The text.** The block's characters as written. Where `{` (or the fence) ends its line and `}` begins one, that first and last
   line break and the lines' common indentation are removed (Java's text blocks, JEP 378; Swift's). A notation that wants J's
   tokens calls the library's `lex(w)`, J's own lexer with positions, so Shen's list is one function away and the text is never
   lost (tokens are a function of the text, not the other way).
5. **A value, not code.** A notation's result is a value of the language: a constant, a table, a library's algebra (a grammar).
   Blocks that produce code with holes for the client's expressions are not built (literals-research §2.4's second-order abstract
   syntax is their specification, when a program asks).
6. **No raw string.** A string with no escapes is a notation, the identity: `pub notation text(w ∈ String) (String) { w }`.
7. **The first notation is `peg`**, in `lib/grammar`, its value the combinators' (flexibility-research §1): rules `rule` (spaces
   skipped between items), `token` (nothing skipped) and `skip` (what a space is); Ford's operators `<-`, `/`, juxtaposition, `*`,
   `+`, `?`, `!`, `&`, `"…"`, `'…'`, `[…]`, `.`; a node named by its rule, and to tell alternatives apart in a parse, each is made a
   rule; a block names only its own rules and its arguments, which are grammars (`peg(digits) { … }`).

## Why not

- **A bare name before a block, `f(x) { w }`, with no declaration**: J reads `f(x) {` already, an expression before a construct's
  block (`if done { 1 } else { 0 }`, `loop k = start { … }`), so the reader could not find the block's end without resolving f.
- **A marked name, `json! { … }`**: two extent rules to learn, and `!` is J's negation.
- **A tagged string, `json"…"` (Scala, JavaScript)**: a grammar of fifty lines reads as a string argument, not a block.
- **No form, a call on a raw string** (Zig): nothing requires the call to fold, so a fault in the text reaches run time.
- **`syntax` as the word**: J's syntax does not change, which is this ADR's whole argument against ADR 0246's objection; `syntax`
  stays free for blocks that produce code.
- **J's tokens as the block's alphabet** (Shen's `defcc`, Rust's macros): lexing loses whitespace, comments and what J does not lex
  (`\d+`, the `//` of `http://`); a notation over text can lex, one over tokens can never recover the text.
- **A raw-string construct beside the form**: the identity notation is one, so it would be a synonym (fit-research's F1).
- **Labels on alternatives** (Ohm's `-- name`, LBNF): a rule names a node already; two ways to name one would drift apart (F1).
- **POSIX regular expressions as a notation**: Hanson and Sussman's critique, dialects and quoting without abstraction; a `token`
  writes a regular language with names.
- **`|` for choice, `=` or `::=` for a rule**: the first hides that PEG choice is ordered, the second is J's non-recursive binding,
  the third BNF's unordered sense.
- **Semantic actions inside a grammar**: ADR 0246's own reason; a semantics is a fold beside the grammar.
- **A notation run loop by loop by ADR 0250's pass**: a parse's events feed the fold's loop, and that pass folds a table only where
  nothing but a freeze reads it; the application is one closed term, and run whole it needs no such rule. Run after the decision,
  its value would also come too late for staging to specialize what reads it.
- **A user notation that changes how J itself is read** (reader macros, `#lang`): the reader stays one fixed function; a notation
  owns only the inside of its block.
