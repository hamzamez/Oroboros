# A notation is a static function of a block of text, 2026-12-18

Research, not decided. hamza, 2026-12-18, after `lib/grammar` was built: "maybe this is time to talk about how to extend the syntax,
we spoke how the general form of our language is keyword options { block }, so similar to what shen has … I don't know what should
come first the extension or the compiler-compiler, which should be the library, and which should be in the language."
[ADR 0246](decisions/0246-a-grammar-is-a-module-a-program-calls.md) decided "library first, no user syntax" a day ago; this reopens
the second half with the first built, and asks what the algebra says.

## 1. What exists, measured

- **The compiler-compiler, as a library.** `lib/grammar` (grammarlib-2026-12-18): a PEG as a static value built by combinators,
  rules on cycles called by number, the parse LPeg's machine (Medeiros and Ierusalimschy 2008) as one loop with an explicit stack,
  emitting postorder events; each semantics a fold over the events. With the grammar static and the text dynamic, staging
  specializes the machine to the grammar: Futamura's first projection, a compiled parser in the residual.
- **The static level**: "unrestricted and higher-order, erased by staging", "exactly Zig's `comptime` with its branch quota, and our
  fuel is the quota" (closures-direction). A loop whose state stays static is run by staging, its run its proof (ADR 0217). A target
  file is the static level run as phase 0 (ADR 0220).
- **The wall, measured today.** With the grammar *and* the text static (JSON's grammar, the text `{"a":[1,2]}` as a table of bytes),
  staging does not run the parse: the residual is 867 lines of Go with 24 loops, compiled in 2.7 s. The cause, isolated: a static
  loop over plain values folds (`loop i = 0, s = 0 { i < 4 -> again(i + 1, s + i * i) … }` is the constant 14), and the same loop
  writing a `var` buffer stays a run-time loop. The parse machine's stack and events are buffers. **Nothing computed over a table
  of the program's own making runs at compile time today**, so no text can be read there.

## 2. The algebra

### 2.1 `keyword options { block }` is an application

J's forms already have the shape: `loop x = z { … }`, `case { … }`, `module p { … }`, `array { … }`, `record { … }`. Read as
algebra, a form `f(a₁, …, aₙ) { w }` whose block is text w ∈ Σ* is **the application f(a₁, …, aₙ, w)**, evaluated at the static
level, its value spliced where the form stands. Three parts, separable:

1. **The extent** of w: where the block ends. The reader's.
2. **The application**: f a static function, the aᵢ and w static, the application staged. The evaluator's, unchanged in kind.
3. **The codomain** of f: a **value** (a grammar, a regular expression's table, a JSON constant, a table of anything), or
   **syntax** (definitions, an expression), spliced into the program.

So a notation needs no new semantic concept when its codomain is a value: it is a compile-time call on a string, which the
language has (`grammar.class(" \t")` is one), given a way to write the string without escaping. Only a syntax codomain asks for
something new: J's own trees as static values.

### 2.2 Composition is free when the extent is fixed

Let G_J be J's grammar. Extending a grammar by productions composes badly: the union of two unambiguous context-free grammars may
be ambiguous, and whether it is cannot be decided; LR(k) is not closed under union; a PEG's ordered choice composes but its meaning
depends on the order of the parts. Copper and Silver (Schwerdfeger and Van Wyk, "Verifiable composition of deterministic grammars",
PLDI 2009) recover safety by an analysis each extension passes alone: every extension begins with a **marking terminal** of its own,
and then any set of extensions composes to an LALR(1) grammar.

The literal form takes the limit of that idea. **The reader adds one production schema, once:**

    Literal → Name Args? Block,    Block's extent decided by a rule that knows nothing of Name

and an extension adds **no production at all**: its keyword is a name, resolved after reading, lexically, like every name
(`use p as a` keeps two extensions apart). For any set of extensions E₁ … Eₙ the language read is G_J + Literal, the same set,
so **composition holds by construction, with no analysis**: the reader is one fixed function, and what a block means is decided by
name resolution and staging. Racket's `#lang` and reader macros, OMeta's grammar inheritance and Shen's `defcc` extending the
reader each give up this property in some measure; Wyvern's type-specific languages (Omar, Kurilova, Nistor, Chung, Potanin and
Aldrich, "Safely composable type-specific languages", ECOOP 2014) and typed literal macros (Omar and Aldrich, "Reasonably
programmable literal notation", ICFP 2018) keep it the same way, by delimiting the literal before anyone interprets it.

### 2.3 Quoting must be total

What a block may hold decides which texts can be written at all.
- **Balanced braces** (`{ … }` closed by the brace that balances it): the bodies are the Dyck words over the braces, interleaved
  with other characters. A text whose braces do not balance cannot be written (a JSON string `"}"`, a regular expression `\{`)
  without an escape, and an escape is a second language inside the first.
- **Counted fences** (`#{ … }#`, `##{ … }##`, any number n of `#`): the body is the shortest text before `}` followed by n `#`.
  **For every text w there is an n such that `}#ⁿ` does not occur in w** (take n longer than w's longest run of `#` after a `}`),
  so the quoting is total, and its inverse is the reader's extent rule. Rust's raw strings (`r#"…"#`) and Markdown's fences are
  this construction.

Both can stand: `{ … }` where the body balances, the common case and J's look; `#{ … }#` for any text. j.md §9 lists raw strings
as "refused or deferred … until a program asks": a notation is the program that asks.

### 2.4 A syntax codomain is second-order abstract syntax

When f returns code, its value must be a term of J's abstract syntax, the initial algebra T(Σ_J) of ADR 0050's binding signature,
and a block may contain the client's own expressions (a regular expression whose class is a variable, a query whose parameter is a
value). The algebra that keeps this sound is **second-order abstract syntax** (Fiore, Plotkin and Turi, "Abstract syntax and variable
binding", LICS 1999; Fiore and Hur, "Second-order equational logic", CSL 2010; Hamana): f's value is a term over Σ_J *and
metavariables*, one per segment of the block that is the client's expression, and the splice instantiates each metavariable with
the client's term, parsed by J's reader and checked in the client's scope. Substitution in that algebra is capture-avoiding by
construction (the monad's multiplication), so:
- **segmentation**: f says which segments of w are J, by their positions; J reads and checks them, never f (Omar and Aldrich's
  segmentation, JavaScript's tagged templates do it by syntax, `${…}`);
- **hygiene**: f's own binders are named apart from the client's (ADR 0036 names binders apart along the scope chain already), and
  f's term names only what f's module exports (context independence);
- **responsibility**: which f reads a block is the name's resolution, never a guess.

Nothing of this is needed for a value codomain, where the client's expressions are ordinary static arguments.

### 2.5 Futamura, three ways

parse : Grammar × Σ* → Events, then a fold. With both static, staging *is* evaluation (the zeroth projection): the value is computed
at compile time and the residual is a constant; that is a notation, and it is what §1's wall stops. With the grammar static and the
text dynamic, the first projection: `lib/grammar` today. And **the grammar notation itself is a literal whose function is a grammar of
grammars**: `peg { value <- ws (object / array / string) ws … }`, read by a grammar written with the combinators, whose value is the
combinators' grammar. That is META II's bootstrap (Schorre 1964), OMeta's and Shen's `<yacc>` written in `defcc`, and the project's
name: the grammar library describing its own notation.

## 3. The literature, by what each chose

| | extent | codomain | composition | runs |
|---|---|---|---|---|
| Racket `#lang`, reader macros | the reader, replaced | syntax objects | a module is one dialect; reader macros by readtable | phase 1 |
| Shen `defcc`, `defprolog`, macros | s-expressions (a fixed reader) | Shen code (`eval`) | macros by order of definition | run time (`eval`) |
| Template Haskell, MetaOCaml | quotes `[| … |]`, quasi-quoters `[q| … |]` | typed or untyped code | quasi-quoter by name | compile time |
| Scala string interpolators, JS tagged templates | a string literal, holes by syntax | any value | by name | run time (Scala's macros: compile) |
| Rust `macro_rules!`, procedural macros | balanced token trees | token streams | by name; hygiene partial | compile time |
| Wyvern TSLs, Omar–Aldrich TLMs | delimited literal, fixed rule | typed terms, segmented | by construction | compile time |
| Zig `comptime` | none: no notation | values and types | n/a | compile time |
| Copper / Silver | grammar productions | attribute grammars | modular determinism analysis | compile time |

Oroboros sits where Zig and Wyvern meet: a fixed reader, compile-time evaluation with fuel, and a delimited literal whose
interpretation is a static function found by name.

## 4. Arguments

**For.**
- The form exists already. J's constructs are `keyword head { body }`; a literal makes the shape available to a module without
  changing what any existing form means.
- Composition is free (§2.2), the quoting total (§2.3), the meaning a static application (§2.1). Nothing reads text at run time
  that the program did not ask to read.
- It is the tower's missing joint. The grammar library exists and is measured; a literal is how a grammar becomes notation, and
  the grammar notation written in itself is the bootstrap (§2.5). The compiler's later layers (Datalog for the analyses, the IR's
  text as one description) are each a literal whose function is a grammar plus a fold.
- Everything stays erased: the static level runs it, the residual is ordinary J terms, so it works on every target by construction
  (Tier 1 without a conformance question of its own beyond staging's).

**Against, ADR 0246's two, answered and not dismissed.**
- *Every program could be a dialect* (syntax-research, for people and models). A literal is a dialect **inside a named, delimited
  block**: a reader, person or model, always sees where it starts and ends and which module defines it, by name. That is the
  difference from `#lang` (a whole file) and reader macros (tokenization changed everywhere). The rest of the program stays J.
- *Every tool reading J would read a language it cannot know.* The tools need the extent, which is fixed: `jshow` prints the block
  as written, the book's checker runs it, and an editor can highlight a block by its keyword (VS Code's injection grammars, the
  `hamzamez.oroboros` extension).

**Risks, each to be measured.**
- **Compile time.** A notation's cost is a static run per block. The evaluator interprets static loops; how fast is unmeasured on
  anything the size of a grammar run. Judged by `-timing` like any compile.
- **Messages.** A refusal inside a block must point into the block (segmentation gives positions), and a PEG's message is the
  farthest failure unless labeled (Maidl et al., 2016); the check compares refusal texts byte for byte.
- **The reader.** J's lexer reads the block's extent only; a counted fence is a new token form, which j.md, the highlighter and
  `jshow` learn once.

**What the algebra rules out**, as before: a grammar that becomes J's (reader macros, `#lang`, productions added to G_J); Prolog or
search (ADR 0049; rules are Datalog); recursion at the static level (the grammar's recursion is by name, ADR 0246's Context); any
tower that runs at run time (KLambda's wall).

## 5. Which in the language, which in the library

| in the language (small, fixed, specified once) | in the library |
|---|---|
| the extent rule: `{ … }` balanced, `#ⁿ{ … }#ⁿ` counted | `lib/grammar`: the compiler-compiler, as now |
| the meaning: `f(args) { w }` is `f(args, w)`, staged, its result static or refused | each notation: `peg`, `regex`, `json`, later `datalog` |
| static buffers: a loop over a table the program makes, run by staging | the folds from events to values |
| (for code literals) J's trees as a static-only sort, metavariables, the splice, hygiene | the builders of J terms a code literal uses |

The rule that decides the split is the one theories.md and ADR 0088 already keep: **the language holds what every target must agree
on and no module can define; a library holds what a module can define once the language lets it.** A module cannot define where a
block ends (the reader must know before any module is loaded) or what a splice means (it touches scope and staging). It can define
every grammar, every notation and every fold.

## 6. Which comes first: the answer is neither of the two asked

By dependence, not by preference:

1. **Static buffers.** §1's wall: until staging runs a loop over a table the program makes, no text is read at compile time, by the
   library or by anything. It is the zeroth Futamura projection of the compiler-compiler, and Zig's `comptime` has it. Its algebra:
   a buffer is linear (R0–R4), so its stores are functional updates of its one copy, and a buffer whose every index and value is
   static is a static value like any table.
2. **The literal, with a value codomain.** The extent rule and `f(args) { w }` as a staged application whose result is static
   (refused where it is not, saying what is not static). Then `lib/grammar` gets `peg { … }`, its own notation written in itself,
   and value notations (`regex`, `json`) follow as libraries.
3. **The literal, with a syntax codomain**, when a program asks: J's trees as a static-only sort with metavariables and the splice
   (§2.4). Datalog for the compiler's analyses is the natural first asker, and that is one of the compiler's own layers.
4. **The compiler's layers** (ADR 0246 item 3), each its own decision.

So the compiler-compiler came first and stays a library; the extension is in the language and comes second, as a thin form; and
the first thing to build is what both rest on and neither has: compile-time evaluation over buffers.

## 7. Recommendation

1. **Build static buffers** (step 1), measured by §1's program: the JSON text parsed at compile time to a constant, its compile
   time against the parse's run time.
2. **Decide the literal form** as a new ADR **amending 0246 item 2**: J's grammar stays fixed and no module changes the reader; a
   delimited block applied by a static function found by name is a literal, not user syntax. Value codomain first.
3. **Write `peg { … }`** in `lib/grammar` as the first literal, the grammar of grammars written with the combinators: the bootstrap.
4. **Leave the syntax codomain** to the first program that needs code from a block, with §2.4's algebra as its specification.

**Deliberately not**: reader macros or a replaceable reader; productions added to J's grammar; escapes inside blocks (the fence is
total instead); splices in a value literal (its client's values are static arguments); Prolog; a block read at run time.
