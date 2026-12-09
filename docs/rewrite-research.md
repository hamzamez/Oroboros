# The rewrite: the compiler as the language's evaluator

2026-12-01, for hamza: *"maybe it is time to eat the tail … can we come up with a better implementation, that is designed for the whole thing and not patched. if
the algebra of the implementation asks for a change in the language let me know, maybe we made decisions that are standing in the way, rules that cost us and not
buy us anything. think, plan, argue, discuss, recommend."* Nothing in the repository was changed. The prototype is in `C:/d/oroboros-data/rewrite-prototype/` (its
`hooks.patch` applies to 4c896bbf, its Go files go to `ir/` and `cmd/gen/`).

> **Short answer. Yes, and the algebra names it. The language is call by value with effects; the compiler stages it by rewriting an untyped term by a
> call-by-name β, with a side condition for each thing β forgets. Most of our wrong answers are a side condition that was missing. The design that has none is
> the one our own ADR 0050 states and we did not build: a meaning is a homomorphism out of the trees, and staging is one of them, an *evaluator* whose unknown values are the IR's. A prototype of 1,277 lines
> compiles 200 of 200 random programs, all 200 right, where today's compiler accepts 188; it stages the 200 in 0.14 s where the state translation and the reducer take 49.5; its text is 37% of today's. Nothing below the IR changes meaning;
> what decides claims moves onto the IR, and that is the part that can fail, so it is the plan's second step and has a kill criterion. It asks for four changes in the language; three of them remove rules.**

---

## 1. What was measured

### 1.1 The size of it

| | lines | code lines | `Plant…` uses |
|---|---:|---:|---:|
| `core` (reader, loader, reducer, state translation) | 34,859 | 26,182 | 574 |
| `emit` (checker, refinement layer, target loader) | 35,286 | 25,308 | 578 |
| `ir` (lowering, decision, representations) | 35,256 | 27,678 | 620 |
| the four printers and their plan | 8,627 | 6,835 | |
| `presburger` | 1,529 | 1,204 | |
| **all** | **115,557** | **87,207** | |

`normalizeStep` is one function of 1,000 lines and can take no more: its frame is at the limit of the stack (MaxDepth). Between the trees and the reducer run **17
passes over terms** (`loadWith`), between the reducer and the IR about **16 more**. 61 functions match on λ, 378 loops walk `Kids`, 699 conditions compare a name with a
string, 396 operations cut strings, most of them a set's *spelling*. One entry point's pipeline takes the decision up to a dozen times.

### 1.2 What the wrong answers were

The 42 faults recorded as wrong answers or false proofs since 11-15 (CLAUDE.md, findings 8 and 53), each by the mechanism it was in. By hand; arguable at the edges:

| | mechanism | n | which |
|---|---|---:|---|
| A | an effect or a claim moved, dropped or doubled by β or the state translation | **12** | a λ in a name writing a cell; a crash beside a store; 139; a write through a mode; a dropped argument's marks; a read after the store; a length after inserts; `s.a := bump(s)`; `i, b[i] :=`; 227; 229; 235 |
| B | a variable taken for another by its spelling | **8** | 8; 53; `fn(`if`)`; a kept `lt`; `big_of`; a tag read as a binder; a rule's record version; 234 |
| C | a claim owed nowhere | **8** | 80/81; a table's set; a premise; a rounding's; a struct field's; a table of products'; 224; a callback of several results |
| D | a value whose kind nothing knew | **4** | a variant read as another; an address; a map keyed by strings; a host's product cut to its first |
| E | a representation | 6 | `-checked`; the 20 digits; two JavaScript constants; a double as a BigInt; a checked product |
| F | the analysis | 3 | a disjunct; one arm's length; a sum that wrapped |
| G | a host's declaration | 1 | `os.ReadAt` on the JVM |

**A to D, 32 of 42, are faults of the encoding**: an untyped term, rewritten, its claims and state and kinds carried in it as applications of names. E to G are
the problem's own, and a rewrite does not remove them.

### 1.3 The prototype

`eval.go`: ⟦t⟧ on the loader's terms, taken *before* records are curried, places opened, borrows found and state translated, straight to IR_A; then today's typing, decision, representations
and printers. It has cells, buffers, buffers of records, records, variants, tuples, loops, `inout`, λs over places, definitions applied to them, literal and rule tables, host calls. It has no claims,
maps, segments, callbacks, strings' operations or roundings.

The measure is the random programs with an oracle (`cmd/gen/random_test.go`), 200 seeds nobody chose, for Node, each run on 0..9:

| | today | the evaluator |
|---|---:|---:|
| accepted | 188 of 200 | **200 of 200** |
| answers right | 188 of 188 | **200 of 200** |
| staging the 200 (S and reduction; ⟦·⟧) | 49.5 s | **0.14 s** |
| the whole compile of the 200 | 279 s | 5.5 s, with no claims decided |
| text, the 188 both accept | 1,809,428 bytes | **669,012** (0.37×; median 0.60×) |
| lines that do it | about 20,000, for the whole language | **1,277**, for this part of it |

Read it with care. The first time row is one job and the second is not: today's compiler also decides the claims and the bounds (about 230 s of the 279, on residuals the copying has made
large), and the prototype decides none, so nothing is claimed of it. The 12 refusals are reduction running out of steps, a loop a conditional duplicated, and *`o[0]` is an indexing*. And 279 s is without `core/latent.go`, the pass of 4c896bbf
(finding 235): **mine, and on these programs it alone takes 362 s more**, walking a λ's body again at every level of what S makes of a block. `trp`, `freq` and `json/tree` do not show it (3.3, 6.1 and 1.5 s whole), so the check's note did not.
It is owed a memo if the rewrite is not taken, and it is the sort of pass the rewrite has none of. At 42 of the 188 its text is larger,
where today substitutes a read the prototype names.

It also compiles 64 of the 109 differential cases for Go, all 64 right, and the rest fail at what it does not have. And four programs today's compiler refuses, each for a rule of the state translation:

```oro
fn counter(step) { var n := 0
    bump = fn(k) { n := (n + k * step) mod 97; n }       // refused: "a function that mentions a cell (n)"
    a = bump(1); b = bump(2); a * 100 + b }

var c := 0; add = fn(i) { c := (c + i) mod 97 }; each(n, add); add(5); c          // refused, the same

var b := array { 0 : _ ∈ 0..9 }; fill = fn(k) { b[k] := k }                       // refused: R3
loop i = 0 { i >= 10 -> (); else -> { fill(i); again(i + 1) } }                   // the evaluator's Go is one loop

fn bump(n ∈ 0..99 inout, f) { n := (n + 1) mod 97; f(n) }                         // refused: M4
x = bump(c, fn(v) { d := v; v * 2 })
```

Each comes out as the loop or the arithmetic one would write by hand.

### 1.4 Can the IR decide what the refinement layer decides?

The refinement layer reads the residual term. With no residual there is nothing for it to read, so **this is the question the rewrite stands on**. `evalidx.go`, 270 lines: each table read and store of
every program of the corpus and the book that builds for Go, decided from the IR alone, by the intervals' facts, the π's in scope, the definitions, the lengths' equations, and the Omega test.

| 565 programs | obligations |
|---|---:|
| all | 1,200 |
| by evaluation | 138 |
| by the Omega test on the IR | 769 |
| **decided** | **907 (76%)** |
| open | 293, of them 166 in two programs (`freq` 101, `pe` 65) |

What the open ones want is what it does not have and the refinement layer does: a loop's invariant (Houdini's), what a table's elements are, a `where` relating two parameters, a guard under `&&`.
Each is a fact about an SSA value or a join. None needs a term. This is evidence, not proof: the last quarter is where thirteen thousand lines went.

### 1.5 A finding on the way (237)

```
d = a / b;  if b != 0 { d } else { 0 }           // accepted
d = a / b;  if b != 0 { d + d } else { 0 }       // refused: `/` requires b != 0
```

and `x = t[i]; if i < len(t) { x }` is accepted, `{ x + x }` refused. β substitutes what is read once, so a line's obligation is owed under a guard the line is not under, and a line nothing reads owes nothing: `x = t[i]; 7` is accepted whatever i is. **A verdict depends on how
many times a name is read.** No answer is wrong, since nothing is evaluated where it is not defined. But it is not a law a program can be written to.

---

## 2. The diagnosis, in algebra

**2.1 The language is λ_c and β is not its equation.** With effects, `(λx. M) N = M[N/x]` holds for N a *value* (Plotkin 1975; Moggi 1989). Today's reducer is call by name, made
sound by asking, at each redex, whether the argument may be dropped, copied or moved: purity (ADR 0010), work (0071), `readCrosses`, `lengthCrosses`, a version used first, an eliminator counted, a claim's marks hoisted, what a
function not yet known will do (235). Those are call by value's order, rebuilt case by case by a decision on syntax. The complement of a list of cases is where faults A are, and the list has grown by each of them.

**2.2 A program's order is not a side condition, it is the evaluator's.** Filinski (1999, 2001): for λ_c, *normalization by evaluation* into a residualizing monad is sound and complete. A meaning of type
`A → T B` is a function of the compiler's own language; `T X = Store → (X × Store) × Code*`; an unknown value is a name, and *running* an operation on one emits it. No equation is applied, so none has a side condition.
Nothing can be dropped, doubled or moved, because nothing moves: what runs second is emitted second.

**2.3 The state translation is SSA construction, and the evaluator has it.** S compiles Store → A × Store into tuples in the term, so each conditional, loop, pattern, record and λ needs a rule (5,700 lines in `cell`, `place`, `slot`, `outcell`,
`phi`, `unitjoin`, `keptstruct`), and each tuple must be taken apart again. An evaluator carries the store beside it, a map from places to values. A join
is a φ for the places the arms leave different (Cytron 1991; Braun 2013).

**2.4 One operation is missing from our algebra and everything wants it: the join of values.** Let a value be

```
V ::= c | v | (V, …, V) | {l : V, …} | [0, n) → V | λ | place           c a constant, v the IR's name
```

with `⊥` (`#any`) for a slot nothing selects. A join `V ⊔ W` is componentwise on products, itself where they agree, a φ where they differ. Then:

- a conditional, a `case`, a join point, a record's φ, a sum's tag and slots are **⊔**;
- a loop is the **least fixed point** of ⊔ over its state, from below: what no back edge changes stays what it is (that is Wegman and Zadeck's conditional constant propagation, for nothing), an absent payload becomes a slot when a back edge brings one;
- a buffer of records is a record of buffers, `[0, n) → A × B ≅ ([0, n) → A) × ([0, n) → B)`, as many columns as the element has atoms;
- a specialization of a definition is a value's *shape* (§3.4); a boundary is its atoms in order.

Today these are `phi.go`, `unitjoin`, `recerase`, `curryLoop`, `product.go`, `prodresult`, `mapprod`, `tupleTails`, `projectTails`, `sumatoms`, `factsOut`, `constantVars`, the lens rules of the reducer. One operation, one law.

**2.5 A claim is a statement, not a name applied in a term.** `(#req "def" "x" "int 0 9" a)` is carried through β, hoisted, peeled, stripped, kept twice (the typing mark's copy of the residual), and dropped wherever a rule did not think of it (faults C).
Entering a definition with a header is one clause of the evaluator. It emits `require a ∈ S` for every parameter whatever S is, and `require φ`, and after it `assume`. A statement with an effect is not
removed, so there is no "unread", and "owed nowhere" would need the clause itself to be absent.

**2.6 Names are positions.** The trees' binders are de Bruijn's, a closure is a term and an environment, a place is a number. No name is substituted, so none is captured (faults B). Hygiene, `hintsApart`, `armApart`, `noShadow`, `#own` are not needed.

**2.7 A value has its kind when it is made.** Nothing is inferred from a term's shape: a variant's tag carries its set, a place is not an integer, a host's product is a tuple (faults D). Sorts are checked as values meet, at the line where they meet.

**2.8 Two procedures decide one thing.** Linear arithmetic over the residual (names, Fourier–Motzkin, about 13,000 lines) and intervals over the IR (values) exchange facts by rewriting the term for each other. Cousot and Cousot's (1979) reduced product wants them
on one program.

**2.9 A representation is chosen fourteen times.** `SelectNumbers, Fuse, SelectRung, RecombineYields, SelectDouble, SelectWords, SelectPairs, RealizeMaps, ExpandMod, Storage, Release, Reuse, RealizeOps, SelectWordsOnImage`, the order between them load-bearing, a decision after each. ADR 0083
already says what they are: an assignment ρ of abstraction functions (H, d), and ι, a substitution of terms for operations. One choice, one substitution. Its trigger, "the next change to any of them", is this.

---

## 3. The design

### 3.1 The whole of it

```
J text ─read─▶ trees ─resolve─▶ trees, names bound, sets elaborated        one pass; every node has its line
                        │ 𝒰 usage (relevance, modes)   𝒪, ε: clauses of ⟦·⟧
                        ▼
                  ⟦·⟧ : the evaluator            values V, the store, code; calls memoized by shape
                        ▼
       IR_ℤ: functions, claims and facts as statements, integers in ℤ, tables [0, n) → atom
                        │ the decision: one program, one reduced product, context-sensitive over calls
                        ▼
       ρ then ι: a representation per value, from its fact and its uses; terms for operations, read from the targets
                        ▼
       IR_P ─printers─▶ Go, JavaScript, Java, LLVM                           as today, from the text alone (ADR 0038)
```

Five artifacts where there are ten, and each arrow a homomorphism with one clause per operator of Σ.

### 3.2 The atom stays

The thesis, *a λ-calculus whose normal form is a parameter*, is not given up, it is what normalization by evaluation is *about*: the target's signature is which operations are residual, reflection and reification mediate. `oro` prints the readback. What goes is the implementation of "normal form" by rewriting.

### 3.3 Sets are values of the compiler

`Set = range | grid | Array(S, m) | record | sum | host | fn | { x ∈ S : φ } | …`, hash-consed, with meet, join, membership, subsumption and ρ as methods. Not a spelling. `settypes-research` §2's Boolean algebra, as data; `set F(x̄)` is substitution in it.

### 3.4 Functions: specialization is a memo, sharing is a dial, the analysis sees through both

A call with unknown arguments evaluates the body once per *shape* (the skeleton, with its constants and λs), emitting an IR function; memoized (Jones, Gomard, Sestoft 1993, polyvariant specialization; a lent place a parameter and a result). The analysis is Sharir and Pnueli's functional one: a call's facts are the body's under the call's. So **which definitions are functions never changes a verdict** is true by construction, where today it is
ADR 0102's obligation, kept by compiling a program again with a definition inlined (`Keep`, `KeepDrop`, P4's net, a quarter of TinyRetroPad's compile), and inlining becomes what it should be, the code's size against its speed. This is the cause of most of `trp.exe`'s size: the
allocator is a term inlined at 307 calls, and five definitions are copied because they *cannot be* functions.

A static value that reaches the dynamic level is constant data. (The dialogs' filter is a constant, built at run time today, 5 KB.)

### 3.5 The IR loses a region and gains a statement

`build` as a region costs its nesting at every print, tunnels every outer value that changes inside it, and is why a `var` around a jump is refused ("local state around a jump") and why ADR 0139's join exists. Its one gift, that a buffer does not escape, the evaluator decides (a place is not a value). So: `new n`, `set`, `freeze`, threaded linearly (W7 as today);
a region is found by liveness (W11 already checks the release). `require φ` and `assume φ` over values are statements, and every statement has its line.

### 3.6 The decision

One abstract interpretation of IR_ℤ: intervals × differences × bits × lengths × elements, and above it, for what they leave, the formula with its slice to the Omega test and the array property fragment as today (they are ours and good). `Houdini` at loop heads over the state's atoms. Content facts are facts of a buffer's version. What `refine`, `content`, `linear`, `fact`, `monotone`,
`arrays` and `formula` know is kept as theorems, restated over values. Nothing of the logic changes: ADR 0049's two languages, 0145's fragment, 0178's symbols.

### 3.7 ρ and ι

Per target, data: representations `(H, d)` with their domains, and for each operation and representations a term in the language over H. ρ is the least assignment whose domains hold the facts and whose operations exist, by cost; ι substitutes. Word, unsigned word, pair, double word, limbs, K(ℕ\*), the host's bignum, scaled word, F64, i32: rows.
Go, JavaScript and Java state their operations as windows does (ADR 0088's remainder), so nothing is found by its spelling.

### 3.8 What it does with what is not built

| planned or open | in this design |
|---|---|
| 225, 233 tables of records | columns (§2.4): the element's facts are each column's |
| 230–232, 236, M4, R3, a `var` around a jump, "a function that mentions a cell" | not rules of it |
| a table of tables, a table of sums, sums at an entry point | a sum is its atoms; `[0,n) → Σₖ [0,k) → V` is an offsets column and one of elements |
| a cell's `x'`, `old` | a place's value at entry is a value the evaluator has |
| a search as a scope, the dialog, a kept pointer's protocol | library functions over places and λs, which compose now |
| a function chosen at run time | ⊔ of finitely many closures is a sum, its arms their captures (Reynolds 1972): possible at no cost, offered, not asked |
| concurrency (ADR 0081) | a Mealy machine's step `S × M → S × O` is a function of §3.4, its store the state |
| vectors (0085), fusion, the size mode | passes on IR_ℤ functions, with nothing else inlined into them |
| `spec`, `lemma`, stage 5 | over trees; untouched by staging, as they should be |
| error positions | every statement has a line; today a message quotes a term |
| the compile time, the check's 22 minutes | §1.3, as far as it goes: the decision's own time is not measured |

### 3.9 Eating the tail, literally

Self-hosting is not this step: the language has no recursion and no recursive data, and a compiler is trees. But ADR 0005's arena (a flat table of nodes, children before parents) makes each pass a loop over a table with an explicit stack, which the language can say today. If the new passes are written in that shape, the first one to move into the language
is the Omega test (tables of integers, nothing else), and it would be the largest program in it. I would write them so, and decide nothing.

---

## 4. What it asks of the language

### 4.1 The algebra asks

**L1. A binding is evaluated where it is written, and its obligations are owed there.** `d = a / b` owes `b != 0` at that line, read once, twice or never. It settles finding 237, and makes ADR 0071's sentence the semantics instead of a property of β. A program that leaned on the other is refused and moves its line under its guard. (A rule `array { e : k }`
and a λ are values: their bodies owe at each application, as now.) **Recommended: yes.**

**L2. A place is a static value while its scope lasts.** A λ may capture one, hand it on, be bound and called; a definition may take one. Three rules replace R0–R4, M1–M4 and three refusals: *a place does not leave its scope* (in a result, a table, a host's keeping); *what a call is lent does not overlap* (ADR 0191); and *a buffer's value is not read once the buffer is written over* (W7, linearity, which the IR decides). The third is R1's, kept for what it protects: `d = b; b[0] := 7; d[0]` is refused still, `d = b; x = d[0]; b[0] := 7` no more.
(Corrected the same day: this said two rules, and the book's §15.5 run on the prototype is refused by W7, whose message would be the surface's.) **Recommended: yes.** It accepts the four
programs of §1.3. One question inside it: `both(n, n)` on two `inout` parameters has a meaning by reference (one place), and another by copy; keep it refused.

**L3. A `var` may stand around a jump.** The reader's sort forbids it only because a scope was a region. **Recommended: yes.**

**L4. An entry point's parameters state their sets.** 98 of the 104 exports with parameters already do. An unknown value is then born with its kind (2.7), and the inference of a parameter from its uses goes (and `addressInferred`, `AscribeParams`, *cannot determine a type*). A definition that is no entry point stays a template, its
parameters free. **Recommended: yes**, where a program is compiled: `oro`, which only reduces, asks nothing, so the book's chapters 2 to 6 stand. Of the book's 358 compiled exports with parameters two state a set short, both meant to be refused.

### 4.2 Rules that cost and buy nothing

- **A `var` may not be shadowed** (`noShadow`), for S's sake. Drop it, or keep it as a style rule, but it is no soundness.
- **`again` of a loop under a pattern, a build, a host call's continuation**: one case each, with a walker each (`joinLet`, `continuation`). The evaluator's tail is the tree's sort, `Tail`, and no more.
- **"Every walker of a clause chain walks all four forms, or it is unsound"** (CLAUDE.md): there are no walkers.
- **Relevance decided on the residual** (ADR 0043): usage 𝒰 decides it on the trees, as ADR 0050 says; a dead arm's use then counts, which is the law as it is stated in the book.
- **Kept definitions refused as functions** (W13, a λ in a field, a sum's result): each is a limit of the *lowering*, not a law.
- **`-words`**: a refusal nobody has used; the report says the same.
- **The surface's `alloc`** I would *not* drop: it is where the author pays, and "never a hidden allocation" is a constraint that buys.

### 4.3 What I looked at and would not change

ADR 0014 (no recursion), 0026 (an `Int` is an integer), 0049, the targets as layers, `realize`, J itself, the IR's text as the printers' input, the host declarations by hand, `niche`, `ensure`, capacity on a map, the one report for ℤ. Each was asked "does the new design need it otherwise?" and the answer was no.

### 4.4 Rules of work in the way

- **Byte-identical emission** cannot hold across this, and would make us rebuild today's accidents. For the length of the rewrite the gate is: the same outcome on every program × target, the same or more proven, the differential and the random programs, the gauntlet's time within 5%, the size; then one new baseline.
- **A planted fault per rule** stays; but 765 switches in the compiler's own code are 1,772 branches in it. A fault is planted in a *clause* (there are few), and a witness for each of the 765 is a program, kept, run by both compilers.
- **No new language feature until step 3**; wrong answers fixed in both.

---

## 5. The case against

1. **Second systems fail** (Brooks). True, and what they fail by is doing more. This one has a fixed outcome: the corpus, the book and the tests. It adds L1–L4 and nothing else.
2. **The knowledge is in the rules.** 765 faults each taught something. They stay as programs, and 32 of 42 wrong answers taught us about the encoding and not the language.
3. **Provability could fall**, 14,482 of 14,534 operations (14,488 of 14,540 with a differential case added since) and 2,144 of 2,457 loops (2,139 since rhotrace-2026-12-02, five of them proven on facts a wrong ascription made ⊥). β sharpens facts by substituting under guards; by value, a value's fact is its definition's. The remedy is standard, a π renames what a guard refines *through its definition* (backward refinement), and 76% came without it. It is still the risk, and why step 2 is second.
4. **Inlining everything is today's precision.** Context-sensitive analysis equals it on first-order code (Sharir and Pnueli), by cost: the memo's keys could multiply. Bounded by falling back to the inlined body, per call, never per program.
5. **Why not type the core and keep rewriting** (GHC's Core, join points and all)? It removes D and part of A. It keeps occurrence analysis, the state translation and the order of passes, so the cause stays.
6. **Why not only replace the reducer, and keep the refinement layer?** It reads a residual, so there would have to be one: reify the IR back to a term for it. That is the fifteenth pass, for ever. I would not.
7. **Why not two-level type theory** (Kovács 2022, 2024)? It is the right theory of §3, with staging in the types; but it wants every definition's type written. Our definitions are templates, and that is a thing users get. Evaluate instead, and check as values meet.
8. **Why not equality saturation?** Effects and binders are what it is worst at, and they are our problem.
9. **Why not go on as we are?** Because each fault of A to D is mended by a condition more, and the conditions are what the next is found in: 234 was in ADR 0144's expansion, 235 in ADR 0010's purity, 227 and 229 in the laws that take a product apart, and 235's
   mending is the slowest pass we have. They are found by random programs or a reader, not by the check. The marks of a design at its end, not of work done badly.

---

## 6. The plan

Beside the old compiler, in new packages, the old one shipping until the last step. Each step has a result, and what stops it.

| | step | done when | stop when |
|---|---|---|---|
| 0 | **The specification**: Σ's evaluator clause by clause, V and ⊔, IR v2, sets; ADRs for L1–L4; the 765 witnesses listed as programs | hamza agrees | L1 refuses programs we would not rewrite |
| 1 | **Sets, resolution on trees, the evaluator**, every construct and every host form (callbacks, slots, segments, structs), to IR_A, today's decision after it; claims evaluated and not yet decided | the corpus, the book and 10,000 random programs: the same answers on every target | a program cannot be said, or the gauntlet's code is slower and no pass explains it |
| 2 | **The decision on the IR**: claims, the refinement layer's theorems restated over values | no program proven today is refused, but for L1's; the two counts not lower | a class of obligation needs the term. Then the rewrite stops here, and step 1's evaluator is kept for what it accepts, the term reified for the rest |
| 3 | **Functions**: shapes, the context-sensitive analysis, the size dial; `trp.exe` the measure | `Keep` and its fallbacks gone; `trp.exe` under 16 KB | precision lost that inlining had |
| 4 | **ρ and ι as data**, the three hosts restated | fourteen passes are two; the standing measure not worse | a row cannot be said as a term |
| 5 | **The old compiler deleted**, the book's chapters on reduction re-run, a new baseline, an assessment | `core/reduce.go`, `cell.go`, `refine.go` gone | |

In this order because each is stated over the one before, and 2 is the first that can kill it and is as early as it can be.

**What it should come to** (an estimate, and I have been wrong about estimates): the reader and the loader 8,000 lines kept, resolution and sets 4,000, the evaluator 7,000, the decision 14,000 from about 30,000, ρ and ι 6,000 and data from 12,000, the printers 8,000 kept, the target loader 8,000 from 12,000: **about 55,000 where there are 115,000**. For time I have one
datum, the IR: specified and its four printers built in two days in September, its last term analysis deleted some days after. This is five or six of that size, and step 2 two of them. I would plan **three to five weeks**, and say so each week if it moves.

**What waits**: the plan in force (assessment-2026-12-01 §5) stops at a clean point, which it is at now. Of its items, tables of records, 230–236, finding 137, `x'`, the sizes of `trp.exe` are done by this or easier after it; the dialog, the search, the run table, the Go packages wait. If only one thing of them is to be had first, it is none of them: each is written over what is replaced.

---

## 7. For hamza

1. **The rewrite**: the evaluator (recommended), or the term typed and kept, or as we are.
2. **L1**, a binding's obligations owed at its line.
3. **L2**, a place a static value, three rules for nine.
4. **L3**, a `var` around a jump. **L4**, an entry point states its sets.
5. **The gate** of §4.4 in the place of byte identity, for the rewrite's length.
6. **The order**: the rewrite now, the plan in force after it.

My recommendation is yes to all six. If I were to argue with one it would be the sixth: nothing in the design is lost by waiting, except that every item built before it is built twice.
