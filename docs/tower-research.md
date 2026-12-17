# A tower of languages, each lowered by the one below, 2026-12-17

hamza, 2026-12-17: *"in oroboros data folder I left a new folder there called s43, it contains the source code of the shen
programming language … shen is written in itself, it is elegant it is like the snake that eats itself. I am interested in the
work of alan kay in the viewpoint research institute, the goal is to express more with less, they extended the old paper meta
ii, and created ometa, which is now ohm.js, shen has a similar thing built in yacc besides the prolog and the sequent
calculus, eventually I want something similar even if not exactly the same for oroboros (modules that we can call), and the
language will be written in layers every layer lowers to the next, expressed in a built in compiler-compiler. … even if we
don't do it now, it should provide an algebra of things to come. discuss and argue, and recommend"*

Research, not a decision. §6 recommends and §7 asks.

## 1. What Shen is, read from its source

Shen 43 (`C:/d/oroboros-data/s43`) is a kernel of 3,967 lines of Shen (`Sources/`, 15 files) over KLambda, a λ-calculus of
about forty primitives (`Primitives/`, 41 files for SBCL). Porting Shen means writing those primitives; everything else is
the `KLambda/*.kl` files, which are the kernel compiled by itself. Read file by file, the kernel is **four languages, each
compiled into the one below it by a program written in the one above**:

| language | what defines its syntax | what it compiles to | file |
|---|---|---|---|
| Shen-YACC, `defcc` | `defcc` itself (`<yacc>`, `<c-rules>`, `<syntax>` are `defcc`s) | Shen `define`s | yacc.shen, 252 lines |
| Shen Prolog, `defprolog` | `defcc` (`<defprolog>`, `<clauses>`, `<hterm>`) | Shen functions in continuation-passing form (`Bindings Lock Key Continuation`) | prolog.shen, 544 |
| sequent calculus, `datatype` | `defcc` (`<datatype>`, `<single>`, `<double>`, `<sides>`) | Prolog clauses, `eval`'d | sequent.shen, 256 |
| Shen, `define` | `defcc` (`<define>`, `<rules>`) | KLambda `defun`s, the patterns factorised | core.shen, 351 |

The type checker (`t-star.shen`, 290) is a Prolog program, `system-S` and `t*`, and a user's `datatype` is three compilers
composed: YACC reads the rules, `rules->prolog` turns each sequent into a Horn clause, and the clause is compiled to Shen and
then to KLambda. What the source shows, beyond the papers:

- **The grammar formalism describes itself.** `<yacc>` is written with `defcc`. This is META II's bootstrap in a Lisp.
- **It parses lists of anything, not characters.** A syntax item may be a nested list (`conscode`), so one formalism reads
  tokens and rewrites trees: `<datatype>` parses a list of Shen objects, not text. That is OMeta's central idea.
- **Each rule is ordered choice and each nonterminal commits to its first parse** (`combine-c-code`): PEG semantics (Ford
  2004), compiled into recursive Shen functions, not interpreted.
- **Every meta-language is a generator.** YACC emits `define`s, Prolog emits `define`s, `datatype` emits `defprolog`s. Each
  layer is a compiler, never an interpreter, and `eval` is the seam.

Shen's tower is elegant because each formalism is small and the one below carries it. Oroboros already recorded why Shen
stalled ([design-direction.md](design-direction.md) §2): the substrate. KLambda is dynamically typed, closure-based and
cons-allocating, and the tower runs at run time on it. **The tower was right and the floor was wrong.**

## 2. The lineage

- **META II** (Schorre, 1964): a language for writing compilers that compiles itself, in about a page. A grammar with output
  actions, compiled to a small virtual machine's code.
- **OMeta** (Warth and Piumarta, DLS 2007): pattern matching over any stream (characters, tokens or trees), PEG with
  grammar inheritance and parameterized rules. In VPRI's STEPS (Kay et al., final report 2012), whole pipelines (lexer,
  parser, tree transformer, code generator) are OMeta grammars, each stage a problem-oriented language. Left recursion in
  packrat parsing comes from this work (Warth, Douglass and Millstein, PEPM 2008).
- **Ohm** (Warth, Dubroy et al.), OMeta's successor: **a grammar holds no semantic actions**. A semantics is a set of
  operations and attributes defined apart, over the concrete syntax tree, and a grammar may extend or override another's
  rules. Ohm's grammar is itself written in Ohm.
- **Nanopass** (Sarkar, Waddell and Dybvig, ICFP 2004; Keep and Dybvig, ICFP 2013): a compiler is many small passes between
  formally defined intermediate languages; a language is declared as a **delta** of the one before (`extends`, productions
  added and removed), and a pass is written only for the productions that change, the rest generated.
- **Attribute grammars** (Knuth, 1968): the semantics of a context-free language as values computed over its parse trees.

## 3. The algebra

### 3.1 A layer is a signature, a lowering a homomorphism

A layer k is a signature Σ_k, and its programs are the initial algebra T(Σ_k) ([spec/abstract.md](spec/abstract.md), ADR
0050, already says this of the language). By initiality (Goguen, Thatcher, Wagner and Wright, JACM 1977), **a lowering
h : T(Σ_k) → T(Σ_k+1) is determined by what it does to each operation of Σ_k**, an interpretation of each symbol as a term
over Σ_k+1. Oroboros has one already: a target's realization ι : Σ_L → T(Σ_H), `realize OP = …` (ADR 0088, 0089), is
exactly such a map, written in the language and checked.

Nanopass's "write only what changes" is a theorem here: when Σ_k+1 = (Σ_k ∖ R) ∪ A, the lowering is the identity on
Σ_k ∖ R and needs equations for R alone. **The delta is the content of a layer; everything else is generated.** That is
"express more with less" stated as an algebra.

### 3.2 Printing is an algebra into strings, and a grammar is its inverse

A printer is a Σ-algebra whose carrier is the free monoid of characters: each operation is a way to glue its arguments'
texts. A grammar is the relation this algebra's graph inverts, partially. One description can give both directions
(Rendel and Ostermann, "Invertible syntax descriptions", Haskell 2010). Oroboros keeps them apart today:
- J is read by `core/jlex.go`, `jparse.go` and `jreadtarget.go` (5,730 lines of Go) and shown in messages by `jshow.go` (663),
  two descriptions of one syntax that can disagree;
- the IR's text is printed by one program and read by another, and the check reprints every program from its text to keep
  them equal (ADR 0038).

An invertible description makes the round trip a property of the description, not a check of two programs.

### 3.3 A semantics is a fold, and a fold over postorder is a loop

Ohm's separation is the initial-algebra reading: a parse gives a term t, and each semantics is the unique homomorphism to
some algebra A, the catamorphism (Meijer, Fokkinga and Paterson, FPCA 1991). For Oroboros's dynamic level, which has no
recursion and no closures, the decisive fact is older: **a term is its postorder word** (Łukasiewicz's notation, read
backwards), **and evaluating an algebra over that word is one loop with a stack**. A parser that emits its reductions in
order, as LR parsers and PEG machines naturally do, produces the postorder. Then:
- any semantics is a left-to-right loop over a table of events, the algebra's operations applied to a value stack;
- no tree is built unless the semantics builds one;
- nothing recurses, which ADR 0014 asks of run time, and nothing allocates but the stack, which design-direction §2 asks.

A PEG compiles to exactly such a machine: Medeiros and Ierusalimschy ("A parsing machine for PEGs", DLS 2008, LPeg) give a
PEG as instructions of a machine with one backtrack stack. In Oroboros's terms: a static instruction table and a loop whose
state is (position, stack). That is the dynamic level's form, first-order tables and loops.

### 3.4 Rules are Datalog, not Prolog

Shen's third formalism is search: Prolog, and the type checker as a Prolog program under a search limit. ADR 0049 rejected
that for Oroboros's logic ("a type error should be a fact; a timeout is not an answer", decidability-map §5). The decidable
fragment of rules as data is **Datalog**: Horn clauses without function symbols, whose meaning is the least fixed point,
computed bottom-up in polynomial time. The compiler's analyses are least fixed points already (a representation by the
least fixed point of its uses, rho-research; Houdini's invariants; ownership-research's "each operation says what it does
with what it is given, once"). Analyses written as Datalog rules are what Doop (Bravenboer and Smaragdakis, OOPSLA 2009),
Soufflé (Jordan, Scholz and Subotić, CAV 2016) and Flix (Madsen, Yee and Lhoták, PLDI 2016) do: many lines of fixpoint code
become a page of rules, and their meaning is decidable.

### 3.5 The compiler-compiler is the specializer Oroboros already has

Oroboros's compiler is a staging evaluator: it runs each entry point on what is known and residualizes the rest (ADR 0203).
Futamura's first projection: an interpreter specialized to a static program is a compiled program. So **a grammar
interpreter written in the language, run against a static grammar, is a parser generator**, the generator being staging
itself. Shen needs YACC's code generator (`yacc-syntax`, `non-terminalcode`, …) because Shen has no specializer; Oroboros
would write the interpreter, which is shorter and is the specification, and let staging do what `yacc.shen`'s second half
does by hand. The same holds for a pass written as an interpreter of its equations, and for rules run by a static fixpoint.

A target file is already this ([targetlang-research.md](targetlang-research.md), ADR 0220): a static program run as phase 0,
whose value is a model. **Every meta-layer would be the same thing: a static program whose value is a language's
description, run at phase 0 and erased.**

## 4. Where Oroboros stands: the tower, half built

| layer | its signature | written in | lowered by |
|---|---|---|---|
| J's text | characters | | the reader, 5,730 lines of Go |
| J's trees | ADR 0050's binding signature | Go types | D, `core/desugar.go`, 639 lines of Go |
| the core term | seven term kinds | Go | the evaluator, `eval/` (Go) |
| the IR | ADR 0032's operations | Go | ρ and the representations' passes (Go) |
| the IR with representations | the IR's, chosen | Go | ι, the realizations: **in the language**, target files |
| a host's terms | Σ_H, declared | **the language**, target files | four printers, `ir/golang`, `ir/js`, `ir/java`, `ir/llvm` (Go) |
| the numerals, the library | | **the language**: `targets/llvm/nat.oro`, `lib/` | staging |

The bottom of the tower is already in the language: the realizations, the numerals, the libraries, the targets' models. The
top (the reader, D) and the middle (the passes, the printers) are Go. The ouroboros is the top and the middle written in the
language and compiled by the Go target into the compiler that compiles them.

## 5. Arguments

**For.** Shen's lesson and the two-level design meet: **the tower runs at the static level, where everything is erased.**
Shen paid for its elegance at run time because KLambda ran its meta-languages at run time. Oroboros's static level is
"unrestricted and higher-order, erased by staging" (closures-direction): grammars, passes and rules running there cost the
program nothing. What they cost is compile time, which is judged and measured. The reader and the printers are where the
book keeps finding defects (a construct shown one way and read another); one description of each would remove a class of
them. And it is the project's own name.

**Against, each a decision already made:**
- **User syntax.** "No user macros" (binding-surface §7.3) and "J is the surface" (ADR 0068). A grammar that extends J lets
  every program be a dialect, which the readability research (syntax-research.md, for people and for models) argued against.
  A grammar module you *call* on a string does not change J; a grammar that *becomes* J's syntax does. Keep them apart.
- **Search.** Prolog in the compiler is ADR 0049's rejected alternative. Datalog keeps rules as data and the answers decided.
- **Messages.** A refusal states its reason, and the check compares refusal texts byte for byte. A grammar reports the
  farthest failure unless it is told more; PEGs with labeled failures (Maidl, Mascarenhas, Medeiros and Ierusalimschy, 2016)
  name their errors. A generated reader that words a refusal worse is a regression, and the check would show it.
- **The elegance trap.** ADR 0007 recorded Shen's other failure: exploration without a criterion. Each layer must replace Go
  that exists, with a measure: the same output (the check is the oracle), no slower, fewer lines.

**The walls, found by reading what the meta-programs need:**
1. **Recursion at the static level.** ADR 0014 keeps recursion out of both levels. A grammar interpreter recurses over a
   grammar, a pass over a term. closures-direction §8 proposed the rule: *a recursive definition that fully reduces away is a
   compile-time loop and is fine; one that survives is refused*, bounded by staging's fuel (ADR 0217). syntax-research §8
   deferred it "until a program asks". The compiler-compiler is that program.
2. **Recursive data at the static level.** A variant is non-recursive (ADR 0042), and recursive data is a table with
   positions. A grammar's right-hand sides are trees. Tables of nodes work, but a static level with trees, erased like the
   rest, is what every meta-language wants.
3. **A parser's stack at the dynamic level.** No recursion means an explicit stack: §3.3's machine, a table and a loop. This
   one is not a wall, only the form the residual must take, and it is measurable against `examples/json/tokenize.oro` and
   the gauntlet's tokenizer (jsontok-2026-11-19).

## 6. Recommendation

Ordered by dependence, a program first.

1. **Write a grammar in J today** and name what fails (the rule hamza set: in the language first). A JSON grammar and its
   semantics as an algebra, run on a static string and then on a file. Expected: walls 1 and 2.
2. **Decide the static level's recursion** (§7): closures-direction's rule, recursion on static data that staging erases,
   refused where it survives. Then recursive variants at the static level, if 1 shows a table of nodes is the wrong form.
3. **`lib/grammar`, a module you call**: a PEG as a static value, Ohm's separation of grammar and semantics, the residual a
   parsing machine emitting postorder, each semantics an algebra folded by one loop. Measured against the hand-written JSON
   tokenizers. This is "modules that we can call", and it changes no word of J.
4. **The IR's text as one invertible description**, print and read from one grammar: the smallest real layer, already
   guarded by a byte-for-byte round trip (ADR 0038).
5. **J's reader as a grammar**, compiled by the Go target and linked into the compiler: the first turn of the snake.
   Criterion: every refusal text the check holds, unchanged, and jparse.go's speed.
6. **Lowerings as deltas** (§3.1): ι, the realizations, generalized to the IR's own passes, each pass its changed equations.
7. **Datalog for the analyses** (§3.4), when ownership-research's step comes: the ownership and ρ fixpoints as rules.

**Deliberately not**: user syntax extension (a separate decision, when a program asks for one); Prolog or search in the
compiler; a programmable type system; and any tower that runs at run time, which was KLambda's wall.

## 7. For hamza

1. **What the compiler-compiler is for first**: the compiler's own layers (the reader, the IR's text, passes), or modules a
   program calls (a grammar library)? §6 puts the library first because a program can demand it and the check can measure
   it, and the compiler's layers after.
2. **ADR 0014 at the static level**: allow recursion that staging erases, bounded by fuel, refused where it survives?
3. **User syntax**: kept out (no macros, J is the surface), with grammars only as called modules? §5 argues yes.
4. **Where in the plan**: before or after the current plan's items 1–4.
