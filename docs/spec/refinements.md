# Refinements

**Record**: the refinement layer, deleted with the old compiler, 2026-12-06 ([ADR 0203](../decisions/0203-staging-is-evaluation.md)); a claim is now a statement decided on the IR ([claims.md](claims.md), [eval.md](eval.md) §5, [ADR 0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)). Its text and its notation are what they were when it was written.

Written before the code, per [state.md §6](state.md). Layer 1's second half; the first half is
[types.md](types.md).

> **Status, 2026-08-15. Built.** `emit/linear.go` and `emit/refine.go`. `aindex` carries its
> bounds refinement on Go, and every obligation in every example is discharged.
>
> **It found a real latent bug in two of our own gauntlet programs on the day it was written.**
> `dot` and `centroid` each index *two* arrays with one loop bounded by the *first* — nothing
> related the lengths, so `(aindex q i)` was genuinely unproven. Both now declare
> `(where (int.eq (alen p) (alen q)))`, which is the precondition moving to the caller exactly as
> [types-sketch §2](../types-sketch.md) described.
>
> Two things the implementation taught. An **equality must be a substitution, not two
> inequalities** — that is what lets a fact about `p` discharge an obligation about `q`. And
> entailment needed **sums of two facts**: `i < alen p` plus `alen p ≤ alen q` gives `i < alen q`,
> a shape one fact can never reach and every two-array loop produces.

---

## 1. What this is for

Two holes in the specification are **shaped exactly like a refinement**, and both currently say
*stay inside, nothing checks it*:

| | the obligation | what happens outside it |
|---|---|---|
| [primitives.md §2](primitives.md) | `0 ≤ i < alen v` for `aindex` | Go panics, Java throws, **JS silently returns `undefined`** |
| [arithmetic.md §4](arithmetic.md) | `-(2⁵³−1) ≤ n ≤ 2⁵³−1` | Go and the JVM wrap, **JS silently rounds** |

The first is the one to close. It is the only place in the language where a *Tier 1* primitive is
Tier 1 only conditionally, and the condition is unchecked.

**This is a correctness deliverable, not a speed one.** The bounds-check *performance* win was
already collected as an emitter pattern with no types at all
([bce-2026-08-15](../../gauntlet/results/bce-2026-08-15.md)), and types-direction §2.2 was explicit
that the type system must not be justified by cases the emitter can already see.

## 2. Syntax

A `where` clause on a `sig` or a `prim`, holding an ordinary **boolean term** over the parameter
names:

```lisp
(sig dot ((a vec-f64) (b vec-f64)) f64
  (where (int.eq (alen a) (alen b))))

(prim aindex ((v vec-f64) (i int)) f64 expr "%s[%s]" pure index
  (where (logic.and (int.le 0 i) (int.lt i (alen v)))))
```

On a `prim`, `where` is a **trailing attribute** beside `pure` and `import`, because that is where
the grammar already puts them ([target-files.md §1](target-files.md)). On a `sig` it follows the
result type. The named argument form `((v vec-f64) (i int))` is now accepted by `prim` as well as
`sig`, so the two have not diverged.

There is **no predicate syntax**. A refinement is a term of type `bool` — the predicate language
is a *fragment of the term language*, which is why parameters were named in
[types.md §7](types.md) before anything read them.

## 3. Classify, do not restrict

> **Any boolean term may appear in a `where`. A term inside the decided fragment is *proven*. A
> term outside it is an *opaque atom* — propagated and matched by name, never decided.**

Consequences, all of them wanted:

- Nothing is rejected for being too expressive **as a declaration**: any boolean term may be
  written in a `where`.
- It **degrades gracefully**, and the fragment can grow later without any program changing.

### 3a. An obligation is discharged, or the program is refused

*Amended 2026-09-25 ([noprop-2026-09-25](../../gauntlet/results/noprop-2026-09-25.md)).* This section
said an undecided obligation "can only be discharged by an assumption that matches it, **or by a
runtime check at a boundary**", and the compiler read that as licence to emit the program with a note:
*propagated, not proven*. No runtime check was ever emitted. An obligation is the **domain condition**
of an application: `0 ≤ i < len t` for `(t i)` (tables.md §6), a primitive's `where` for a call.
Outside its domain an application has no value, and each host then does something different:

| out of domain | Go | Java | JavaScript | x86-64 |
|---|---|---|---|---|
| `(t i)` | panics | throws | **`undefined`**, silently | **reads past the table** |

Measured on the witness below: an `int` function returned `undefined` on JavaScript.

A program denotes only if every application in it is defined. So an obligation is **discharged**, by
exactly one of these, or the program is **refused**, naming the obligation and what was known:

1. **a proof in the fragment** (§4), including a proof by cases (joinConditional) and a content fact
   about a table (array-facts.md);
2. **an assumption that is the same term**: an opaque atom matched by name, the one thing an atom
   outside the fragment can be matched against. A comparison is the same term when it is the same
   **relation** on operands printed alike: `u64<` is `<` realised in U, emitted only where both
   operands lie in U (ADR 0026), so a guard in one spelling discharges a `where` in the other;
3. **evaluation**, when the obligation is **closed**: a comparison between two literals. `(!= 3.0 0)`
   is true, and comparing two literals is exact on every host, so it is decided at compile time
   without folding any arithmetic (ADR 0009). **A host declaration's `where` is evaluated too**
   (`core.Evaluate`, variadic-2026-10-08): the goal with its arguments substituted is reduced by the
   reducer's own folding, `len` of a table written as its graph and the language's integer operators
   inside the word, before the fragment is asked. A definition's `where` already had this through
   reduction; a host's went to the fragment alone, so `strings.NewReplacer`'s even count,
   `(= (% (len oldnew) 2) 0)`, was refused on a six-element literal. A goal that does not reduce to a
   literal goes to routes 1 and 2 unchanged: evaluation decides only what it evaluates.

There is no fourth route. "Propagated" survives in one sense only, the one §6b already has: an
**exported** definition's own `where` is *assumed* inside it and is its caller's to discharge. The
caller is outside the program, and the obligation is stated in its interface, not dropped.

**An obligation the program writes is decided whether or not its value is read.** The obligations
of P are P's, so dropping a value never drops what it owes:
- an unread binding keeps its claims, moved onto the scope's body (claims-2026-11-16);
- an unread call keeps its contract, its parameter ranges and its `where`, the call reduced for
  them where it names one (`Env.callsContract`);
- a top-level constant's claim is decided at its definition, a definition of no parameters, as a
  declared result is (ADR 0072), read or not (`ir.DecideConstantClaims`;
  [deadclaims-2026-11-18](../../gauntlet/results/deadclaims-2026-11-18.md)).

A claim whose set is no range (`s ∈ String = n`) makes no mark, so an unread one is still decided
by nothing: owed.

**`-checked` clears an index by running its claim** ([ADR 0232](../decisions/0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md)):
`0 <= i && i < len(t)` is computed before the read, on every target, and the program stops where it is false.

The witness, accepted before this amendment and refused now:

```lisp
(let b (local b (table 8 0) (loop ((b b) (i 0)) (>= i 8) b else (again (set b i (% (+ i n) 10)) (+ i 1))))
     t (local c (table 6 0) c)
  (t (b 3)))             ; b's cells reach 9, t has six
```

#**A closed formula by evaluation** (absent-2026-11-29, `core/evalformula.go`): a host's quantified `where` whose
quantifiers have closed ends is the finite conjunction of its instances, each evaluated over literal tables, over a
rule's (`alloc(array { e : k ∈ 0..n-1 })` let-bound) and over a host string's bytes. The first false instance is
the refusal's reason, in the declaration's own words.

## 3b. A disjunction in a goal (2026-09-30)

The fragment is conjunctions of linear inequalities (§4), and a disjunction reaches it only as a
**goal**, never as a fact the layer reasons from. `d ≠ 0` was the first, and it was proven by proving
one side. Scalar's precondition on `string-of` needed the general rule:
0 ≤ c ≤ 10FFFF and (c ≤ D7FF or c ≥ E000) (string-operations.md §7, gotarget-2026-09-30).

A goal built from linear atoms by ∧ and ∨ is decided by the right-hand rules of Gentzen's sequent
calculus (1935):

```
Γ ⊢ A ∧ B   iff  Γ ⊢ A  and  Γ ⊢ B
Γ ⊢ A ∨ B   if   Γ ⊢ A,  or  Γ ⊢ B,  or  A ∨ B ∈ Γ        (an assumption that is the same term)
```

It is **sound**, and **incomplete** in one named way: a disjunctive fact is never split. So a guard
`(if (or (<= c 55295) (>= c 57344)) (string-of c) …)` proves the call, because the guard is the same
term as the goal's disjunction, but Γ = {c ≤ 5 ∨ c ≥ 9} does not prove c ≠ 7. The rule applies only to
a goal containing a disjunction, so every other obligation is decided as before.

### 3c. A disequality beside an order is strict (2026-10-13)

A disequality is a disjunction too, a ≠ b ⟺ a < b ∨ a > b, and as a **fact** it stays an opaque atom
(§3b). But over ℤ, when the facts already refute one side, the other is a conjunct:

```
a ≤ b ∧ a ≠ b  ⟺  a < b  ⟺  a − b + 1 ≤ 0        and symmetrically for a ≥ b
```

So assuming a ≠ b (a guard's `(not (= a b))`, a `where (!= a b)`) also assumes the strict order when
the facts entail the weak one (`strictFromDisequality`). `k ≥ 0` and ¬(k = 0) give `k ≥ 1`, which
freq's `new?` needs to read the word before the k-th, and which Fourier–Motzkin over ℚ, reading no ≠,
could not derive ([claimsdemand-2026-10-13](../../gauntlet/results/claimsdemand-2026-10-13.md)). It
reads only the facts present when the disequality is assumed: an order assumed later strengthens
nothing, which can lose a proof and never makes a false one.

| rule | planted fault | caught by |
|---|---|---|
| the strict order is taken only beside the weak one | a < b from a ≠ b alone | `TestADisequalityBesideAnOrderIsStrict` (k ≠ 0 ⊬ k < 0, counterexample k = 1) |

## 4. The fragment

**Linear integer arithmetic over difference constraints**, which is what every bounds obligation
actually is.

A term is *linear* if it is built from integer literals, names, `int.add`, `int.sub`,
multiplication by a literal, and **opaque length terms** like `(alen v)`, which are treated as
variables. Comparisons `int.lt`, `int.le`, `int.gt`, `int.ge`, `int.eq` over linear terms are
atoms; `logic.and` joins them.

Everything else — `f64` comparison, `ascii?`, a call to a defined function — is an **opaque atom**,
matched by syntactic identity and nothing more. `num/f64.eq` is opaque *by necessity*: IEEE
equality is not reflexive, so it is not an equivalence relation and a solver must not treat it as
one ([arithmetic.md §6](arithmetic.md)).

### Entailment

Facts are normalised to `e ≤ 0` where `e` is a linear expression. An obligation is discharged if,
after substituting known equalities, it is **implied by a single fact**: same variable part, and a
constant offset in the right direction.

Deliberately **incomplete**. It is not Fourier–Motzkin and it is not an SMT solver. It is the
smallest thing that decides the obligations this language actually generates, and being incomplete
is safe: an undischarged obligation is *refused* (§3a), never assumed.

**The equalities are a solved form** (`facts.assumeEQ`, 2026-10-03). They are kept as a substitution
σ, x ↦ eₓ, with no eliminated variable on a right side: Gaussian elimination over the variables. An
equation s = t is **added**: L = σ(s − t) is redundant when it is 0, a contradiction when it is a
nonzero constant (the facts then entail everything, which is right for a path that cannot be taken),
and otherwise solved for a variable of coefficient ±1, so the solution is integral. An equation with
no unit coefficient is kept as two inequalities. Until then it was an assignment: `len a = len out`
and `len b = len out`, both keyed under `len out`, kept only the second, so `len b = len a` followed
from one orientation of a precondition and not from the other
([lengtheq-2026-10-03](../../gauntlet/results/lengtheq-2026-10-03.md)). A key names one variable
wherever the facts reach because a residual's binders are named apart (ADR 0036).

## 5. Where facts come from

| | fact |
|---|---|
| `(fold-range z n f)` binding `i` | `0 ≤ i` and `i < n` |
| `(make-vec n f)` binding `i` | `0 ≤ i` and `i < n` |
| a `let` binding `x` to a linear term `e` | `x = e` |
| the enclosing `sig`'s own `where` | assumed |
| the enclosing `sig`'s parameter `t ∈ Array(lo..hi)` | `∀ k ∈ 0..len(t) − 1 : lo <= t(k) <= hi`, a formula of the logic (ADR 0145), assumed as the `where` is (2026-11-25) |
| a `let` binding `t` to a literal table of integers | its entries' hull, the same formula with lo and hi their least and greatest (2026-11-25) |
| a `let` binding `t` to a host's application declared `(Array(lo..hi))` | the same formula, its declared set (ADR 0022), as an integer result's is (2026-11-25) |
| `alen`, `slen` | `0 ≤ alen v` |

That last one is free and worth having: a length is never negative on any target.

**A table's set is a formula** ([tableset-2026-11-25](../../gauntlet/results/tableset-2026-11-25.md)).
t ∈ Array(S) is the function t on [0, len t) with its image in S, so for S = lo..hi it is the
universal above, the array property fragment's (Bradley, Manna and Sipma 2006), instantiated at each
read the goal names. The IR's intervals read the same set off t's type, so the two routes decide on
one premise, as a host result's declared set is assumed of every application (`seedResultSets`).
A store `h[t[i]] := …` into a table of hi + 1 elements was refused here while `s + t[i]` was proven
there. A definition's set is assumed only at its own root, an entry point (its sets are its
caller's, ADR 0028) or a definition kept as a function (its calls decided on the IR, ir.md §2.5).
At a call the same formula is owed of the argument (ADR 0170), a where-mark decided first on the
IR by the argument's element intervals, then by this layer's logic.

**A header's set is a claim whatever it is of**
([ADR 0197](../decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md),
[setclaims](../../gauntlet/results/setclaims-2026-11-30.md)). A range that covers the word is owed at a
definition's call as any range; a target's manifest set is the range it names; a lent buffer owes the formula of its
elements at the call, and a map the formula of vals(m) = m ∘ keys(m), its values as a table. At the definition the
same formulas are decided of the result, of each component of it that is a table or a map, and of what is left in a
buffer lent, by the IR's element interval at each yield and then by the logic. `-checked` clears none of them. A host's
parameter in the whole word is not marked: its call is a sink of the word (ADR 0150).

### 5a. A name bound to a value is bounded by the value's tails (2026-10-01)

`(let x V …)` gives x what holds of **every tail** of V. The tails are the terms whose value V's can
be, through the four forms of a clause chain (ADR 0015, ADR 0027) and the loop they sit in:

```
tails(if c a b)             = tails(a) ∪ tails(b), under c and under ¬c
tails(let v (fn (y) b))     = tails(b)
tails((p a…) (fn (ys) b))   = tails(b)        a host call's continuation runs once, now
tails(loop (fn (vs) b) z…)  = tails(b) without `again`
tails(again …)              = ∅               a jump has no value
tails(t)                    = {t}             otherwise
```

**The rule.** Let ℓⱼ be V's tails, each linear, reached under path facts Pⱼ: the facts in scope and
the guards on the way. For an inequality φ, if Pⱼ ⊢ φ(ℓⱼ) for every j, then φ(x).

*Proof.* Exactly one tail is evaluated, on a path whose guards hold, and x is its value. A loop has a
value only at an exit, in some iteration, where the guards on that path hold of that iteration's
variables. The loop's variables are binders: the path assumes nothing of them but those guards, not
even their initial values, which hold on the first iteration only. (Partial correctness: a loop that
does not end has no value to be wrong about.) ∎

**A loop's tail that names one of the loop's variables is not used**, and the rule gives x nothing.
That tail's value is the variable's at the exit, and what bounds it is the loop's invariants, which
the loop-summary rule has and this walk has not. This is a limit, not a soundness condition: the
walk is sound on such a tail and proves almost nothing of it. It is also what keeps the rule off
every scanner loop a program binds, whose exit is its index: without it the rule cost 60 ms of a
450 ms compile (`examples/json/tree.oro`, paired against the commit before).

The φ tried are a finite template set: x compared with each side of each guard, with 0, and with
each tail itself, when the side names no binder of V. Over constant tails that last template is the
interval hull [min ℓⱼ, max ℓⱼ]. It is the join of template constraint domains (Sankaranarayanan,
Sipma & Manna, VMCAI 2005).

Until bufio-2026-10-01 the walk knew `if` and `let` only. `examples/lines/lines.oro` binds its exit
status to a conditional over a loop whose exits are 0 or 1, some under a host call's continuation,
and `os.Exit`'s 0 ≤ code ≤ 255 was refused.

| rule | planted fault | caught by |
|---|---|---|
| a continuation's tails are the call's | the continuation not walked | `TestAStatusIsBoundedByItsExits` |
| a loop variable's initial value is not assumed on a tail's path | it is assumed | `TestATailsPathDoesNotAssumeALoopVariablesStart`: with i = 0 on the path, a guard i ≥ m gives m ≤ 0, and an index of −m was accepted |

### 5b. A loop variable that threads a buffer has the buffer's length (2026-10-01)

**The law.** `set` preserves length, len (set c i x) = len c: it is `set`'s declared postcondition,
as passing a table on unchanged trivially is. For a loop variable v with initial value z,

```
every back edge passes, at v's position, a term of length len v
  ⟹  len v = len z   at every iteration
```

by induction on the iterations: v = z on entry, and each step keeps the length.

**What is tried, and what is kept** (`threadLengths`). Every variable whose initial value has a
length starts with the equation len v = len z. A call with a length contract has one (a `build` of
n, a `set` on something that has one); so does a plain name, the quantity len(z). A position some
back edge does not preserve is dropped and the rest are re-checked under what remains, until nothing
changes: the **greatest inductive subset** (Houdini; Flanagan & Leino, FME 2001). Each equation kept
is preserved by every back edge assuming only the kept ones, which is the induction step.

**Two lengths are equal when the facts at the loop's entry say so**, not only when they are spelled
alike. A merge sort swaps two buffers on its back edge; len a and len b are both the n of their
`build`. Every name a length mentions is bound outside the loop and immutable, so what the entry
facts prove of it holds at every iteration.

**The walk to a back edge carries the lengths of names bound on the way**: `(let w (set u i x) (again
w …))` passes w, which has u's length. A binder with no known length is bound to *unknown*, and a
name bound inside the value never falls back to its own length variable: that variable would outlive
its scope, and two sibling loops' variables may share a name.

Until bufio-2026-10-01 a plain name had no length here and the check was all or nothing. The rule
never fired on `(loop ((c c) …))`, the idiom it exists for, and the programs were accepted because the
loop variable was spelled like its buffer.

| rule | planted fault | caught by |
|---|---|---|
| the equation is verified at every back edge | the back edge not checked | `TestALoopVariableHasItsBuffersLength` |
| lengths are equal under the entry facts | any two lengths equal | the same test |

**The facts are keyed by name, so the residual's names must be apart.** A binder that reused an
enclosing binder's name entered a scope whose facts were about another variable
([state.md](state.md), the residual's naming invariant).

#### A length names no binder of its value (2026-10-14)

The length abstraction λ (`valueLength`) maps a value V to a linear form, and `(let x V …)` assumes
len x = λ(V) **in x's scope**, outside V. So λ(V) may name only what is in scope there. A count names
what it likes. A table filled with anything but the zero reads as a binding of its size, since the
size is used twice, as the length and as the fill loop's bound:

```
(table (+ n 1) 7)  ⟶  (let (+ n 1) (fn (#n) (build #n (fn (s) (loop … (set s1 #i 7) … s)))))
```

and `build`'s contract len = n gives #n, a binder of V. The rule:

```
λ(let e (fn (y) b))  =  λ(b)[y := ē]     ē: e with the binders of V above it replaced, when linear
λ(V)                 undefined           when a count names a binder of V with no such value
                                         (a loop's variable, a build's buffer, a λ's parameter)
```

*Proof.* β: y's value is e, a linear term is pure, and e is evaluated where y is bound, so a count
c[y] denotes the integer c[ē]. ē names no binder of V, so it denotes the same integer where x is
used, because the residual's names are apart along the scope chain (ADR 0036). ∎

The count was read as written until localtab-2026-10-14, which had two consequences:
- **a refusal**: nothing outside V constrains #n, so `(src n)` of a table of n + 1 sevens was refused,
  while the zero fill, whose reading has no binder (`(build (+ n 1) …)`), was proven;
- **a wrong proof**: the reader spells every fill's binder `#n`, and siblings keep a spelling (ADR
  0036 names apart only along the scope chain), so two filled tables' lengths were one variable. With
  src of n + 1 and dst of n + 5, `(if (< k (len dst)) (src k) 0)` was accepted, and on Go at n = 1,
  k = 5 it panicked: index out of range [5] with length 2.

| rule | planted fault | caught by |
|---|---|---|
| a count is closed over V's binders | read as written (`plantLenEscapeFault`): the sibling `#n`s are one length, and src[k] under k < len dst is accepted | `TestALengthNamesNoBinderOfItsValue` |

**A length is keyed by what it denotes** (2026-10-24, `lengthSubject`). The fragment's atom for a
length, len(t), was keyed by t's spelling, so two spellings of one quantity were two unknowns. Two laws
make the key canonical: `set` keeps length, len(set c i x) = len c, and a function commutes with a
conditional, len(if φ a b) = if φ len(a) len(b), which is len(a) when the two agree; a claim or a mark
is the identity on its value. So a guarded store before a read, `if t > 0 { b[0] := b[k] }`, whose
version `(if (> t 0) (set b 0 …) b)` is the read's buffer argument, has len(b) for the length the
read's law names (examples/os/wc.oro, wc-2026-10-24). A map's `insert` grows its map and is not one,
and arms of different lengths stay apart (`TestALengthIsKeyedByWhatItDenotes`).

### 5c. Translation invariants (2026-10-13)

A merge advances i or j and always k, and its reads need i + j − k = mid, an equality no template of
the form `x ≤ y` states. The candidates now include Karr's affine relations (Karr, *Affine
relationships among variables of a program*, Acta Informatica 6, 1976) in the case where every back
edge is a translation:

**Theorem (translations).** If every back edge e maps the variables of V by x̄ ↦ x̄ + δₑ, δₑ literals,
then for every c with c·δₑ = 0 on every edge, c·x̄ = c·z̄ at every iteration, z̄ the initial values.
*Proof.* Induction: c·(x̄ + δₑ) = c·x̄. ∎

The vectors c are a basis of the null space of the matrix whose rows are the δₑ, computed exactly over
ℚ and scaled to coprime integers (`translation.go`). A variable whose argument on some edge is not
itself plus a literal is outside V. The equalities are **candidates**, two inequalities each, and
Houdini checks them at entry and at every back edge like any other, so a vector the syntactic reading
got wrong costs a candidate and never a false fact.

| rule | planted fault | caught by |
|---|---|---|
| a translation candidate is assumed only if Houdini keeps it | the null space replaced by (1, 1, 1), which no merge preserves | `TestTranslationInvariants` (and the same test fails when the candidates bypass Houdini) |

### 5d. The first iteration peeled, and the guards it reads (2026-10-13)

freq's `dists` opens a group on its first word and counts into the last group on every repeat, so it
reads group d − 1 under d ≥ 1. That holds from the second iteration on; of every iteration only
k = 0 ∨ d ≥ 1 holds, a disjunction no convex template states. Four rules derive it
([claimsdemand-2026-10-13](../../gauntlet/results/claimsdemand-2026-10-13.md)):

1. **The first iteration peeled** (`peeled`). The iterations are the first, where each variable is its
   initial value, and the later ones, whose states are reached from the first iteration's back edges.
   The body is checked under each: the first with variable = initial value, the later ones under the
   invariants Houdini finds when entered from those back edges (each candidate checked at every one of
   them, then preserved as always). The two cover every iteration, so obligations proven in both hold.
   Loop peeling; the iteration space partitioned as trace partitioning partitions it (Mauborgne and
   Rival, *Trace partitioning in abstract interpretation based static analyzers*, ESOP 2005). It is tried
   only where the ordinary walk refuses, so a program that compiles without it pays nothing.
2. **A failed disjunction is a conjunction.** `or` is erased to `(if a true b)` (ADR 0017), and
   ¬(a ∨ b) = ¬a ∧ ¬b, each a guard of its own. A disjunction that holds, and a conjunction that fails,
   stay out of the fragment (§3b).
3. **A failed conjunction is a clause, resolved by a later guard.** ¬(a ∧ b) is ¬a ∨ ¬b; kept beside the
   facts, it gives ¬b where a later guard on the path establishes a (unit resolution, Davis and Putnam
   1960). `dists` exits on `(and new? (>= d nd))` and then takes `new?`, so d < nd there. The literals
   are matched by printed term, which on one path names one value (ADR 0036).
4. **A guard's sides through its connectives** are template terms: `(and new? (>= d nd))` offers d and
   nd to Houdini, which checks every candidate they make.

| rule | planted fault | caught by |
|---|---|---|
| the first iteration is checked | its check skipped: a loop reading t[−1] on its first iteration and t[0] after is accepted | `TestPeelingChecksTheFirstIteration` |
| ¬(a ∨ b) gives ¬a and ¬b | the rule removed: the `or` form of the peeled loop is refused | the same test |
| unit resolution needs the literal | resolving on any guard: `(if c (t j) 0)` after ¬(b ∧ j ≥ len t) is accepted | `TestAFailedConjunctionIsResolvedByALaterGuard` |

### 5e. Reads are atoms, and a record's components are related (2026-10-14)

freq reads a word's bytes at `beg + k` with k below the span's length, and a span is a pair (beg, end)
stored in a table the product pass flattens to stride 2. What bounds the offset is a relation between
the two components of one stored pair, beg ≤ end ≤ len src. One abstract cell per component (array
smashing, array-facts.md §5) holds each component's bound and no relation between them. Two rules
derive it ([claimsdemand-2026-10-13](../../gauntlet/results/claimsdemand-2026-10-13.md)).

**A table's read is an atom of the linear fragment** (`readVar`), named by the table and the linear
form of the index, so `(+ (* 2 u) 1)` and `(+ 1 (* 2 u))` are one atom and a guard on a read,
`k < sp[2u+1] − sp[2u]`, is a linear fact. Sound because a residual is first-order, so `(x i)` with x no
primitive is a read; a name denotes one value wherever the facts reach (ADR 0036); and a buffer's next
version is another name. The name a split gives a read (`provedBySplit`) is assumed equal to the atom,
and the join over a value's branches instantiates the content facts of the reads it meets, so a branch
those facts rule out (a span's negative length) is dead there. A linear goal still holding a read is
split, which is where its table's content facts are instantiated.

**A record fact** relates the components of one record of a table read at stride k:

```
(#rec k φ)  ≡  ∀j. 0 ≤ j < n → φ(t[k·j], …, t[k·j + k − 1], x̄)        len t = k·n
```

one universal at a plain index over the curried table Π_{j<n} Vᵏ (array-facts.md §5.3, currying), φ
linear over the components jointly and frame terms: inside Bradley, Manna and Sipma's array property
fragment (VMCAI 2006). F-D₁ as array-facts.md §3.1 defines it is the case where φ reads one component.

- **Established** (Theorem S over records, `recStore`): a run of k stores at k·j + 0 … k·j + k − 1, one
  record j, writes it whole, so φ holds of it iff φ holds of the k values stored, and every other
  record is the one below the run (McCarthy's axioms on the curried table). A store of one component c
  outside such a run keeps φ only if φ does not read component c. The zero fill satisfies φ iff φ(0̄).
  Houdini's candidates are an order between two components of each stride the loop stores at.
- **Used** (Theorem D over records, `recInstance`): at a proven read t[i] with i ≡ c (mod k), the read is
  component c of the record at i − c, and φ holds with the other components the reads t[i − c + j], each
  proven in range first, each with its own component facts.

| rule | planted fault | caught by |
|---|---|---|
| the record's values are checked at the store | not checked: pairs stored as (w + 1, w) give end − beg ≥ 0, and src[−1] is accepted | `TestRecordFacts` |
| a store of one component kills a φ that reads it | φ kept: component 0 set to 9 after (w, w + 1), and src[−8] is accepted | `TestRecordFacts` |
| a read is keyed by its index | keyed by the table alone: a guard on t[0] bounds the read of t[1] | `TestRecordFacts` |
| a sibling read is proven in range | not proven: t[2] of a table of 3 gets an instance naming t[3] | `TestARecordInstanceNeedsItsSiblingInRange` |

**Where each rule runs, by cost.** As first written these rules made freq's compile 2.7 times slower
and tree's 1.9 (a serial pair against the commit before), because each applied everywhere. Each now
runs where it can matter, which loses no proof the corpus asks for:
- the join instantiates reads only in a `let` whose name a guard below compares (a clamp's shape), and
  reads a side through its binder's equation only for a side that mentions a binder, which contributed
  no template before; both only on the walk that decides obligations, not in the probes Houdini runs
  once per round. A tail that is itself a read stays opaque to the join, as before;
- record candidates are offered only for a stride the loop body writes whole records at, the one store
  that can establish them, and only as ≤;
- §3c's strict order is not taken for a disequality on a read, directly or through a `let`'s name:
  every byte test of a parser is one, and §3c was measured, and kept, before reads were atoms.

freq loses `cl`, the clamp on a word's byte offset, at all three uses. `slen`, the span's length, keeps
its clamp: it sizes the report's allocation, which the IR's interval domain decides, and that domain
holds no record fact yet.

## 6. The diagnostic

An obligation that cannot be discharged is an **error**, naming the obligation and what was known:

```
smooth: (aindex a (int.add i 2)) requires i + 2 < alen a
  known: 0 <= i, i < alen a - 2
```

There is no softer case. A refinement *propagated* rather than proven used to be a note, and the
program was emitted (§3a). [bce-2026-08-15](../../gauntlet/results/bce-2026-08-15.md) had already
established that a transformation which silently does not fire is indistinguishable from one that
does, and a note beside an emitted program was exactly that silence.

## 6b. A `where` on a DEFINITION, and a declared parameter range

**[ADR 0028](../decisions/0028-a-definitions-contract-is-checked-at-its-calls.md): both are obligations
at every call the definition is inlined into.** This section recorded the opposite until
2026-09-24, and the argument it made is kept because half of it still holds.

**A primitive's `where` is discharged at every call site** (§5). A definition's has no call site left
by the time the residual reaches `Refine`, because reduction inlines every non-exported call. What
protects the program's **safety** is that the obligations *inside* the body land at the call site with
the caller's own values:

```lisp
(sig safe ((a (array f64)) (n int)) f64 (where (and (<= 0 n) (< n (len a)))))
(def safe (fn (a n) (a n)))
(def f (fn (a) (safe a (go.- 0 5))))
```

```
(a (go.- 0 5)) is an indexing, and (<= 0 (go.- 0 5)) does not follow
```

That half stands, and it is still how every obligation inside a body is checked. What it does not
protect is **meaning**: a body that is *total* and merely wrong outside its domain fires nothing.
`lib/win/fmt.oro`'s `print-int -13` printed a blank line, and `num/u128`'s `digits18` given a value
past 10¹⁸ printed the low 18 digits. A range on a parameter is a type (ADR 0003), and a type is
checked at application. So the declaration is now checked *as well as* the propagated obligations,
never instead of them.

### And on a host function, the same (2026-09-30)

A host declaration's parameter range is the same claim: `bits.Len32 ((x uint32))` says the host's
domain is [0, 2³² − 1]. Until [gotarget-2026-09-30](../../gauntlet/results/gotarget-2026-09-30.md) it
was read as a type and nothing more, and a template's conversion made the claim false without a
word: `(bits.Len32 x)` with `x : int` compiled to `bits.Len32(uint32(x))` and answered 32 for −1. So a
host function's ranged parameters are marked at every call, exactly as a definition's are
(`Target.Env`, `hostRequires`), and decided by the same route below. A range holding the whole signed
word is vacuous for an `int` and is not marked.

### How it is checked

- **A range** is marked on the argument when the call is reduced, as `(#req "def" "param" "type" a)`,
  whose value is `a`. The mark reaches wherever the argument does: each use of the parameter, or the
  binding when β binds the argument to a name. A parameter the body never uses carries no
  obligation.
- **A `where`** is marked on the call's result at β, `(#reqw "def" cond body)`, with the arguments as
  β passes them substituted into it. Each reduction rule that inspects a result's shape hoists the mark
  out first.
- The marks are decided immediately after reduction and erased before anything else runs
  (`emit.DischargeRequires`), in order:
  1. a literal, decided when it reduces;
  2. the interval analysis;
  3. this layer, with every fact in scope, including a pure call's `ensures`.

  An obligation none of them proves is refused, naming the call.
- **The obligations of a program are in its residual, and nowhere else**
  ([ADR 0037](../decisions/0037-a-programs-obligations-are-in-its-residual.md)). O(P, T), the domain
  conditions of P's applications on T, is a function of P and T:
  - `Target.Env` installs every contract, the host functions' and the program's, so reduction under
    a target marks every one. There is no environment without them;
  - a literal inside its range is the obligation discharged by evaluation, and leaves nothing. A
    literal outside it **stays as its mark**, and a `where` that reduced to false stays as
    `(#reqw "def" (#false clause) body)`: marks nothing proves, read from the term by whoever
    decides it;
  - **deciding is one procedure**, `ir.DecideMarks`, the three routes above. `ir.Entry` and each
    backend's `FromResidual` call it; the drivers call `emit.DischargeRequires` themselves, to report
    on the way, and then there is nothing left for it;
  - **a consumer that is transparent to a mark requires the marks decided.** `emit.Refine` refuses a
    residual that carries one, and `ir.ToP`, which all four printers come through, refuses a function
    lowered with one.

  Until hazard-2026-10-02 reduction marked only when a driver had installed the tables, and reported
  a failed literal to a callback only that driver held. `build`, `gen` and `intervals` did; any other
  path from a program to emitted text had no obligations.
- **Above the target's word a range denotes a set its enforcement can decide**
  ([ADR 0029](../decisions/0029-above-the-word-one-set-on-every-representation.md)): [0, 2ᵇ) when LO ≥ 0 and (−2ᵇ, 2ᵇ) when LO < 0, b the
  bit length of max(|LO|, |HI|): the least set containing the declaration that a sign and a bit
  length decide. A declared result above the word, carried as `(the T e)`, tells only that its value
  is in the ONE set the program enforces (the join of all its types' sets, since the bound is one per
  program), so it proves a parameter's range only when that range is at least as wide.

### One syntax, two meanings

| on | meaning |
|---|---|
| a `prim` | an obligation, discharged at every call site |
| a definition, called from inside the program | an obligation at every call it is inlined into |
| an **exported** definition, called from outside | a published contract, assumed: the caller is outside the program, exactly what SAL is for a C header. `Refine` assumes it so the body may rely on it |

**Not covered, and named** (ADR 0028): a definition passed as a value and applied later, which is not
a direct call by name. A range with an infinite endpoint keeps its finite side, `(int 0 +inf)` as
`0 <= n`, on the call's condition.

## 7. What this does not do

- **No solver for non-linear arithmetic.** Undecidable over the integers (Hilbert's tenth), and no
  obligation needs it.
- **No quantifiers.** `∀i. a[i] > 0` is a whole-array property; the fragment is per-index.
- **No proofs.** Layer 2 ([types-sketch §7](../types-sketch.md)).
- **No refinement inference.** A `where` is declared, never guessed. Liquid Types infers them by
  Horn-clause fixpoint; that is a larger machine and no program has asked.
- **No enforcement of a precondition that states MEANING.** §6b: a definition whose body is total
  and merely wrong outside its domain has nothing to catch. `win/fmt.print-int` was the instance
  (MASM's printer; `lib/win/print`, which replaced it, prints any word).
- **Not applied to the integer range yet.** §1's second hole needs `int` literals to carry ranges,
  which touches every arithmetic primitive. One hole at a time.
