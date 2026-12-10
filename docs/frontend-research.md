# The front end on the trees: the evaluator a homomorphism out of the abstract syntax (research, 2026-12-10)

The plan in force's item 2 (oldway-2026-12-10, A): "the front end on the trees (resolution there, names as positions, lines, the
evaluator out of the trees: rewrite step 1's open item)". This note measures what stands, states the algebra, and sets the steps.

## 1. What stands

The rewrite's design (rewrite-research §3.1) was `J ─read─▶ trees ─resolve─▶ trees ─⟦·⟧─▶ IR_A`, one pass of resolution on the
trees, every node with its line, and the evaluator one clause per operator. What was built:

```
J ─jparse (3,070)─▶ trees (abs.go, decl.go: 1,067) ─D (desugar.go: 576)─▶ core terms
   ─LoadResolved (core/reduce.go): modules, imports, D_T glued, case/try/expect expanded, claims marked─▶ terms
   ─eval/syn.go (486)─▶ Exp ─⟦·⟧─▶ IR_A
```

- **Names are positions already, in `Exp`**: `Var{D, I}`, the I-th name the D-th binder out binds (rewrite-research §2.6). What
  is not on positions is everything before `syn`: resolution, hygiene and the expansions work on named core terms.
- **No node but a λ carries its line.** Of the corpus's 359 refusals in `gauntlet/check/outcomes.txt`, **none names a line**
  (`grep` for a line number or `file.oro:N`, 0 of 359): a program is told what is refused, not where.
- **The evaluator reads D's encodings.** `syn.go` reads about twenty named forms of the core terms (`#k` tuples, `(the S e)`,
  `(#req …)`, `(#in …)`, `cell`, `set`, `build`, `map`, `loop`, `again`, `with`, `#get`, …) beside names, literals, λs and
  applications. Where an encoding is not the construct, its artifacts reach the user: golibdes's printer defect, a tuple
  literal shown as a binding of `#k`, was D's Church tuple showing through (fixed at the printer, not at its cause).
- **Signatures are read from terms.** A declaration's header becomes `(sig …)` and `core/read.go` builds `Sig` from it, its
  ranges, `where`, `ensure` and modes; this session found two statements there of what the evaluator decides itself (a result's
  set, a claim's field and alias, owedsweep-2026-12-10).

## 2. The algebra

The trees are the initial algebra of the language's binding signature Σ (ADR 0050, spec/abstract.md): for every Σ-algebra A
there is exactly one homomorphism trees → A. D is one (into core terms), `syn` is one from core terms into `Exp`, so today's
input to the evaluator is the composite `syn ∘ D : trees → Exp`, itself a homomorphism, and by initiality it is the one
homomorphism into `Exp`'s algebra. Defining it directly, one clause per operator of Σ, is the same map without the
intermediate, and the intermediate is where the structure is lost: a line is not a term, a tuple is a binder in D's encoding,
and a set is a string.

Resolution is the binding structure made explicit: a scope is a finite map from names to positions or to a module's
definitions, the imports a coproduct of the modules' interfaces (ADR 0078), and ADR 0218's refusal the one condition on that
coproduct (a bare name two summands give is refused where it is written). On the trees it is one pass with the scope as an
inherited attribute (Knuth 1968), each name replaced by its position or its definition, and each refusal at the node that has a
line. On terms it is a rewrite of the whole program per module, which is why its refusals have no line.

`case`, `try` and `expect` are D's derived forms (ADR 0057, 0162): their expansion is a homomorphism too, and on the trees it
keeps the arm's line for the refusal Maranget's usefulness gives (a dead arm, a missing value).

## 3. The design

```
J ─jparse─▶ trees, every node with its line ─resolve─▶ trees, names bound ─⟦·⟧_syn─▶ Exp ─⟦·⟧─▶ IR_A
```

- **Lines on every node.** The reader knows the line of every token; each tree node records the line of its first.
- **`syn` from the trees.** `Exp` built by the one homomorphism from the trees, each `Exp` node with its line, compared on the
  whole corpus with today's `syn ∘ D`: equal up to lines, a structural equality, before anything switches.
- **Resolution on the trees**, compared with `LoadResolved`'s: the same definitions found, the same refusals, now with lines.
- **The expansions on the trees**, compared the same way.
- **Signatures from the declaration trees**, `Sig` built from `decl.go`'s nodes, compared with `read.go`'s.
- **Then the switch**, the evaluator fed from the trees, and what only the old path used deleted: `syn` from terms, the
  term-level expansions, D for programs. Core terms stay where they are an artifact of their own: the IR's text, `oro`'s
  readback (ADR 0212), the tests that write them.
- **What a target file holds** stays on today's path until item 3, which makes a target file a static program and is built on
  this front end (oldway's order: built on today's, it would be built twice).

## 4. Steps, each byte-identical, each with what stops it

| | step | done when | stop when |
|---|---|---|---|
| 1 | lines on every tree node | the reader's tests; no emission changes | — |
| 2 | `syn` from the trees, beside `syn ∘ D` | `Exp` equal up to lines on the corpus, the book and the acceptance programs | an `Exp` the trees cannot give without an encoding: then the encoding is a construct the trees lack, named |
| 3 | resolution on the trees, beside `LoadResolved` | the same bindings and refusals on every program; every refusal of resolution with its line | a binding decided only on terms |
| 4 | `case`, `try`, `expect` on the trees | the same `Exp` | — |
| 5 | signatures from the declaration trees | the same `Sig` | — |
| 6 | the switch; the old path deleted | the check byte-identical; refusals now with their lines (the baseline's texts change, accepted for that alone) | — |

Each refusal that gains a line changes the baseline's text, so step 6's accept is a text change only, its reason the line.

**Found at step 1's end (2026-12-10): steps 2 and 3 swap.** `syn` reads the terms *after* `LoadResolved`, names qualified and
`case`, `try` and `expect` expanded, so an `Exp` from the trees can equal today's only from resolved trees: resolution on the
trees comes first, and `Exp` from them is compared after it. Positions are not the gap either: D's terms are locally nameless
already (`KBound`, depth and index), and what `syn` decodes is D's encodings (a tuple a binder applied, `tupleParts`), not
names. A shorter road to the measure, a line carried through D and `syn` as an attribute each homomorphism copies, was weighed
and not taken: D is deleted for programs at step 6, so the work would be thrown away, and the algebra's object is the one
homomorphism out of the trees.

**Resolution's comparison.** Tree occurrences and term occurrences do not correspond one to one (D restructures), so resolution
on the trees is compared with `LoadResolved`'s by an invariant of resolution itself: for each top-level definition, the
multiset of global names it references, after resolution, is the same both ways; and the refusals are the same, the trees'
with their lines.

## 5. What it costs and buys

Buys: every refusal with its line (0 of 359 today); the encodings' artifacts gone at their cause; one resolution, the one item 3
builds a target file's static program on. Costs: a second `syn` and resolution beside the first through steps 2 to 5 (each
compared, then the old deleted); the compiler's size about the same at the end, the term path's resolution and expansions
deleted against the trees' added. Time limit: steps 1 and 2 by the end of 2026-12-12; if step 2's comparison is not equal on
the corpus by then, what differs is the finding and is brought here.

## 6. Not here

A target file's declarations (item 3), the embedded libraries (item 4), the specification in J (item 7). `oro`'s readback stays a
core term.
