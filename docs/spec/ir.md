# The IR: structured SSA with π-parameters

Status: **specified 2026-09-25** ([ADR 0032](../decisions/0032-the-ir-is-structured-ssa.md)). **Step 1 is built**
([irstep1-2026-09-25](../../gauntlet/results/irstep1-2026-09-25.md)): lowering, typing, the verifier and
the canonical printer and reader, in `ir/`. Every program that emits is lowered and verified. **Step 2 is built**
([irstep2-2026-09-25](../../gauntlet/results/irstep2-2026-09-25.md)): the Go backend is `ir/golang`,
printing IR_P, at parity on the gauntlet. **Step 3 is built**
([irstep3-2026-09-25](../../gauntlet/results/irstep3-2026-09-25.md)): the decisions every printer
shares are `ir/plan`, and the JavaScript backend is `ir/js`. The Java backend is `ir/java`
([irstep3java-2026-09-25](../../gauntlet/results/irstep3java-2026-09-25.md)), and the native backend is
`ir/llvm` ([llvm.md](llvm.md)), which replaced the x86 backend `ir/x86`
([irstep3x86-2026-09-26](../../gauntlet/results/irstep3x86-2026-09-26.md)) when MASM retired
(ADR 0080 item 5, mastretire-2026-11-03). It realizes [ADR 0006](../decisions/0006-ir-file-format.md), which decided that the
backend interface is a file format and never wrote the format. **Every printer factors through the
text** ([ADR 0038](../decisions/0038-the-irs-text-is-read-not-written.md),
[irtext-2026-10-04](../../gauntlet/results/irtext-2026-10-04.md)): the IR_P file and the target's
declarations reproduce every emitted file byte for byte, and `cmd/check` holds it (§10.4). Others
may read the file; nobody else writes one until the IR proves index obligations. The derivation is
[docs/ir-research.md](../ir-research.md). The prototypes were in `experiments/irproto`, deleted with
the term analysis they measured against (irstep4j; in git before it), and their
measurements are [irp1](../../gauntlet/results/irp1-2026-09-25.md) (lowering),
[irp3](../../gauntlet/results/irp3-2026-09-25.md) (a sparse analysis) and
[irp2](../../gauntlet/results/irp2-2026-09-25.md) (a Go printer).

This document says what the IR **is**: its algebra, its syntax, which programs are well formed, what
each one means, how the residual lowers to it, what a printer may assume, and the file it is written
to. Section numbers are stable, and other documents cite them.

---

## 0. Where it sits

```
source ──read──▶ trees ──D──▶ core terms ──the evaluator, eval/ (eval.md)──▶ IR_A ──analyses: types, facts, obligations──▶ IR_P
                                                                                                                     │
                                                                                                           printer_T (§9)
                                                                                                                     ▼
                                                                                                                host code
```

- **The evaluator writes the IR** as it stages an entry point, statement by statement (ADR 0203). What it writes is closed, monomorphic and first-order
  (research Theorem A). The unsigned word and both rungs above it are chosen on the IR (§7.2). §8 was written of a lowering L from residual terms, which stood between the two until 2026-12-06; what it says each term becomes is what the evaluator writes.
- **One format, two stages.** IR_A is what lowering produces and the analyses read. IR_P is what a
  printer reads. They share the syntax. IR_P is IR_A with two operations removed and every type final
  (§7). A printer never sees an IR_A program.
- **The IR is per (program, target).** Legality is per target (ADR 0026), so the residual is too, and
  so is its IR. Portability is computed by lowering once per target; the IR does not abstract over
  targets.

---

## 1. The algebra

### 1.1 The category

The IR is a presentation of a **distributive Freyd category with Elgot iteration** (research §1.2):

- **Objects** are finite products of the types of §4. A product of one type is that type, and the
  empty product is 1.
- **Morphisms** are the IR's programs from their inputs to their outputs.
- **Composition** is sequencing within a region. The identity is the empty sequence.
- **Products.** An operation with several results, a region with several parameters, and a
  terminator with several arguments are all products. There is no tuple *value* in the IR. A tuple is
  a list of values, and ADR 0031's scope results and ADR 0027's host results are this.
- **Coproducts.** `bool = 1 + 1`. A branch is the copairing `[f, g]` composed with the distributivity
  isomorphism X × (1 + 1) ≅ X + X (Cockett 1993).
- **Iteration.** A loop body is a morphism f : X → Y + X, where X is its parameters, Y is its results,
  `continue` is the right injection and `break` the left. The loop is the **Elgot iterate** f† : X → Y.
- **Effects.** Operations are **central** (pure) or not (Power and Robinson 1997). Central morphisms
  commute with every morphism, and the non-central ones keep their order. Pure plus impure is a
  Freyd category (Levy, Power and Thielecke 2003). The purity of a primitive is ADR 0010's declared
  bit.

### 1.2 The signature Σ

Every operation, with its arity (inputs → outputs), its purity, and the regions it owns. "Pure" means
central.

| operation | arity | pure | regions | denotes (§5) |
|---|---|---|---|---|
| `const k` | 0 → 1 | yes | | the literal k |
| `global g` | 0 → 1 | yes | | a module-level constant (§2.4) |
| `add` `sub` `mul` | 2 → 1 | yes | | ℤ's operation, with a mode (§4.4) |
| `neg` | 1 → 1 | yes | | ℤ's negation, with a mode |
| `div` `rem` | 2 → 1 | yes | | truncating division and its remainder (integers.md §3), with a mode |
| `eq` `ne` `lt` `le` `gt` `ge` | 2 → 1 | yes | | the order and equality on ℤ, into `bool` |
| `call p` | n → m | p's bit | | the target primitive p (§5.3) |
| `index` | 2 → 1 | yes* | | application of a table to an index (tables.md §3) |
| `len` | 1 → 1 | yes | | a table's or buffer's length |
| `array` | n → 1 | yes | | the table given by its graph (tables.md §7) |
| `map` | 2n → 1 | yes | | the map given by its graph (maps.md §3.1) |
| `read` | 2 → 1 + n | yes | | a map read as `option V`: a tag and a payload, n slots for a value of n components (maps.md §2.1; W4 checks n against the map's type) |
| `keys` | 1 → 1 | yes | | a map's keys in ascending order (maps.md §7) |
| `set` | 3 → 1 | no | | a store into a live buffer, consuming it and returning it (ADR 0018) |
| `insert` | 2 + n → 1 | no | | a store into a live map buffer, n components of its value (maps.md §2.1); with none, `(insert %m %k)`, m[k ↦ ⊥], a removal (ADR 0279) |
| `if` | 1 → m | yes | 2 | a branch in value position, joined (§1.3) |
| `loop` | n → m | as its body | 1 | the Elgot iterate of its body |
| `new` | 1 → 1 | no | | a fresh zero-filled buffer of a length, the evaluator's (spec/eval.md §7), each `set` its next version |
| `new-map` | 1 → 1 | no | | a fresh empty map buffer, of a capacity |
| `freeze` | 1 → 1 | no | | the table a buffer holds, its storage the buffer's (ADR 0031) |
| `copy-map` | 1 → 1 | no | | a map value's copy into a buffer, the host's clone (ADR 0216) |
| `tabulate` | 1 → 1 | as its body | 1 | the table `Fin n → V` given by its rule: `alloc (table n f)` |
| `fn τ` | 0 or 1 → 1 | yes | 1 | a λ the host applies during one call (ADR 0143), of callback type τ, its value second-class (W16): used once, as that call's argument. With an operand, `(fn τ %b REGION)`, a lending variant's λ (ADR 0171): its region's last parameter is the lent buffer %b, each exit hands that buffer's version first, and the call's first result b′ is its last version, one type with %b (W4, W5) |
| `the τ` | 1 → 1 | yes | | ascription: the identity on ⟦τ⟧ (IR_A only, §7) |
| `require` | 1 → 0 | yes | | an obligation: no runtime meaning (IR_A only, §7) |
| `assume` | 1 → 0 | yes | | an assumption, the dual of `require`: `if c then skip else ⊥`. An export's `where` (ADR 0028). No runtime code; an analysis may use c after it |
| `restrict` | 2 → 1 | yes | | the table t restricted to Fin n: `i ↦ t i` on i < n. Its domain condition, n ≤ len t, is an obligation (§7) |

\* A read of a **buffer** is pure in the algebra, and its order is enforced by linearity: a buffer is
read only before the store that consumes it (§3, W7). That is ADR 0018's "reads are impure so that
stores stay ordered", with the order carried by data dependence (Wadler 1990).

Two notes on the table:
- **Integer arithmetic and comparison are operations of the IR, not calls.** They are the language's
  own operators, which every target has injected (CLAUDE.md, "Anything promoted to the LANGUAGE"). So
  lowering classifies a call once, by the target's classification, and every analysis reads the
  operation. The 19 entries into the interval analysis and the classification by spelling in each
  consumer (research §0) have one replacement: lowering.
- **A double's arithmetic is the language's, and its realization a call** (ADR 0086, numbers.md
  §6.2). A double is an element of F64 ⊂ N, so N's order and equality on two doubles and a double's
  negation, under which F64 is closed, are the IR's operations (W5). Every other operation of N on
  doubles leaves F64 and is written only under a rounding, which `SelectNumbers` makes the call of the
  target declaration whose `ensure` states it (`call go.fadd`, `call go.fmul`). A host's own float
  operation (`go.f+`) stays a call with the host's meaning, Tier 2.

### 1.3 Regions and terminators

A **region** is a list of parameters, a list of π-parameters (§6), a sequence of operations, and a
**terminator**:

| terminator | meaning | allowed in |
|---|---|---|
| `yield v̄` | leave the region with v̄ | a function body, an `if` arm, a `tabulate`'s body |
| `break v̄` | leave the innermost loop with v̄: the left injection | a loop body |
| `continue v̄` | go round the innermost loop with v̄: the right injection | a loop body |
| `branch c R₁ R₂` | continue in R₁ if c, else in R₂. R₁ and R₂ end in terminators of the same kind | anywhere |
| `unreachable` | control never leaves: the region's last operation is a `call` of `abandon`, crash : E → 0 (errors.md §8). It passes nothing, and since 0 → Y exists for every Y it may end any arm of any tree, whatever the others pass | anywhere |

`branch` and `if` are the **two readings of one coproduct**. `if` composes the copairing with what
follows it, which is a join point. `branch` copies what follows into each arm, which is a tail.
Case-of-case, K ∘ [g, h] = [K ∘ g, K ∘ h], says the two mean the same, and they differ only in size.
The reducer chose between them, and the IR keeps its choice.

**There are no multi-level exits.** A `break` or `continue` leaves only the innermost loop, and no
terminator leaves any other region. This is a theorem about the residual, not a restriction added
here: `again` may not sit under an `if` in value position (ADR 0202), so a loop is left only by its own
clauses. Peterson, Kasami and Tokura (1973) need multi-level exits for *every* reducible graph. The
residual's graphs are a subclass, the one that single-level exits express. P2 printed seven programs
with no label and no `goto` (irp2 §5).

### 1.4 The laws

Every rewrite on the IR (an analysis's, an optimisation's, a printer's policy) preserves meaning,
because it is an instance of one of these equations. Each is named where it is used.

| | law | holds because |
|---|---|---|
| **L1** composition | (h ∘ g) ∘ f = h ∘ (g ∘ f), id ∘ f = f | category |
| **L2** coproduct | K ∘ [g, h] = [K ∘ g, K ∘ h] | the copairing is universal |
| **L3** branch on a known | `branch true R₁ R₂` = R₁ | the injection's β |
| **L4** fixpoint | f† = [id, f†] ∘ f | Elgot iteration |
| **L5** naturality | ((g + id) ∘ f)† = g ∘ f† | Elgot iteration (Bloom and Ésik 1993) |
| **L6** centrality | a pure operation commutes with every operation it does not depend on | Freyd category |
| **L7** weakening of the pure | a pure, total operation whose results are not read may be removed | centrality. In IR_A an operation with an undischarged obligation is not total, and removing it would remove the obligation, so L7 applies there only to operations with none. In IR_P every operation is total (§7) |
| **L8** contraction of the pure | two pure operations with equal operation and arguments have equal results | centrality and determinism |
| **L9** π | a π-parameter equals its source | §6 |
| **L10** connectives | `(if c true E)` is `c ∨ E`, and `(if c E false)` is `c ∧ E` | their definition (ADR 0017, booleans.md) |
| **L11** tabulate | `tabulate n f` = `build n`, then store `f i` at every `i < n` | tables.md: a rule table's allocation |
| **L13** restriction | `index (restrict t n) i` = `index t i`, for i < n ≤ len t | the definition of restriction. It is what bounds-check re-slicing is (§9.4) |
| **L12** η for tables | `tabulate (len t) (i ↦ t i)` = `t`, for an immutable table t | a table is a function on Fin (len t) (tables.md §3), and extensional equality. It does **not** hold for a live buffer, whose later stores the copy must not see |

**What is not a law.** Weakening and contraction of an **impure** operation (ADR 0010), and either
one for a **buffer** value (ADR 0018). No rewrite may copy, drop or reorder one.

---

## 2. Abstract syntax

### 2.1 Grammar

```
program  ::= (ir VERSION (target T) (stage A|P) (ops OPNAME…) global… func…)
global   ::= (global NAME τ const-graph)                      §2.4
func     ::= (func NAME (params PARAM…) (results τ…) [(callback "Q")] [(final)] [(internal)] [(pure)] [(long (%N lo hi)…)] [(rows (%N τ τ…)…)] region)
PARAM    ::= (%N τ)
region   ::= (region [(params PARAM…)] pi… stmt… term)
pi       ::= (pi %N τ (%M REL %K))                             a guard on a value
           | (pi %N τ ((len %M) REL %K))                       a guard on a table's length
REL      ::= eq | ne | lt | le | gt | ge
stmt     ::= (val PARAM… op)                                   one or more results
           | (do op)                                           no result
op       ::= (const LIT) | (global NAME)
           | (ARITH [MODE] [REALIZ] %a…) | (CMP %a %b)
           | (call NAME %a…)                  ; NAME a string when no program can write it (below)
           | (index %t %i) | (len %t) | (array [STORE] %a…) | (map (%k %v)…)
           | (read %m %k) | (keys %m) | (set %b %i %x) | (insert %m %k %x)
           | (if %c region region)
           | (loop [ends] (init %a…) region)  ; ends: proven to
           | (tabulate [STORE] %n region)
           | (the τ %a) | (require %c) | (assume %c) | (restrict %t %n)
term     ::= (yield %a…) | (break %a…) | (continue %a…) | (branch %c region region)
ARITH    ::= add | sub | mul | neg | div | rem [digit]
CMP      ::= eq | ne | lt | le | gt | ge
MODE     ::= exact | trap                                      §4.4; absent only in IR_A
REALIZ   ::= via NAME                                          the realization chosen, below
STORE    ::= store %p                                          a table's storage, below
```

**What a printer may rely on of a name and of an order.** An exported function's NAME is the build's name, a hyphen, and the function's own: `-name=module` and `export fn vertex` are `module-vertex`. The build's name is the program's file's, its marks made a word's, where no `-name` is given. A record is its parts, in the order of its labels' spellings ([data.md](data.md) §2.5), in parameters, in results and in a table's columns alike; the order they were written in is nowhere. The name of any other function, `(internal)` or a body compiled apart, is the compiler's and may change.

**A realization the IR chose is the printers' input, as a mode is.** `via NAME` is the host operation an
integer operation is computed by on a target that states its realizations (ADR 0088, 0089): a later stated
realization whose sets hold the operands' facts and the result's (ADR 0225), `(and exact via js.and-u32 %1
%2)`, or one a realization's term names, `(shl exact via llvm.shl %1 %2)`. Its meaning is the operation's;
`via` says only which host operation computes it. A name no program can write is a string, `via "go.f<="`.

**A loop proven to end** says `ends` (ADR 0269), for a printer to know what a call given a λ does, one that holds a
loop not proven to end being a call that may not come back. Where it is not said it is not known.

**A table's storage** (ADR 0092): on a target that realizes the allocator by a term, `store %p` names
the value `alloc(n, w)` answered, the region a `build`, `tabulate` or array literal makes its table in.
It is a use of %p, a `ptr`, defined before the statement (W2), and on no other operation (W4).

`%N` is a value: a decimal id, unique in its function. `τ` is a type (§4.1), and `LIT` an integer,
float, string or `true`/`false` literal as the reader reads one.

**Every list has a head.** `(params)` and `(init)` may be empty of values, but no form is `()`. Every
node of the syntax tree names its constructor, so a reader dispatches on the head alone and an
unknown head is an error that names it. `[ … ]` marks an optional part: a region with no parameters
omits `(params …)`.

**The lexical syntax is the language's**: its atoms, literals and strings, with `;` comments as gaps
(ADR 0024). The **list structure is raw**. `core.Read` cannot read the file, because it desugars
`loop`, `let` and `build` as it reads them, so the IR's reader is the same lexer with that dispatch
off.

### 2.2 Every value is typed where it is defined

A parameter, a π and every result of a `val` carry their type. **A printer infers nothing.** P2's
275 lines of unification (irp2 §6) are the compiler's job, done once, and their result is written into
the file.

**How lowering types IR_A** (`ir/typing.go`). The residual is monomorphic and first-order, so a
value's *sort* is the **most general unifier** (Robinson) of a set of equations over the free algebra
of type constructors: `int`, `f64`, `bool`, `string` and host atoms of arity 0, `table` of arity 1 and
`map` of arity 2. Literals, signatures and each primitive's declared arguments and results seed the
equations. The algebra is taken modulo two identifications:
- **ρ_T's kernel on a declared alias.** Java's `double-array` is realized exactly as `(array f64)`, so
  the two are one sort. The alias is inverted over a finite candidate set, and only when the inverse
  is unique.
- **`any` is the top of the language's type relation** (types.md), not a constructor: it satisfies
  every equation and fixes nothing.

**A join is an inequality, not an equation.** Into an `if`'s result, a loop's parameter or result,
and the function's result, values *flow*: ty(source) ≤ ty(join) under the target's declared
subsumption. Unification leaves such a value with whichever source it met first. So after solving,
`joinFlows` raises each one to the join of its sources' types, where they are strictly comparable and
of one representation (types.md §3.2, `emit.Target.JoinSameRepr`). `(if c "" b)` with b a
`go.bytestring` is a `go.bytestring`, whichever branch comes first.

A buffer and a table are one sort, and which one a value is, is the least solution of the flow rules
of ADR 0018 and 0020. A range is written only where a definition **declares** one (a signature, a
primitive's result, an ascription). Every other integer is `int`, the target's word, until the
analyses write the final range (§7). A value no equation reaches is `any`, which IR_A allows and IR_P
does not (W9).

**A demand is an upper bound, met last.** A primitive's declared parameter and the function's declared
result are demands: an argument flows into a parameter and a yield into the result, σ ≤ ω, as at a
join. They are applied after every defining constraint (constants, primitives' results, stores, a
build's buffer), and fix only what is still unknown; a known type meets its demand at W5, by
subsumption. Until localtab-2026-10-14 the result was no demand at all, so a table whose only
constraint was a read the function returns kept the element `any`:
`(let src (local s (table (+ n 1) 0) s) (src n))` failed W9 on Go and Java at every declared result.

**A zero-filled element that nothing fixes is the integer.** `(table n 0)` is `build`'s zero-filled
buffer with no fill loop (local.md §1), and it names the zero of every set of numbers (tables.md §14.3). When no store writes the
buffer and no demand reaches a read of it, no element is observed at any sort, so every choice gives
the same observations, and the one chosen is the sort the literal names. This is defaulting an
unconstrained type variable (the Haskell Report, §4.3.4), and the rule `settleZeros` already applies to
a slot's zero, `#any` (ADR 0042).

**A value still `any` on a target that types its values is refused in words**, at the end of the step
to IR_P (`untypedValue`, `ir/final.go`), naming the operation that defines it, before W9 says it by
number. A verifier failure reports a fault in the compiler, and a refusal reports what the program
lacks. As a parameter nothing types already was, the refusal comes before W9. The one shape known to reach it is a map built and never
written or read, `map any any`.

### 2.3 Regions own their parameters

- `loop`'s region has one parameter per loop variable, and the `loop`'s operands are their initial
  values.
- `tabulate`'s region has one parameter, the index.
- An `if` arm, a `branch` arm and a function body have none. A function's parameters are the `func`'s.

### 2.4 Globals

A global is a **closed constant**: an `array` or `map` graph of literals, named at module level
because staging did not substitute it into every use. A free name that is not one is a closure, which
callbacks.md refuses before lowering.

### 2.5 Program functions (ADR 0101)

A **program function** is a function of the program's text that another one calls: an instance of a
compiler library (ADR 0035), checked once as a theory, closed and first-order. `call f ā` applies it,
and it is ⟦f⟧(ā), the same value β-reducing its body into the call would give. Not inlining is
semantically free; what it changes is where the arithmetic is decided:

- **its parameters and result have declared sets**, a numeral's table `array int 0 4294967295`;
- **an argument's fact must lie in its parameter's set**, an obligation at each call (§7), decided or
  refused there;
- **the callee is decided once, under its parameters' sets**, and its result's set is a claim its
  body proves, a table's element range by its stores (ADR 0072, on a table);
- **ownership is the frame rule**: the arguments are borrowed and the result is a birth, owned by the
  caller (ADR 0096). W13 checks the callee's side: every table it returns is born in it, never an
  argument or a part of one.

**Keeping an instance never changes a verdict** (ADR 0102, P4). An instance its contract does not
prove, and one whose call a program cannot make (an argument outside its parameter's set), is inlined
at its sites and decided there, as before ADR 0101. So a program is accepted wherever inlining accepts
it. `Entry` takes the entry through the pipeline again with that instance inlined, at most once per
instance.

A program function is named in the target's primitives with its signature and a flag saying an IR
function defines it, so every pass reads it as it reads a call; its body is in the program's text, so
a printer reprints from the text alone (ADR 0038).

---

## 3. Static semantics: well-formed programs

A program is well formed when all of the following hold. Lowering produces only well-formed programs,
and every analysis and printer may assume them. **A check for each is part of the implementation**:
a verifier, run after lowering and after every pass that rewrites the IR.

- **W1 (single definition).** Each `%N` is defined once in its function: by the `func`, a region's
  parameters, a π, or a `val`.
- **W2 (scope is nesting).** A value is used only after its definition in the same region, or inside a
  region nested there. Dominance is lexical, so no dominator tree is ever computed (research §3).
- **W3 (terminators).**
  - `break` and `continue` appear only in a loop body's terminator tree: the body's own terminator,
    or recursively the arms of its `branch`es. Their target is that loop.
  - `yield` appears only in a function body's or an `if` or `tabulate` region's terminator tree.
  - A region nested in an operation (`if`, `loop`, `tabulate` and the rest) cannot `break` out of an
    enclosing loop (§1.3).
  - `unreachable` ends only a region whose last operation is a `call` of `abandon`, so control cannot
    fall out of it. It contributes no values to W4's arity or to its owner's results; a function body
    with no other exit takes its declared results.
- **W4 (arities).** Every terminator of one region's tree passes the same number of values: its
  owner's results for `yield` and `break`, and the loop's parameters for `continue`. An operation's
  results match Σ, and a `call`'s match the primitive's declared results.
- **W5 (typing).** Every operation is applied to operands of the types its rule requires (§4.3): an
  integer operation's are integers, but for a comparison of two doubles and a double's negation, which
  are N's on F64 (§1.2's notes, ADR 0086). Every value flowing along an edge (an operand, `yield`, `break` or `continue` into a parameter or
  result) satisfies the flow rule. Its reading depends on the stage:
  - **in IR_A it compares sorts**. Every range is read as the representation ρ_T gives it (`int`,
    `u64`, `big`), through tables and maps, and the relation is the type checker's own (types.md).
    Whether a value lies in a declared range is an **obligation** (ADR 0028) that the analyses
    discharge. It is not a typing question: an unranged `(array int)` flowing into `os.text-of`'s
    `(array (int 0 255))` is well typed in IR_A, and its range is proven or the program is refused;
  - **in IR_P it is containment**, τ ≤ σ iff ⟦τ⟧ ⊆ ⟦σ⟧ (§4.1), covariant in elements, with equal
    element representations for tables (§4.3). A table handed to a function of the program or answered by one,
    a body compiled apart among them, is held as wide as the header it is read by says.
- **W6 (π).** A π's type is contained in its source's type, and its source and other operand are in
  scope. A length π's source is a table or buffer. **And its relation is justified by its arm's guard**
  (Theorem E, §6): the arm is entered only when the guard c has the value b, and the π's literal, or
  its flip, is among I(c, b), the literals ⟦c⟧ = b implies. A π on a region no branch enters is
  refused.
- **W7 (linearity).** A buffer-typed value is **consumed** (a `set`, an `insert`, a `yield` or
  `break` out of its scope, a `continue`, or a `call` declared to consume it, host-buffers.md) **at
  most once on every path**. It is read (`index`, a borrowing `call`) only before it is consumed.
  **`len` is not a use**: `set` passes its buffer's length through, so len ∘ set = len ∘ π₁ and the
  length of a consumed buffer is its successor's. The Windows map library needs it. `set` and `insert` take a live buffer and never a frozen table (ADR 0031).
- **W8 (effects).** Impure operations are ordered by their position in the region, and a rewrite
  keeps that order (L6 applies only to pure ones).
- **W9 (the stage).** An IR_P program contains no `the` and no `require`, every arithmetic
  operation has a mode, and every type in it is final (§7): no `any`.
- **W10 (covering).** Every operation used is in the header's `ops`, and every `call` names a
  primitive the target declares (ADR 0002).
- **W11 (release).** A `call` of `release` on a table t (ADR 0096) frees t's storage, so it needs
  every reference to it dead, which the verifier re-derives independently of the pass that placed it:
  - t is **owned**: a `new`, `tabulate` or array literal with its storage, a `the` of an owned value,
    or a parameter or result every one of whose incoming values is owned and moved in, moved once,
    with no loop between its definition and that move; a struct's table field is moved into its
    `cell-ref` and out at the cell's one `cell-get` of that leaf, in the same region, where the cell
    meets nothing but host calls and its reads (ADR 0136 item 1);
  - t itself is **moved nowhere**: no `init`, `continue`, `break`, `yield` or `the` passes it on;
  - **nothing uses t after the release**, on any path: no later operation in its region, none after
    it in an enclosing region, and the release is not inside a loop that t's definition is outside of;
  - **at most one release of t on every path**.

  **A table of numerals owns what it holds** (ADR 0189 item 6, `ir/ownnum.go`), an invariant of the type, re-derived whole:
  - each numeral **put** in one (a store's value, a rule's yield, a literal's entry) is owned and moved there, or is the zero in read-only data;
  - each **read** out of one is used before any point where its table may be written, a store or a call it is lent to, and is not what the function answers;
  - `release-numeral` stands only right before the store that writes over the place it frees, or in the loop that drops a table right before its own release.

  (A release right after a `build` scope whose buffer no result froze, gauntlet-2026-11-16, went with
  the scope: a buffer is `new`'s, and its death is the table's.)
- **W12 (reuse).** A `call` of `reuse(tok, n, w)` takes a dead table's region as the storage of a new
  table of n elements of w bytes (ADR 0096's reuse), and the verifier re-derives it:
  - n and w are static, and tok is **null**, or **the storage of a table of the same size** (n·w + 8
    bytes), used by nothing after its storage was taken and released by nothing, or **a dead build's
    region** of the same size, W11's, named by nothing but its build and the point that hands it on;
  - a loop's token parameter is **linear**: on every path through the body it is consumed exactly
    once, by one `reuse` or one `discard` (its release unless null), and every source of it, the
    loop's `init` and each `continue`, is null or such a storage;
  - **across a call** (ADR 0125): a call of an instance's token variant `f~tok` consumes the pair
    it is handed last, (tok, k), as a `reuse-fit` would, at the width of its result's elements; and
    inside the variant the token parameters are a source, named once, by the `reuse-fit` that
    stores the table every return yields, outside any loop.
- **W15 (a region's layout).** A table's storage was asked at w bytes an element, recorded on its
  statement (`RawW`), and its final layout b, ElemBytes of its IR_P type, is w: wider is an allocation
  smaller than the table, and narrower a region given back at a size it was not asked at, which goes on
  another size's list (ADR 0324) and is lost (`ir.CheckStorageLayout`, run by ToP after Finalize;
  `PlantLayoutNarrowed` lets it be narrower, numeralwidth-2026-12-31).
- **W18 (a window).** A table a call that is not pure answers, its declaration not claiming it given
  (`ensure r ↦ _`, ADR 0191), is a window, and no call that may write its memory lies between the
  definition of a value that may share that memory and a use of it, nor does one leave the function
  (`ir.CheckLent`, by the states, [states.md](states.md), run on the function as lowered; window-2026-11-29). A call may write it where an
  owner, a host object the window's call was given, is among its arguments, or where an owner is not the
  function's own: new at every call it comes from, and only ever a receiver.
- **W19 (what is taken).** A value a host's call gives, `ensure p ↦ _`, of a kind some call takes, `where p ↦ _`, is taken once on every path from the one, and neither it nor
  what is made of it is an operand after; what is taken is such a value, given of the object it is taken with (ADR 0261 item 6,
  [lock-2026-12-22](../../gauntlet/results/lock-2026-12-22.md)). `CheckTaken`, asked before the decision. A path that ends the program with status 0 is an end as a return is; one that stops it, by `abandon` or another status, owes nothing (ADR 0302).
- **W20 (a table an object keeps).** A table given to a host's call that does not give it back is no operand after a call given a reference to a cell of an object that may hold it, and where such a
  call may follow, the table was made new by a call: it is no constant, parameter or element ([keptin-2026-12-23](../../gauntlet/results/keptin-2026-12-23.md)). `CheckLent`, with W18: one sentence, that a table is read at the state it was had at.

---

## 4. Types and representation

### 4.1 The types

```
τ ::= (int LO HI) | int | f64 | bool | string | NAME
    | (array τ) | (buffer τ) | (map τ τ) | (prod τ τ τ…) | (callback "Q")
```

These are the language's types (types.md), with the range written out. `string` is Σ* (ADR 0030).
- A bare `int` abbreviates `(int LO_T HI_T)`, the target's word. It is what IR_A writes for an
  integer whose range no definition declared.
- A bare NAME is a type the target declares: a host's own type (`go.bytestring`, `go/os.File`), or
  a representation above the word (`u64`, `big`).
- A table's type is its elements', and its length is said apart, `(long (%N lo hi)…)` on the function, where the reading is
  cut: a loop's variable, a parameter of an internal function, a call's result. One made by a statement is as long as the
  statement says, and a choice's or a loop's result as long as its ways are. It is evidence, as an integer's range at a loop's
  head is: no printer reads it, and `ir/judge` asks it of what comes in.
- `(rows (%N τ τ…)…)` are the sets of a table's columns, in IR_A, of a parameter that is a table of products: its type has them
  as one. A function's proof is stored under its text and run from it, and it may rest on a column's own set.
- `(callback "Q")` is the claim Q of a λ a host applies (ADR 0143). Its name is in quotes, as a
  call's callee is: a lending variant's, `Q#lend` (ADR 0171), is no identifier.
- `any` is written for a value no equation reached (§2.2), in IR_A only.

Inside the compiler a type is its canonical spelling (`array int 0 255`), and `TypeText` and the
reader are inverse bijections between the two spellings.

Their sets:
- ⟦(int LO HI)⟧ = { n ∈ ℤ | LO ≤ n ≤ HI };
- ⟦f64⟧ is IEEE 754 binary64;
- ⟦bool⟧ = 1 + 1;
- ⟦(array τ)⟧ = ⋃ₙ (Fin n → ⟦τ⟧), where Fin n = {0, …, n−1};
- ⟦(buffer τ)⟧ is the same set as ⟦(array τ)⟧, used linearly;
- ⟦(map κ τ)⟧ is the finite partial functions ⟦κ⟧ ⇀ ⟦τ⟧.
- ⟦(prod τ₁ … τₙ)⟧ is ⟦τ₁⟧ × … × ⟦τₙ⟧, n ≥ 2, written only as a map's value (maps.md §2.1).

Every type denotes a set, and **containment is subtyping**: τ ≤ σ iff ⟦τ⟧ ⊆ ⟦σ⟧. Arrays and maps are
covariant, because they are immutable values.

### 4.2 Representation is a function of the type

A target T realizes each type with a host type, by a function

    ρ_T : types → host types

that is **data**. It is read from the target's `repr` and `int-repr` declarations and never computed
from a fact:
- ρ_T(int LO HI) is the target's word when [LO, HI] ⊆ S_T. It is U on Go when [LO, HI] ⊆ U∖S. Past
  both it is the declared big representation (ADR 0026, 0029).
- Inside a table, ρ_T picks the narrowest `int-repr` that holds the range (elemwidth-2026-08-27).
- ρ_T is **monotone**: τ ≤ σ implies ρ_T(τ) is no wider than ρ_T(σ).
- **A scalar's range is written in IR_P too** (irstep3java-2026-09-25). Finalize gives every
  integer value that is not a function parameter the range of its interval fixpoint. A parameter
  keeps its declared type, because callers were compiled against it. On Java, ρ picks between
  two host types: `int` when the range lies within [−2³¹, 2³¹−1], `long` otherwise. So an index
  proven small is Java's `int`, and no access takes a cast.
- **An operation is computed in the join of its representations.** Let R be the widest of
  ρ(operands) and ρ(result). The printer computes in R, then narrows to ρ(result). This is exact:
  every operand and the true result lie in R, so the host's operation on R is ℤ's, and the result
  lies in ρ(result). It holds for `div` and `rem` as well. The residue map ℤ → ℤ/2ᵏ covers only
  `+ − ·`.

So **the type on a value is the representation decision**, made by the analyses before printing and
written into the file (research §6). A printer spells ρ_T(τ), which is a lookup.

### 4.3 The flow rule, and the narrowest uniform representation

Along a flow edge from a value of type τ into a parameter or result of type σ (an initial value,
`continue`, `break`, `yield`), the rule is τ ≤ σ, and:

- **For a scalar, a change of representation is a coercion** the printer emits (int to u64, word to
  big). It preserves the value, because the value lies in ⟦τ⟧ ⊆ ⟦σ⟧, which both representations
  contain. It is the embedding of ℤ that ADR 0026's residue map commutes with.
- **For a table, a buffer or a map, the representation must be equal**: ρ_T(τ) = ρ_T(σ). Converting
  one would be a copy, and a copy is hidden allocation, which is forbidden.

**Theorem D (the narrowest uniform representation).** Take the graph whose nodes are a function's
table-, buffer- and map-typed values and whose edges are its flow edges. Let r(x) be the element range
the analysis proves for node x, and let hull(C) be the least interval containing r(y) for every y in a
connected component C. Then:
1. in every typing that satisfies the flow rule, the element representation is **constant on each
   component**;
2. a representation R is admissible for C iff it holds hull(C);
3. so the **narrowest** admissible one is ρ_T(hull C). It is attained by giving every node of C the
   element type hull(C), which satisfies the flow rule;
4. it is computed by union-find over the edges, then one join per class.

*Proof.*
1. Each edge forces equal representations at its ends, and equality is an equivalence relation, so
   it holds between any two nodes joined by a path.
2. Soundness requires the representation of each x to hold r(x). One R serves the whole component,
   so R holds every r(y). An integer representation's set is an interval, so it holds all of them iff
   it holds their hull.
3. By definition, ρ_T picks the narrowest representation holding a range. Giving every node the same
   type hull(C) makes each edge an equality, so both τ ≤ σ and equal representation hold.
4. Union-find computes the components, and the hull is a join over each one. ∎

Along an edge that is not on a cycle (an initial value into a loop parameter), the ranges may differ
and the representation may not. That is why the theorem is about representations and not about
ranges.

**Theorem D′ (with fixed members).** A class that touches a **declared** representation takes it:
a signature's parameter or result, or a primitive's argument or result. The host compiled that
declaration, so no other representation is admissible. It is sound because every member's values lie
in the declared set. **That premise is an obligation Finalize discharges**: the class's proven element
range (the reduced product below) must lie inside the declared element, or the program is refused,
naming a literal element when one is at fault (literal-elements.md). Until irstep4a-2026-09-26 it was
assumed: `(x.take (array 104 300 33))` against a declared `(array (int 0 255))` printed
`[]byte{104, 300, 33}`. The term backends had checked it at emission. **A signature's declared arity is
the same kind of boundary**: a body yielding a different number of values than the signature declares
is refused in lowering. Two different fixed
representations in one class are a program the host cannot type, and are reported. A class with no
fixed member takes ρ_T of its hull, as in Theorem D (`ir/final.go`).

**The hull is a reduced product of two factors** (Cousot and Cousot 1979). Each factor is a sound
over-approximation of the class's elements, so their meet is: γ(a ⊓ b) ⊇ γ(a) ∩ γ(b).
- **The term factor** is the hull of the class's sources as the analyses on terms see them. For a
  `build` it is the interval analysis on the build's own λ, written at lowering (`BufferRange`: its
  stores joined with the zero fill). For a literal it is its constants. A source nothing bounds is the
  word.
- **The IR factor** is **array smashing, flow-insensitive** (Blanchet et al. 2003): the join of every
  value ever placed in one of the class's tables. That means a build's zero fill, each stored value, a
  literal's elements, a tabulation's yields, and what a declaration says of a table from outside. Each
  value's fact comes from the IR's own interval domain (`ir/interval.go`), which reads `assume`s
  (Theorem E's reasoning, applied at entry). A value read back out of the same table carries that
  table's own fact, so a circular dependence is sound.
- **A class a host may write** through an argument no declaration fixes takes the word.

This is LoopOneJoin's rule and P2's "widths once per class" (irp2 §6), derived rather than
special-cased. The analysis supplies each node's element range.

### 4.4 Modes of integer arithmetic

An arithmetic operation carries a **mode**, which is decided by the analyses and final in IR_P:

| mode | meaning | printed as |
|---|---|---|
| `exact` | the result is proven inside ρ_T(result type) | the host's operation, unchecked |
| `trap` | the program asked for `-checked`, and the result is not proven | the host's checked operation, which traps outside the representation |

`(rem digit %x %d)` says more than its result's: x / d, which nothing computes, is proven a natural of the word. It is the condition of a processor's division of two words by one, whose remainder
alone is read, and W14 refuses a remainder of a double word by a run-time word without it.

An operation with neither mode is not in IR_P. Such a program is refused, by ADR 0019 as amended by
0026. A `div` or `rem` by a divisor that may be zero keeps integers.md's meaning, which this
specification does not restate.

---

## 5. Dynamic semantics

### 5.1 The monad

Let W be the host world (the state host calls read and write). A morphism X → Y denotes a function

    X → T Y,   T Y = W → ((Y × W) + Trap + ⊥)

- `Trap` is a `trap`-mode operation leaving its representation, or a host's own failure.
- ⊥ is non-termination.
- T Y is ordered with ⊥ least. Morphisms ordered pointwise form an ω-complete partial order, and
  composition is continuous (the Kleisli category of T is CPO-enriched).
- A **pure** operation factors through the unit: it neither reads nor writes W.

### 5.2 Regions

A region denotes a morphism from its parameters, together with the values in scope, to T(Exit):

    Exit = Yield Ȳ + Break B̄ + Continue X̄

The operations run in sequence, each extending the environment. A `branch c R₁ R₂` is R₁'s meaning
if ⟦c⟧ = true and R₂'s otherwise.

### 5.3 Operations

- **Integer operations** are ℤ's, computed exactly (ADR 0026). In IR_P mode `exact`, the result is in
  ⟦τ⟧ by proof. In mode `trap`, a result outside ρ_T is Trap.
- **`call p ā`** is the target's primitive: its model is the host's function (ADR 0021, "a target is a
  model"), and its purity is its declared bit. A program function's call is its body applied (§2.5).
- **`index t i`** is t(i). It is defined only on 0 ≤ i < len t. That is its domain, which in IR_P is
  **discharged** (refinements.md §3a), so a printer may emit an unchecked access, and a host's own
  check is never relied on (noprop-2026-09-25).
- **`if c R₁ R₂`** runs the chosen arm to its `yield` and binds its results. It is [R₁, R₂] composed
  with what follows (L2).
- **`loop ā R`.** Let f = ⟦R⟧ read as X → T(B + X), with `break` the left injection and `continue` the
  right. Then

      ⟦loop ā R⟧ = f†(ā),   f† = ⨆ₖ fₖ,   f₀ = ⊥,   fₖ₊₁ = [η, fₖ] ⊙ f

  where ⊙ is Kleisli composition and η the unit. That is the least solution of L4, which exists by
  Kleene's theorem because composition is continuous. Termination (sct) is a separate proof that
  f†(ā) ≠ ⊥ for every ā.
- **`new n`** allocates a buffer of length n, zero-filled (tables.md §14.3); each `set` is its next
  version, and `freeze` the table it holds, from then on an `(array τ)` (ADR 0031); **`new-map`** is
  the same for an empty map of capacity n (maps.md §6). (`build n R` and `build-map n R`, a scope
  whose region's parameter was the buffer, were the old lowering's; no compile has written them since
  the evaluator, and they were deleted, owedsweep-2026-12-10.)
- **`tabulate n R`** is the table i ↦ ⟦R⟧(i) on Fin n (L11).
- **`read m k`** is (0, m(k)) when k ∈ dom m, and (1, ⊤) otherwise, where ⊤ is a value of V the
  program cannot observe (maps.md: the payload is read only under tag 0).
- **`the τ a`** is a; **`require c`** has no runtime meaning (§7).

---

## 6. π-parameters

A π-parameter `(pi %N τ (%M REL %K))` of a region that is a `branch` or `if` arm **is %M, renamed** for
that arm (L9). Its type τ is %M's type narrowed by the guard. A length π renames a table, and its
guard narrows the table's length.

**Theorem E (a π's guard holds).** Suppose an arm is entered only when its guard condition c holds,
and c implies `%M REL %K`. That is the case when c is that comparison, or, on the true side of a
conjunction and the false side of a disjunction, a conjunct of it. Then every execution that enters
the arm satisfies ⟦%M⟧ REL ⟦%K⟧.

*Proof.* By §5.2 the arm runs only if ⟦c⟧ = true (or false, for the else arm with the negated
relation). The implication is the definition of ∧ and ∨ (L10). ∎

**The literals a guard implies** (W6, `ir/verify.go`). Lowering builds a guard from comparisons and
`if`s: a ∧ b is `if a { b } else { false }`, a ∨ b `if a { true } else { b }`, ¬a
`if a { false } else { true }`, and a chain nests further branches in an arm. So I(c, b), the set of
literals ⟦c⟧ = b implies, is computed over that structure:

    I(x REL y, b)                 = {x REL y} if b, {x ¬REL y} if not
    I(if a {arm₀} else {arm₁}, b) = ⋂ { I(a, true) ∪ R : R a route of arm₀ to b }
                                    ∩ ⋂ { I(a, false) ∪ R : R a route of arm₁ to b }

A *route* is a path through an arm's branch tree to a `yield`: it implies the guards taken on the way
and I(yield, b), and a constant yield is a route only when it is b. With no route the arm is
unreachable, and every literal holds of it vacuously. Values are compared modulo π and ascription
(L9), modulo a conversion between representations, which is the identity on the integer it holds
(ADR 0083), and a constant by its literal. The unsigned word's comparisons are ℤ's on the integers it
holds. So the false side of a ∧ b implies nothing atomic, since ¬a ∨ ¬b has two routes and their meet
is empty, while the false side of a ∨ b implies both negations.

**Consequence (sparse analysis).** An abstract domain gives each value **one** fact, at its
definition, and a π's fact is its source's fact met with the guard's constraint. By Theorem E and L9
the concretisation is sound. No abstract state per program point is kept, so nothing is copied at a
branch. That is the 57.7% of freq's compile allocation that P1 measured and P3 removed
(12–115×; irp3 §1). This is Bodík, Gupta and Sarkar's e-SSA and Ananian's SSI, placed as region
parameters, and it adds no operation to Σ.

**Lowering places a π** on each operand of a guard that is a bound value or the length of a bound
table, and on each operand of the comparisons a connective implies (irp3). More π-parameters are
never wrong (L9) and cost only their definition.

**Equality (≡).** At a point ρ, let Γ(ρ) be the equalities the guards over ρ imply (I above, the
`eq` literals). ≡_ρ is the **least congruence** on the values in scope containing Γ(ρ) and L9: a π and
an ascription are their source, a constant its literal, and a pure operation's value is another's
where their operations are one and their operands ≡_ρ (a read of a table, its length, and every
arithmetic and bitwise operation; a store's result is a new buffer, a host's call a value of its own).
It is computed by congruence closure (Downey, Sethi and Tarjan 1980; Nelson and Oppen 1980). Every
analysis that takes two values for one takes them by ≡ or by less of it, never by more: the
intervals' numbering (`ir/onevalue.go`) is exactly ≡ with Γ empty on the integer operations, as
`TestTheNumberingIsTheLeastCongruence` asks of a closure written the plain way; the prover's terms
contain it, with LIA's equalities beside (the Ackermann reduction); the judge reads its own part of
it from the text alone ([equality-research](../equality-research.md)).

---

## 7. Obligations, and the step from IR_A to IR_P

An **obligation** is a condition every execution reaching a point must satisfy for the program to
denote (refinements.md §3a). There are three sources:
- **implicit in an operation**: `index t i` requires 0 ≤ i < len t. An arithmetic operation requires
  its result in ρ_T, unless its mode is `trap`;
- **`require c`**: a declared precondition (ADR 0028), placed by lowering where the reducer marked it;
- **`the τ a`**: ascription, whose range the analyses may use and must justify (types.md).

**The step from IR_A to IR_P** is the only place a program can be refused after lowering. It happens
exactly when:
1. every obligation is discharged by one of refinements.md §3a's three routes: a proof in the
   product of the domains, an assumption that is the same term, or the evaluation of a closed
   comparison. Otherwise the program is refused, naming the obligation;
2. every arithmetic operation's mode is decided (§4.4);
3. every type is final: the analyses' ranges are written onto the values, and table classes take
   their representation (Theorem D′, the reduced product of §4.3). The rewrites the step makes, such
   as bounds-check re-slicing by L13 (§9.4), happen here, where their premises are discharged;
4. `require` and `the` are erased: a `require` is removed, and a `the`'s result is replaced by its
   operand.

**Soundness per (domain, operation).** An analysis is a model of Σ (research Theorem B). Its soundness
is that each abstract operation over-approximates §5's concrete one, with π by Theorem E and `loop` by
a post-fixpoint reached by widening. So the planted-fault table of a domain has one row per operation
of Σ, and an operation with no row is a gap by construction, not by oversight.

### 7.1 The interval domain (`ir/interval.go`, `ir/trip.go`)

One fact per value: an interval, and for a table its length and its element (smashed). The intervals are
over ℤ̄ with finite ends in E = (−2¹²⁶, 2¹²⁶), the term analysis's lattice; an end a computation takes
outside E becomes the infinity on its side, which only enlarges γ. E makes U = [0, 2⁶⁴) exact and tells
"bounded, not by this word" from unbounded, which the decision needs. An infinite end carries no number,
so equal facts are equal values, which is how a loop recognises its fixpoint. The rules beyond the
per-operation table, each with its soundness argument and its check:

| rule | what it concludes | why it is sound |
|---|---|---|
| widening with thresholds | a loop's ends stop at the function's constants, k ± 1, 0 and the word's ends, for 16 rounds; the plain widening after them | Blanchet et al. 2003. Every chain is finite; the plain phase bounds its length when the thresholds are dense |
| `assume` through π | narrowing a π narrows its source | the two names denote one value |
| the other side of a π | `Of Rel Other` narrows Other by flip(Rel) | the same relation, read from its right |
| the arm conditions | an arm of `if` or `branch` applies its guard, the false arm its negation; c ? A : B having a value is (c ∧ A) ∨ (¬c ∧ B), each disjunct refined alone, one refined to ⊥ dropped, two joined value by value (a ∧ b holding and a ∨ b failing have one live disjunct); an arm's value is its yield, never its branch's first yield | the arm runs only where the guard has that value; α preserves joins (Cousot and Cousot 1979), so the hull of the disjuncts' boxes is the disjunction's best box (ADR 0183) |
| a guard's difference | x rel y, or (p − q) rel c, is an entry of the zone for x − y on the arm, joined as values are, read by x − y's transfer | Miné 2001: the difference is a coordinate of the box |
| the enclosing conditions | an arm applies again each enclosing condition whose refinement joined two live disjuncts, where its support meets the arm's own refinement | the arm holds every enclosing condition (immutable values); Granger 1992, a local decreasing iteration, each step sound |
| a proven invariant | its linear conjuncts are `assume`s at its loop's head | Hoare's rule proved it at entry and kept by every back edge |
| the power | `pow`, xⁿ for x ∈ [a, b], n ∈ [c, d]: the hull of xᵏ's image over k ∈ {c, c + 1, d − 1, d}, monotone in x for odd k, the square's shape for even k; expanded after the decision (pow.go) | |x|ᵏ is monotone in k for |x| ≥ 1 and 0ᵏ ∈ {0, 1}; exact on integer boxes (ADR 0185) |
| a term's lemma | a product marked `Lemma` is met with its `Type`, and that bound's ends are its loop's thresholds | square-and-multiply's products are each x^k, k ≤ n, so |x^k| ≤ max(1, |xⁿ|) (ADR 0185) |
| backward propagation | a narrowed value narrows its operands through `+ − neg`, `·` by a literal, and squaring | HC4-revise (Benhamou et al. 1999): each inverse contains every preimage |
| Theorem 1, trip bounds | p ∈ [z.lo + B·min(Δ.lo, 0), z.hi + B·max(Δ.hi, 0)] for B back edges and steps in Δ | induction on the back edges taken |
| Theorem 2, the bound B | an increasing or decreasing ranking parameter, or one divided by c ≥ 2 | before the k-th back edge the ranking parameter has moved k − 1 steps |
| the step Δ | read off the continue's argument: `+`, `−`, an `if`'s arms, an inner loop's result whose parameter never decreases | each clause is ℤ's arithmetic on the values |
| Theorem 3, bounded increments | a buffer's cells stay in [min(z.lo, Zlo) + B·min(Δlo, 0), max(z.hi, Zhi) + B·max(Δhi, 0)] when every store is fresh (in Z) or a read of the buffer plus Δ | a read is a cell at the iteration's start, so one iteration raises the maximum by at most max(Δhi, 0) |
| Theorem 3 composed | a table stored into has cells ≤ max(M, F) + S of the first table's M: a store of max(F′, e + δ) gives max(F, F′) and max(S, δ⁺) where e is read of the first table, S + δ⁺ where of the table stored into; an inner loop of at most B turns, each (F₁, S₁) and ending with (F₂, S₂), gives max(F, F₁, F₂) and S + B·S₁ + S₂ | Theorem 3 for the inner loop, its first table bounded so already; a choice has the larger of its arms' (`growth`, `ir/trip.go`) |
| repetition | Theorems 1–3 repeat while they tighten | a narrowed cell narrows a step read from it; each round meets sound facts |
| the unsigned word | `u64-of`, `int-of-u64` and `u64+ − ·` are the residue map ℤ → ℤ/2⁶⁴ into U or S; `u64/`, `u64%` are ℤ's on U; `u64< … u64=` are ℤ's order on U | the exact image; the identity on S ∩ U, which is where wordsel places them |
| the mask and the shift | x & m ∈ [0, m] for m ≥ 0; x >> k = ⌊x / 2ᵏ⌋ for x ≥ 0, k ∈ [0, 62] | two's complement AND; the logical and arithmetic shifts agree on x ≥ 0 |
| an unreachable arm | a ⊥ π, or a guard that narrows a value to ⊥, makes every value of the arm ⊥ and its exits contribute nothing | the π is its source restricted to the guard (Theorem E), and nothing satisfies it |
| the step at one continue | Δ ⊆ fact(v) − fact(p), both at that continue, met with the symbolic step; a dead continue adds none | p is narrowed by the arm's guards there; a reset to a literal below the guard is a decrease |
| B = ∞ | with no ranking parameter, a side whose step is zero keeps its initial end (Theorems 1 and 3) | the induction step p_{k+1} ≥ p_k (or ≤) needs no count |
| the relational difference | `(- x y)` ∈ Δ(x against y), and the mirror | the step is the exact difference; the interval difference forgets the relation |
| a value passed to a receiver | a value defined in a region that hands it to a receiver (a continue's parameter, a yield's result) meets the receiver's fact, top-down | regions are straight-line to their terminator, so on every execution that defines it, it is the receiver's value |
| a primitive's `ensures` | `(= result E)` and its half-lines bound the call's result, E over the arguments' facts | assumed where the primitive's `where` was discharged, and every one was (ADR 0028) |
| Theorem 1 on a difference | p − q ∈ (z_p − z_q) + B·Δ, with Δ from linear forms, so atoms cancel; p ∈ that + fact(q) | a difference of parameters is a function of them, and Theorem 1's induction applies |

The domain is checked two ways:
- **locally**, by the soundness table: every operation against ℤ, exhaustively on small intervals;
- **at loops**, by executions: a concrete interpreter over ℤ (`ir/run.go`, which also runs a closed loop, ADR 0250) runs generated
  programs, one shape per rule, and tree.oro's `run`. Every value it defines, and every cell of every
  buffer, must lie in its fact.

Each rule has a planted fault that one of the two checks catches.

### 7.2 The decision (`ir/decide.go`)

Item 2 of the step from IR_A to IR_P is made by this domain. The counted operations are `add`, `sub`,
`mul` and `neg` in the language, proven inside the signed word W, and `u64+ − ·`, proven inside U. A
promoted host operation is not counted, and neither is a value only an `assume` reads. Each counted
operation is `exact` if proven. Otherwise the program is refused, or, under `-checked`, the operation is
`trap` where its primitive declares a checked form.

The report also says:
- whether an unproven operation is bounded, only not by W, so the answer is to declare the range;
- whether one lies in U, so the answer is the unsigned word, and the pipeline selects words and decides
  again.

A refusal names each unproven operation by its source application (`Stmt.Src`, provenance kept in
memory, spelled with the binders' names) and its interval, in program order. The decision runs on the
term as written, and the step to IR_P reuses its facts unless a restriction was written since.

The same facts discharge obligations. A contract's range mark (ADR 0028) is transparent to lowering,
which records the values its argument became; the obligation is decided on their join by the sets of
`emit.DecideRange`. An end left unproven goes to the refinement route as a residual `where`. An
allocation's size (`build`, `tabulate`) must lie in [0, max-len_T], the lengths the target holds, and
is refused otherwise, whatever the build mode.

**The unsigned word** (`SelectWords`, ADR 0033): on a target realizing U, each integer value's
representation is ρ of its fact, S preferred, or a declaration's. + − · compute in their result's
realization by the homomorphism; / % and the orders in one holding both operands; every other
crossing is an obligation. The function is then decided again. W5 treats S and U as different
representations. **On ι's image** (`SelectWordsOnImage`, ADR 0126), after each round of the
target's realizations, every value keeps the realization its type already is, and only a flow into
a declared position of the other one is converted: a substituted term's host call, such as
`region`'s HeapAlloc, whose SIZE_T is U on LLP64. Choosing again from the facts would re-derive
what the first selection fixed, on facts the decision recomputed less tightly (the factorial
loop's digits were refused so).

**The rung above the word** (`SelectBig`, ADR 0034), on a target holding it in the host's bignum, runs
before the unsigned word. B, the values held exactly, is the least set closed under two rules.
- **Supply.** A parameter declared above the word, a `big` result, and a language + − · / with an
  operand in B. A remainder with its divisor in B. A join with an incoming value in B. A closed
  constant term outside S.
- **Demand.** These positions demand an exact value: a result declared above the word, a `big`
  argument, an ascription above the word, the incoming values of a join in B, the operands of an
  operation in B, and both operands of a comparison with one in B. A demanded value is in B iff its
  fact is not inside S; otherwise it is widened by `big-of` where it is used.

The rewrite follows. An operation in B becomes `big+ − · / %`, wrapped in `big-fit` or
`big-fit-signed` when the program declares a finite set (ADR 0029). A remainder of a value in B by a
word is `big%-small`, a word. A comparison with an operand in B becomes `big< … big=`, and its
π-parameters are dropped, since it is no longer an IR comparison. A value of B at a position declared
in the word is refused. Ascriptions are then erased, and the function is decided again, where nothing
held exactly is counted. W5 treats a word and `big` as different representations.

On a target whose bignum is written into (`big+!`, Go's), a loop parameter that is **owned** may be
the destination of an arithmetic call reaching a continue, when the call reads it and nothing that
may hold its object is read after the call in the iteration. Owned means every value bound to the
parameter is either a fresh allocation read once, allocated in this iteration if on a continue, or
another owned parameter's object, with no object bound twice. A printer may move a pure call reading
a bignum only across no effect (§9.4).

**A text that grows** ([ADR 0295](../decisions/0295-a-text-that-grows-is-written-in-place.md), `ir/growtext.go`), after the types are final, where the target states `text-grow`, `concat!` and `text-grown` with
text(text-grow()) = "" and text(concat!(b, x)) = text(b) ++ x (on Go a `[]byte` appended to; where a text is a table of the target's, a text, `text-grown` the identity, chosen before texts are tables and kept where no proof is lost by it). A loop's parameter q of `string` is held as such a b where, along every path of the body, each read of a
version of q is of the one current there, and is one of: the left of a `concat`, whose result is then the current one; the one place of an `if` or a loop within that hands it on at each of its exits;
q's own place in a `continue`; a `break`, where `text-grown` reads the text. At least one path to a `continue` extends it. Where the target states `concat-char!` too, text(concat-char!(b, c)) = text(b) ++ string-of(c), and a character made only to be added is written so, the call that made its text gone with its one reader. Its versions have B's type, and each `concat` is a `concat!`, of each part of a
text made only to be added. A printer gives all of them one variable, since a φ of one variable is that variable. `concat!` is an effect on b, so nothing is moved across it.

**A text that is its table's memory** (`ir/sharetext.go`), after it, where the target states `text-shared` : Array(0..255) → Σ\* (Go does): `utf8-decode t`, and `ascii t 0 n` where n is len(t), are `text-shared t`, the copy not made, where t is the program's own: a table written out, a rule's, a buffer that every
way begins at a `new` of the function and nothing names after, closed there by a `freeze`, so that W7 refuses a use after it; or the answer of a host's function that says its memory is new, `ensure r ↦ _`. A table is written into by no operation and given to no function that may write into it
(ADR 0191), and a text is written into by none, so one memory serves both. A part of a table is copied: a text of a few letters would keep all of it.

**The fixed-limb rung** (`SelectRung`, `LowerLimbs`, ADR 0035), where the target holds a value above
the word as n limbs in base 2²⁴. `SelectBig` writes the host's shape with no `big-fit` and no
destinations. Then each operation is replaced by an **instance** of the limb library
(`emit/bignum.oro`), inlined:
- The library is checked once per (n, lim) as a theory: types, linearity, and every index and divisor
  obligation, under the precondition k ≠ 0 of short division and remainder, which at a use is the
  program's own division obligation.
- Inlining binds the instance's parameters to the arguments. A body ending in a yield hands over its
  values by renaming; one ending in a branch becomes an `if` with the branch's arms.
- A product or quotient by a widened word in [0, 2²⁸) is one pass (`mul-small`, `div-small`), and a
  widening nothing else reads is dropped.
- `big-of v` requires v ≥ 0, since limbs hold a magnitude, and is refused otherwise.
- A quotient or remainder by a bignum has no instance. It takes the host's bignum where the target has
  one, and is refused by name where it has none.

The function is then decided again, which decides each instance's word arithmetic under the site's
facts. Every value held exactly is then a limb table, `array int`.

Two more readings of the same facts follow the decision:
- **an export's postcondition** (`CheckEnsures`). Its constant bounds denote a set S, and the join R of
  the function's yields must satisfy R ⊆ S. A postcondition outside that fragment is refused;
- **the shift selection** (`SelectShifts`). For a dividend in [0, 2ʷ) within the word,
  x div 2ᵏ = x >> k and x rem 2ᵏ = x & (2ᵏ − 1), where w is the target's shift width. The rewrite leaves
  every fact valid.

### 7.3 Termination (`ir/sct.go`)

Size-change termination over integer measures (Lee, Jones and Ben-Amram 2001), with the floor the
integers lack supplied by the interval domain.
- **The graphs.** For each back edge some execution takes, a graph over the loop's parameters. An arc
  i → j is strict when μⱼ after < μᵢ before, and weak when ≤, where μ = σ·p with σ = +1 for a parameter
  that never rises and −1 for one that never falls.
- **One label, one quantity.** Each arc is read from the step aⱼ − pᵢ at that continue: the symbolic
  step against base pᵢ, met with the difference of the two facts, under that continue's parameter
  facts. So every step law is also a descent law: `x ± e`, an inner loop's monotone result, a reset
  below the guard, and division's two laws.
- **Division's laws.** For x ≥ 1 and b ≥ 2, ⌊x/b⌋ − x ∈ [−x.hi, −1]. For x ≥ 0 and y ≥ 1,
  (x mod y) − y ∈ [−y.hi, −1]. They apply through `u64/`, `u64%`, the shift, and conversions of values
  in S ∩ U.
- **The theorem.** If every idempotent graph of the closure under composition has a strict arc j → j
  whose measure is bounded at the loop head, the loop terminates. By Ramsey's theorem an infinite run
  factors into segments with one idempotent graph, along which μⱼ falls without bound.

- **Where it fails, the prover is asked** (`ir/ends.go`, [ADR 0329](../decisions/0329-a-loops-end-is-a-claim.md)):
  of each number p and each continue, p′ < p and p′ ≤ p, and 0 ≤ p at the head, with the claims known
  at their points. The answers make a lexicographic order: a number that falls on some continues and
  rises on none of those left takes the ones it falls on away, and where none is left the loop ends.
  A number that rises and has an upper end is asked the same turned round. At most 64 questions a loop,
  their answers stored, and no invariant is searched for one. A definition's loops are asked where its
  claim is proven, and its copies take the answer (`eval/endsof.go`).

A loop whose continues are all dead, or which is never entered, halts vacuously. Termination is
reported, not required.

---

## 8. Lowering: residual → IR

### 8.1 The translation

L is defined on the residual's normal forms (research Theorem A). It carries an environment from the
residual's de Bruijn binders to values, and it **never rebuilds a term**: a λ's body is read through
its binder's frame, and `openFresh` is not called.

| residual | IR |
|---|---|
| a literal k | `(const k)` |
| a bound variable | the value its binder is mapped to |
| a free name bound to a constant graph | `(global g)` |
| `(let e (fn (x) b))`, `((fn (x̄) b) ē)` | lower e (or ē), map x to its value, lower b |
| `(p ā)`, p an integer operator or comparison of the target | `(ARITH MODE …)` or `(CMP …)`: the classification happens once, here. **Division and remainder are ℤ's only where the target says so**: its declaration fixes integer operands (Go's `/`), or it is named integer division (`idiv`, `irem`). JavaScript's `/` is division in the reals (7/2 is 3.5) and stays a `call` (`ir.IntegerDivision`). A primitive declared over `any` is a `call` until typing shows its operands are integers, then it is promoted |
| `(p ā)`, p another primitive | `(call p …)`, one result |
| `((p ā) (fn (x̄) b))`, p with several results (ADR 0027) | `(call p …)` with \|x̄\| results, then b |
| `(t i)`, or a primitive declared `index` on a language table | `(index t i)` |
| `((m k) (fn (#t #p) b))` | `(read m k)`, then b |
| `(P (fn (x̄) b))`, P a producer of \|x̄\| values (a join point, ADR 0031) | lower P to its values and map x̄ to them. No projection and no copy: this is L5 read left to right |
| `(tuple ā)` in tail position | `yield` or `break` with ā |
| `(if c a b)` in value position | `(if c R_a R_b)` |
| `(if c a b)` in tail position | `(branch c R_a R_b)`, with π-parameters (§6) |
| `(loop (fn (x̄) body) z̄)` | `(loop z̄ R)`: `again` becomes `continue`, and a leaf becomes `break` |
| `(build n (fn (b) body))`, `build-map` | `(build n R)`, `(build-map n R)` |
| `(alloc (table n (fn (i) e)))` | `(tabulate n R)` |
| `(alloc t)`, t not a rule | `(tabulate (len t) R)` with R = i ↦ `(index t i)`: the table of t's contents now. For an immutable t this equals t (L12), and a printer drops the copy where t's type is not a buffer. For a buffer it is the meaning: today's backends emit the identity there, and a later store shows through (irstep1-2026-09-25) |
| `(array ā)`, a map literal | `(array …)`, `(map …)` |
| `(len t)`, and a primitive the target classifies as a length (`go.len`) | `(len t)` |
| `(keys m)`, `(set b i x)`, `(insert m k x)` | the operation of the same name |
| `(the τ e)` | `(the τ e)` |
| a contract mark (ADR 0028) | `(require c)` |
| an export's `where` | `(do (assume c))` at the function's entry: at an export the precondition is assumed, because its callers are outside the program (ADR 0028). A conjunct naming a parameter a representation pass moved above the word (`big`, `u64`) is not lowered, since the source's term would no longer mean what it says, and the rest are (ADR 0147: `x ∈ Int` is a big integer at the entry, and `len(t) <= 10^9` beside it still holds); dropping an assumption is always sound |

**Anything else is a compile error that names the term.** The IR has no opaque operation. P1's
prototype counted opaque terms and found none on four programs, and the specification makes zero the
rule. CLAUDE.md's lesson "a shape a pass does not know is a shape it does not check" becomes a
property of one function.

### 8.2 One walker

The residual's control has four forms that every walker of a clause chain had to know: `again`, `if`,
`let`, and a host call's continuation (ADR 0027). A walker that missed one was unsound, and two did
(prodresult-2026-09-25). In the IR, `let` and a continuation are sequencing, and the other two are
terminators. **A consumer walks regions and meets four terminators, all listed in §1.3.** A Go
`switch` over them with no default fails to cover when a fifth is added.

### 8.3 L is faithful

**Theorem C.** For every residual t accepted by L, ⟦L(t)⟧ = ⟦t⟧, where the right side is the residual's
semantics (state.md, effects.md) read in §5's monad.

*Proof.* Structural induction on t, over the rows of §8.1.
- **Renaming rows** (a variable, `let`, a β-redex, a join point, a continuation) change only names.
  The semantics is invariant under α, and a join point is L5.
- **Operation rows** map a residual form to the IR operation whose §5 meaning is that form's, by
  definition.
- **Branch rows** are the coproduct in both readings (L2).
- **The loop row.** Both sides are the least fixpoint of the same functional. By the induction
  hypothesis the body lowers faithfully, so their approximants agree at every k, and so do their
  suprema.
- **A π** is the identity (L9).
∎

L is also checked by translation validation (research §10): the differential suite runs every case on
four targets against hand-computed answers.

---

## 9. Printing

### 9.1 What a printer is, and what it may assume

A printer for T is a **model of Σ in T's source language** (research Theorem B). It is faithful when
each operation it prints computes §5's meaning. Faithfulness of a whole program then follows by
structural induction.

A printer reads IR_P and may assume:
- W1–W10;
- every index is in range (§5.3);
- every arithmetic operation is exact or explicitly traps (§4.4);
- every type is final.

**It spells types and never recomputes a fact.** Its input is the IR_P file and T's declarations
(`repr`, the forms of `call`s), and nothing else, so a third party can write one (ADR 0006), in the language, and a target's file names it (ADR 0315). After the program such a one is given the forms of the `call`s:

```lisp
(hosts
  (glsl.fmul "%0 * %1")
  (glsl.sin "sin(%0)"))
```

one line for each operation of the target that the program calls, by its name in the `call`; `%0` is the first operand. Where a value of the program is in a set of the target's own, that set's spelling follows, one line each:

```lisp
(types
  (glsl.Picture "sampler2D"))
```

### 9.2 Structure per host

| IR | Go | JavaScript | Java | x86 |
|---|---|---|---|---|
| `loop` | `for { … }` | `for (;;) { … }` | `for (;;) { … }` | a label and a back jump |
| `continue v̄` | parallel copy, `continue` | parallel copy, `continue` | parallel copy, `continue` | parallel copy, jump to the head |
| `break v̄` | copy to the results, `break` | the same, or `return` (§9.4) | the same | copy, jump to the exit |
| `branch` / `if` | `if … { } else { }` | the same | the same | a compare and a jump |
| `yield v̄` | assignment to the owner's results, then fall through; `return` at a function's body | the same | the same | the same |

No row needs a label, because exits are single-level (§1.3).

### 9.3 Out of SSA

`continue`'s arguments are a **parallel copy** into the loop's parameters, and so are `break`'s and
`yield`'s into the results.
- **Go** has a parallel assignment.
- **JavaScript, Java and x86** do not: the comma operator is not one, which the term backend was once
  caught by. They sequentialise it with `plan.Moves`, Rideau, Serpette and Leroy's algorithm ("Tilting
  at windmills with Coq", JAR 2008, CompCert's): emit a move whose destination no remaining source
  reads, and when every remaining destination is read, save one into a temporary and rename it. That
  is one temporary per cycle.
- **A source may be an expression, not only a name**, when a printer inlines (§9.4). So the
  dependency is on its **read set**, the identifiers it mentions, and a renaming replaces a whole
  identifier. With name-equality instead, `a ← (a+1), c ← (a+1)` assigned a first and gave c the new
  value; the exhaustive test over three variables finds that planted fault.
- A copy of a value onto its own parameter is omitted.

### 9.4 The measured decisions, as rules on the IR

These are **requirements** (research §7). Each one is either a rewrite justified by a law of §1.4 or
a printing policy that preserves meaning trivially. Each is kept because it was measured against
hand-written code, and a change to it is re-measured.

| rule | statement on the IR | law, and side condition | evidence |
|---|---|---|---|
| **soleExit** (coalescing) | a loop result that every `break` passes as the same parameter p *is* p. Print no temporary | by §5.3, r = p on every exit | 20,480 B/op against 0 on Go (escape analysis) |
| **PostVars** | a parameter that every `continue` passes as p + k, for one literal k and a value only those jumps read, is updated in Go's post clause | the body is rewritten and f† is kept (L4) | 1.4× on the sieve (loopshape-2026-08-25) |
| **a jump after a join** | a region ending in an `if` of two results or more, scalar arithmetic that reads none of them and cannot trap, and a jump: the arithmetic first, and the jump at each arm's end (`ir/sink.go`), on IR_P, so it decides nothing | L2, the commuting conversion at a continuation that is a jump; the arithmetic is central (§1.1) | `ledger` 1,810 lines of Go and 1,560 (joins-2026-11-30) |
| **bounds-check re-slicing** | before a loop guarded by p against `len X`, a table Y read in the loop only at p's π is replaced in the loop by `restrict Y (len X)`, which Go prints `Y[:n]` | L13, **with `restrict`'s obligation `len X ≤ len Y` discharged at the loop's entry**. Today by an `assume` of the same term (refinements.md §3a's second route: dot's `where len p = len q`); no assumption, no rewrite (`ir/restrict.go`, `TestRestrictNeedsItsPremise`) | 1.96× on compute-bound loops (bce-2026-08-15) |
| **rows** (Go) | a loop that counts j from 0 by 1, is left only where j reaches n and does nothing that may end the program, and whose every turn reads or stores `t[b + j]`, b and n no constants, reads and stores along that row through `row`, which is `t[b : b+n]` where n > 0 and empty where not | each place was proven where its turn comes, and the turns are 0 … n − 1, so b ≥ 0 and b + n ≤ len t. One memory, so a store through either is read by the other. What an arm alone reads, or a loop that may be left early, proves nothing of the last place | `ways` ([rowread](../../gauntlet/results/rowread-2026-12-31.md)) |
| **connectives** | `(if c true E)` prints as `c \|\| E` and `(if c E false)` as `c && E`, when E's region is an expression tree: pure, every value read once, no loop. The same holds for a `branch` **terminator** whose arms each yield one boolean, the shape case-of-case leaves at a tail (`plan.BranchConnective`), and `(if c false true)` is `!c` where a printer implements `Negator` | L10, and L6 lets a pure E run under the short circuit; negation is the coproduct's swap | irp2 §3: equal to today's backend, and ±5% for the alternative |
| **JavaScript tail return** | a `break` from a loop whose results the function yields directly prints as `return` | L2: the join's continuation is the function's return | 1.31× on V8 (native-js-2026-08-20) |
| **Java index narrowing** | a value whose range is inside Java's `int` is printed as `int`, and so an index takes no cast | ρ is a choice among the representations containing the type (§4.2). The range is the value's interval fixpoint, written into IR_P. A per-variable guess taken one inductive step failed here: the term backend answered 705032704 for 5·10⁹ (`narrow-from-wide`, irstep3java-2026-09-25) | 1.04–1.45× (native-java-2026-08-25) |
| **several results** | a function's results print as an object on JavaScript, natively on Go and as a record on Java | products (§1.1) | multiresult-2026-08-22 |
| **buffer reuse** | a `build` in a loop body whose buffer is dead at the `continue` alternates with a spare allocated once | W7: the old buffer has no later read or consumer | 2.5–2.7× (native-gauntlet-2026-08-20) |
| **element width** | a table's element type is its class's join (Theorem D) | §4.3 | elemwidth-2026-08-27; a soundness question on x86 (wintables-2026-08-25) |
| **β-inlining (JavaScript only)** | a value read once, in the region that defines it, is written at its use instead of bound to a `const`. **Not on Java**: inlining booleans measured ±10% in opposite directions on two programs, under the noise floor (irstep3java-2026-09-25 §3) | L1 (β for `let`) and L6. The value is pure and total, and is not moved into a nested region (a loop would repeat it). A read of a **buffer** is inlined only when no effect lies between it and its use, so no store can come between, and so is a pure read of a **bignum** on a target that writes into one (ADR 0034) | with conditional expressions (next row), recovered the JSON tokeniser from 1.21× to 1.01× of the term backend (irstep3-2026-09-25) |
| **conditional expressions (JavaScript)** | an `if`, or a branch terminator, whose arms are expression trees prints `c ? a : b` | the coproduct as a value (L2). Go has none (`Speller.Cond` answers ""), which keeps Go byte-identical | the same measurement |
| **packed JavaScript arrays** | `build` of a numeric table prints `new Array(n).fill(0)` or a typed array | zero fill is `build`'s meaning (§5.3) | a sparse array is a dictionary on V8 |

**Why bounds-check re-slicing has a side condition.** Today's Go backend applies the rule without one,
and the rule is unsound. The witness (found while writing this section, 2026-09-25):

```lisp
(sig count-zeros ((a (array int)) (b (array int))) int
  (where (and (go.< (len a) 65536) (go.>= (len b) 10))))
(def count-zeros (a b)
  (loop ((i 0))
    (go.>= i (len a))            i
    (go.>= i 10)                 i
    (go.!= (b i) 0)              i
    else                         (again (go.+ i 1))))
```

Every read of `b` is proven, by `i < 10` together with `len b ≥ 10`. `gen` emits `s2 := b[:len(a)]`,
which on `len a = 20`, `len b = 10` panics with "slice bounds out of range [:20] with capacity 10",
where the answer is 10. The rule assumed `len b ≥ len a`, and nothing proves that. The comment in
`emitNarrow`, that moving a panic earlier is invisible, holds only when the original program itself
reads out of range, and this one never does. On the IR the rule's premise is an obligation like any
other, discharged at the loop's entry or the rule does not fire. In dot and centroid it is discharged
by the `where` `len p = len q`.

### 9.5 A printer is a function of the IR

A printer's output depends only on the IR_P file and the target's declarations. It iterates nothing
in an order the host randomises (CLAUDE.md, "the emitter must be a function of its input"). Its test is
the same: print twice and compare.

### 9.6 The x86 printer: a value's place is a colour of an interval graph

**Retired 2026-11-03 with MASM** (ADR 0080 item 5): `ir/x86` is deleted, and this section is the
record of what it was. On LLVM a value's place is an `alloca` that mem2reg makes a register or a φ
(llvm.md §7), and the allocation is LLVM's.

x86 is the one host with no variables, so its printer decides where each value lives: a callee-saved
register (rbx, rsi, rdi, r12–r15; xmm6–xmm13 for `f64`), an immediate, or a frame slot. The other
hosts' compilers make that decision themselves. Here the IR makes it, and the decision is a theorem,
not a heuristic.

**Program points.** Number the function in pre-order. Each statement s gets a point. One with
sub-regions (`if`, `loop`, `build`) owns an interval [start s, end s] around its sub-regions' points,
and so does a `branch` terminator. A region's parameters are defined at its entry. An `if`'s or a
`loop`'s results are defined at `end s`.

**Live sets.** The live set of a value v is the set of points on the paths from its definition to
its reads, a union of ranges. For a read at q:
- in v's own region, [def v, q];
- into a statement or branch t that does not contain the definition, `start t` together with the
  path through the one sub-region the read is in, not through its siblings;
- **except a loop**, which is covered whole, since its back edge returns to every point.

A loop parameter is defined at the body's entry and is live to its last read. A `continue` writes
it: the parallel move of §9.3, which under Rule R also reads the spare and its parameter. Aliases
(L9: a π, a store's value, a statement call's first argument, a build's frozen buffer) share one
place, and a class's live set is the union of its members'. Merging them keeps the program strict
SSA: a π is its source, and a store's value is its linear buffer.

**The printer's own reads count.** An instruction the printer adds reads what it reads. The length
header written after the allocator returns reads the size where the buffer is defined, and the swap
at a `continue` reads the parameter. Both were missing at first, and each gave a wrong answer
(`map-len`, and `big-limbs`): a register the numbering believed dead was reused.

**Theorem (optimal colouring).** Two values interfere when their live sets meet. Colouring in order
of definition, which in structured SSA is dominance order, each value taking a register no
interfering value holds, uses exactly ω registers, the most values live at one point. Nothing uses
fewer. For strict SSA the interference graph is chordal, and definition order reversed is a perfect
elimination order (Hack, Grund and Goos 2006; Bouchez, Darte and Rastello 2007). Without the holes,
every live set would be an interval, which is linear scan's model (Poletto and Sarkar 1999).
Measured, the holes matter: an interval model kept the sieve's counter live through the sibling arm
of its guard, which blocked the in-place `add` on the back edge.

**Early clobber.** A template writes `%r` before it reads its operands (windows-target.md §2). So a
result interferes with every operand: the result's live set begins at the statement's point, where
each operand is read. There is one exception, the textual proof emit/asm.go already states. A
template that begins `mov %r, %1` and names `%1` nowhere else may put its result in `%1`'s register
when the two live sets meet only at that point: its first instruction is then a no-op, and no path
reads the clobbered value. That is how `i + 1` on a back edge prints as `add rdi, 1`.

**Spilling.** When ω exceeds the 7 general registers, a value goes to a frame slot for its whole
life (spill everywhere). Either the value being coloured takes a slot, or the values blocking one
register do, whichever weighs less. A value's weight is Σ 8^depth over its uses and its definition,
where depth is loop nesting. A slot operand is loaded into r10 or r11 for the one instruction that
reads it, which is the term backend's convention. A template operand beyond those two **borrows** a
value register, one holding none of the instruction's operands and not its destination. The register
is saved to a frame slot and restored after the template. It is callee-saved, so a call in the
template preserves it, and a slot rather than a push keeps rsp's alignment for any callee.

**Jumping code.** A boolean is not materialised when it is read once, as the condition of the
`branch` or `if` that immediately follows its definition, and it is either:
- a comparison with a `(jump cc)` form, which prints as the flag-setting instruction and `jcc`;
- a pure `if` whose arms yield booleans, which prints as jumps to the two continuations
  (Aho, Sethi and Ullman §8.4; booleans.md §2.7).

Adjacency keeps the emission order the program's, so the lemma needs no change.

**Ordered back edges** (windows-target.md §5 item 3). A `continue` is a parallel assignment
pⱼ ← eⱼ(p), and x86's destructive `add` computes pⱼ ⊕ k in place only if nothing reads pⱼ afterwards.
So before numbering, an in-place candidate v = pⱼ ⊕ k whose value is the continue's argument j moves
after the last statement that reads pⱼ, when none of those reads v. That is L6: pure arithmetic reads
no memory, so it commutes with every statement it passes, stores included. `(again (+ i 1) (+ acc i))`
prints `add rdi, rsi` / `add rsi, 1`.

**Jump threading.** A jump to a label whose first instruction is `jmp X` goes to X, and code after an
unconditional `jmp` up to the next label something jumps to is reached by no path and is dropped.
Both keep every path. Jumping code makes such trampolines by construction: an arm that yields a
constant is one `jmp`. With threading, both failures of `and` in a guard leave for one label
(booleans.md §2.7). A template's own labels are opaque and left alone (`ir/x86/thread.go`).

---

## 10. The file format

### 10.1 Text

The format is the s-expression text of §2.1, in the language's lexical syntax (§2.1). There is one
**canonical printing**:
- values numbered in definition order;
- one `val` per line;
- regions indented;
- globals and functions sorted by name.

The canonical printing is what a test compares. `cmd/check` holds no baseline of the text itself:
the emission baseline is the text's, through §10.4's law. A binary form is not specified (§12).

### 10.2 The header

- **`(stage A)` or `(stage P)`** says which stage the file is (§0, §7). A printer reads only P.
- **`(ir VERSION …)`.** VERSION is an integer. It changes only when **the meaning of an existing
  operation or the syntax changes**. Adding an operation does not change it, because covering (next)
  handles additions.
- **`(target T)`** names the target the program was lowered for.
- **`(ops …)`** lists every operation the program uses. A printer declares the operations it prints,
  and a program is printable by it iff its `ops` are a subset: ADR 0002's covering, applied to the
  IR's own operations as it already is to primitives. A new operation costs an old printer only the
  programs that use it, and it says so by name.

### 10.3 An example

`examples/native/dot.oro`, lowered for Go, in IR_P, as `gen -ir` writes it (2026-11-01). Lowering
writes the same text in IR_A, except for the ranges, which are `int` there and the analyses' here, and
the `restrict`, which the rewrite of §9.4 adds. The export's `where` is assumed at entry (ADR 0028).
The length `len %0` is measured once, before the loop, where the program's `vlen(v)` is bound (ADR
0071), and the guard compares the index with it. Each arm renames the index (`%13`, `%16`), the
length (`%14`, `%17`), and the table the length measures (`%15`, `%18`): a guard on a value defined
as `len x` is a guard on x's length, as one on `(len x)` written in place is. The program's
`round(F64) { … }` made the step round(F64, s + round(F64, a[i] · b[i])), and each rounding is the
call of Go's declaration that realizes it, `go.fmul` and `go.fadd` (numbers.md §6.2).

```lisp
(ir 1
  (target go)
  (stage P)
  (ops const add eq ge call index len loop restrict assume yield break continue branch)
  (func native-dot (params (%0 (array f64)) (%1 (array f64))) (results f64)
    (region
      (val (%2 (int 0 9223372036854775807)) (len %0))
      (val (%3 (int 0 9223372036854775807)) (len %1))
      (val (%4 bool) (eq %2 %3))
      (do (assume %4))
      (val (%5 (int 0 9223372036854775807)) (len %0))
      (val (%6 f64) (const 0.0))
      (val (%7 (int 0 0)) (const 0))
      (val (%8 (array f64)) (restrict %1 %5))
      (val (%9 f64)
        (loop ends (init %6 %7)
          (region
            (params (%10 f64) (%11 (int 0 9223372036854775807)))
            (val (%12 bool) (ge %11 %5))
            (branch %12
              (region
                (pi %13 (int 0 9223372036854775807) (%11 ge %5))
                (pi %14 (int 0 9223372036854775807) (%5 le %11))
                (pi %15 (array f64) ((len %0) le %11))
                (break %10))
              (region
                (pi %16 (int 0 9223372036854775806) (%11 lt %5))
                (pi %17 (int 1 9223372036854775807) (%5 gt %11))
                (pi %18 (array f64) ((len %0) gt %11))
                (val (%19 f64) (index %18 %16))
                (val (%20 f64) (index %8 %16))
                (val (%21 f64) (call go.fmul %19 %20))
                (val (%22 f64) (call go.fadd %10 %21))
                (val (%23 (int 1 1)) (const 1))
                (val (%24 (int 1 9223372036854775807)) (add exact %16 %23))
                (continue %22 %24))))))
      (yield %9))))
```

What a Go printer does with it (irp2):
- `%9` is the loop's result, returned by soleExit;
- `%24`, the index plus one, goes to the post clause by PostVars;
- `go.fmul` prints `float64(x * y)`, whose conversion stops Go fusing the product into the sum;
- `%1` is re-sliced to `len %0`, `%8`, because `len %0 = len %1` is the `where`'s, discharged at the
  loop's entry, and the bound is the length the guard measured before the loop.

The result is the loop `gen` emits today, one statement per value, at the same speed (irp2 §2:
0.99× of `gen`).

**A primitive the loader made is named by a string.** A fallible declaration becomes a raw call,
`#raw:go/os:Open`, and a niche's test, `#niche:error` (errors.md §4.2). A `#` keeps a program from
writing either, and the reader reads no `#` in a name, so the text writes `(call "#raw:go/os:Open" …)`
and the reader accepts a string where the name goes.

### 10.4 Who reads the file, and who may write it

Let p be the canonical printer and r the reader, with r ∘ p = id, and e_T a printer. **The text is the
printer's whole input** when e_T factors through p: e_T = e_T ∘ r ∘ p, that is, ker p ⊆ ker e_T. Two
programs with one text print to one file.

- **The published file is IR_P**, what `gen -ir` and `build -ir` write: the program the printer read.
  The decided IR_A before it is not a printer's input, because the step to IR_P is an analysis (§7):
  `Finalize` reruns the interval domain and rewrites by L13.
- **The printer's input is the pair**: the file, and T's declarations (`Prims`, the type spellings of
  `repr`, `ReprBytes`, the allocation and length names). Those are the backend's own data (ADR 0006).
  A program whose own directory declares a primitive (a `provides` fragment) needs that fragment too.
  Carrying it in the file is the next step, not built: no swept program has one.
- **An emitted file is a function of the text**, and the text is a set of functions sorted by name, so
  `gen` prints them in that order. x86 numbers its labels and literals across the file.
- **Others may read it**: a printer outside the repository, a diff, a reviewer.
- **Nobody else writes it yet** (ADR 0038). A P file's claims are its modes, its final ranges and
  every index in range. §9.1 lets every printer trust them, and W1–W10 check none. A written file is
  admissible only at stage A, through the decision, and only once the IR proves every obligation a
  printer assumes. Index obligations are proven on terms today, by the refinement layer, so an A
  file's unbounded index would be printed.

---

## 11. What checks this specification

| property | check |
|---|---|
| L is total on the corpus | `cmd/check`'s `ir` step: every program the sweep emits is lowered and verified |
| W1–W10 | a verifier (`ir/verify.go`), run after lowering and after every IR pass, with a planted-fault test per rule (`ir/ir_test.go`) |
| the printing is canonical | `cmd/check`'s `ir` step: print ∘ read ∘ print = print on every program |
| every printer factors through the text (§10.4) | `cmd/check`'s `ir` step: printing what the reader makes of the IR_P file, with T's declarations and nothing else, writes the emitted file byte for byte, on every program; three planted faults fail it (irtext-2026-10-04) |
| Theorem C (L faithful) | the differential suite, on all four targets |
| a printer is faithful | the differential suite and the gauntlet against hand-written code |
| an analysis is sound | one planted-fault row per (domain, operation of Σ), and the programs meant to be refused |
| a loop rule is sound | executions of generated programs, one shape per rule, contained in the facts (§7.1) |
| proof counts never fall | `cmd/check`'s pinned counts, per domain as it is ported |
| §9.4's rules keep their evidence | the gauntlet, re-timed when a rule's statement changes |
| a printer is a function | print twice and compare |

---

## 12. Not specified here

- **A binary form.** Text is enough until a measurement says otherwise.
- **A file written outside the compiler** (§10.4, ADR 0038). No tool takes one as input until the IR
  proves index obligations.
- **Facts in the format.** The file carries types, which are the decisions, and not the facts that
  justified them. A printer needs a representation, not its reason (ADR 0032, "Why not"). An analysis
  consumer that wants facts recomputes them from IR_A, which is cheap (irp3).
- **Which optimisations** (research §8). Each is a rewrite by a law of §1.4, and none is built
  without a measurement after the host's own passes.
- **One analysis engine, or domains in a fixed order with reduction** (research §5). This
  specification fixes what a domain is a model *of*, and leaves the engine open.
- **The retired portable layer's kinds** (`loop`, `loop2`, `build` as a vector constructor). They
  stay on the old path with the old benchmarks and never reach L.
- **What stays on terms**: `FlattenProducts`, which rewrites a residual's products before lowering.
  Every representation choice and every analysis is on the IR (§7).

## References

The research document's list, and in addition:
- Wadler, P. "Linear types can change the world!". *Programming Concepts and Methods*, 1990. Linearity
  carrying the order of effects on a buffer as data dependence (W7).
