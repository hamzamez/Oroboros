# The evaluator

Status: **specified 2026-12-01** ([ADR 0203](../decisions/0203-staging-is-evaluation.md), 0204 to 0207; derived and measured in
[rewrite-research.md](../rewrite-research.md)). Being built beside the old compiler; §9 says what is.

What a program **means to the compiler**: a homomorphism ⟦·⟧ out of the trees (abstract.md, ADR 0050) into values and code. It replaces reduction
(core-0.md's β), the state translation (local.md §2.1's S), the currying of records and products, and lowering (ir.md §8). It states no equation between
programs, so none of it has a side condition.

---

## 1. Domains

```
Val ∋ V ::= c                          a constant: an integer of any size, a rational, a string, a truth value
          | v                          an unknown: a value of the IR
          | ⊥                          nothing: a slot no constructor selects
          | (V₁, …, Vₙ)                a product, n ≥ 0, n ≠ 1
          | {l₁ : V₁, …}               a record, labels in canonical order (data.md §2.5)
          | [n : f] | [V₁, …]          a table by a rule or by its graph, static
          | ⟨s, V₁ … Vₖ⟩               a table the program has: an element's shape s, and a column, a v, for each of its atoms
          | λ(ρ, x̄. e) | p             a closure, a primitive
          | ℓ.π                        a place: a location and a path of labels
          | S                          a set (typevalues.md)
σ : Loc → Val                          the store
κ                                      the code so far: a tree of IR regions, the innermost open
```

⟦e⟧ ρ : State(σ, κ) Val, with one more outcome: the region may be **closed**, by a crash, and then what follows emits nothing and its value is ⊥.

A variant's value is the product of its tag and its slots (ADR 0042), so it needs no form of its own. A tag remembers its set (ADR 0196).

**atoms(V)** are the leaves of a product, a record and a table's columns, in order; **shape(V)** is V with its leaves forgotten; **V[ā]** puts others in
their places. These three are the whole of *flattening*: a loop's variables, a join's φs, a function's parameters and results, an entry point's, a table's
columns are the atoms of a value.

**reify(V)** is a value where the dynamic level needs one: a constant's statement, v itself, ⊥'s zero of its slot, a literal table's, a closed static
value's constant data. A closure, a place, a set and a rule have none: that is the language's two levels (closures-direction.md), and the only refusal here.

## 2. The join

`V₁ ⊔ … ⊔ Vₙ`, the value that is Vₖ when the k-th of n edges was taken:

```
⊥ ⊔ V                              = V                (each atom a φ with ⊥'s zero on that edge)
(V̄) ⊔ (W̄)                          = (V̄ ⊔ W̄)          and so at a record and at a table's columns
c ⊔ c                              = c
v ⊔ v                              = v                where v is made before the edges part
λ(ρ, b) ⊔ λ(ρ, b)                  = itself;  a place, a primitive, a set the same
a ⊔ b, atoms otherwise              = φ(a, b)
```

and refused where the shapes differ (a function chosen at run time is a finite sum, ADR 0203's "Why not", and not offered). σ joins location by location,
over the locations in scope before the edges part. The join is associative, commutative and idempotent up to the names of its φs.

## 3. Clauses

```
⟦x⟧ ρ                 = read(ρ x)                           read(ℓ.π) = σ(ℓ).π, read(V) = V
⟦fn(x̄) e⟧ ρ           = λ(ρ, x̄. e)
⟦f(ē)⟧ ρ              = apply(⟦f⟧, ⟦e₁⟧, …, ⟦eₙ⟧), in that order; an argument at a moded parameter is its place
⟦x = e; b⟧ ρ          = V ← ⟦e⟧ρ; ⟦b⟧ρ[x ↦ V]                a pattern takes V's components
⟦e; b⟧                = ⟦e⟧; ⟦b⟧
⟦if c a b⟧            = the arm, where ⟦c⟧ is a constant; else branch(⟦c⟧, ⟦a⟧, ⟦b⟧)
⟦var x := e; b⟧ ρ     = V ← ⟦e⟧; ℓ fresh; σ(ℓ) := V; ⟦b⟧ρ[x ↦ ℓ]
⟦x.π := e⟧            = V ← ⟦e⟧; σ(ℓ) := σ(ℓ)[π ↦ V];  ()     the value first, the place after it
⟦p̄ := ē⟧              = every index and value, in order, then every write (Dijkstra 1975)
⟦b[i] := e⟧           = i, V ← …; σ(ℓ) := store(σ(ℓ), i, V);  ()
⟦array { e : k ∈ … }⟧ = [n : λ]
⟦loop x̄ = z̄ { … }⟧    = §4
⟦x ∈ S = e⟧, a header = §5
```

- **apply** of a closure is its body under its environment; of a product, the argument applied to its components; of a rule, a graph or a table, a read; of
  a primitive, §6.
- **branch(c, A, B)** runs A and B each in a fresh region from the same σ, and joins (§2) the values and the stores of those that are not closed. Each
  region begins with what c says: a π of each atom c compares (ir.md §6).
- **store** into columns is a statement a column, and a buffer's columns are decided by the first value stored, whatever that store is in: a buffer's shape
  is a variable the store binds, and `new` (§7) is one statement per atom of it.
- **What runs is emitted, in order.** An unread pure statement is removed from the IR afterwards, if it owes nothing.

**A tail** (abstract.md §2.5) is evaluated by the same clauses into a region of a loop, where it ends in a back edge or an exit instead of a value. `again` is
the first, every tail that has none is the second. A choice in a tail is a branch whose two regions are tails, and nothing is joined but at the loop.

## 4. The loop

The state is X = (x̄, σ over the locations in scope), s₀ at entry. Find the least X ⊒ s₀, by rounds: evaluate the body at X; each back edge brings Y;
X := X ▽ Y, where an atom of X that Y changes becomes **a variable of the loop**, ⊥ where Y has a value takes that value's shape, and a shape that differs is
refused. A round's code is thrown away if X changed. Then the loop is the IR's, its variables X's, its back edges' arguments Y's, its exits joined by §2.

Each round turns an atom of X into a variable or a ⊥ into a shape, each once, so it ends; an inner loop begins at the X its last evaluation found, which
is below its least fixed point now since the outer X only rises, so a nest of d loops stages its innermost body d + 1 times and not 2ᵈ
([warmloop](../../gauntlet/results/warmloop-2026-12-30.md)). An atom begun as a variable that no back edge changes says it was not below, and the loop is found from s₀. What no
back edge changes is not a variable: conditional constant propagation (Wegman and Zadeck 1991) is this.

**A loop whose state stays static is run** (ADR 0217). Where s₀ and every location in scope are static, the body is evaluated at s₀, and where the round
makes no statement (a claim decided true is none), takes one edge and leaves the state static, at the state it reaches, again: the loop's value is the
value of the exit its run reaches, Fᵏ(s₀) for the round F. The run is the proof that the loop ends from s₀; a run that does not reach an exit within
the fuel (4,096 rounds, the compile's budget, no product or power past 2¹⁸ bits, which is the program's to make), or a round that does otherwise, and the loop is found by the rounds above. Its invariant is decided at
each state the run reaches, and a round refused is the loop's to decide as code; under `-checked` every loop is code, its trap the run's.
**In a claim** a loop is its rounds where each round's state is known, whatever its guards are: each inside the one before, as a choice, 64 at most.
Nothing is printed of a claim, so the code keeps its loop.

## 5. Claims

A claim is a **statement**: `require φ at L`, the program's obligation, and `assume φ`. φ is a formula over values (ADR 0145), its quantified variables its
own. 𝒪 is these clauses:

```
⟦x ∈ S = e⟧              V ← ⟦e⟧;  require V ∈ S
⟦f(ē)⟧, f with a header    require Vᵢ ∈ Sᵢ for every i, whatever Sᵢ is;  require φ(V̄);  W ← body;  assume W ∈ R, ψ(V̄, W)
t[i], a / b, a host's      require their `where`
the definition itself      its body at unknowns of its sets, once: require W ∈ R, ψ
loop … invariant I         require I(s₀);  assume I(X) at the head;  require I(Y) at each back edge
assert φ                   require φ;  assume φ
```

V ∈ S on a product, a record and a sum is the conjunction of its components' (a sum's under its tag); on a table, ∀ over its indices; on an arrow, the arrow's
own (ADR 0178). A `require` is removed by its proof and by nothing else: not by being unread, and not by what it is in being specialized. **A line owes what it
says, where it says it** (ADR 0204).

ε erases both statements; the one bridge is ρ (ADR 0049).

**Every claim written is asked** (ADR 0294 step 3; `core/claimno.go`, `eval/ledger.go`). The syntax numbers the claims of a definition: a parameter's set and the `where`, a result's set
and the `ensure`, a `receive`'s, those of a λ's header, a set or a condition on a name bound in a body, an `assert`, an `invariant`, an `out S`. A host operation's claims are numbered where it
is called. Each number has an end when the compile does: proven, asked at run time (`-checked`), believed on the host's word (an entry point's parameter, a host's `ensure`), or not reached,
because the arm is not taken or nothing calls its definition; a refusal ends the compile. A claim of a set has an end for each part of the set, its kind and its range apart. **An end is written
by what decides, and never by what meant to ask**, and code staged and thrown away takes its ends with it. A number with no end is a fault of the compiler, `internal: a claim was asked of
nobody`, and names the claim and its line. A notation's block is run while compiling and its code dropped, so the run decides each claim it meets, at its own values (`ir/askrun.go`), and what it
cannot decide is refused.

## 6. A host's call

A declaration is a morphism of the host's category, its header the caller's view. apply of a primitive **reifies** each argument by its set's representation
at the boundary (ADR 0190: a segment, a section of an Option, a string's bytes, a record's layout, a list), emits the call in order, and **reflects** the
result: a product's components, a niche's retraction, an `_Out_` read, a lent place's new value written to σ. A callback argument is a closure, evaluated into
the call's region with the claim's unknowns (ADR 0143, 0171), or into a function of the program's where the host keeps it (0133).

## 7. Places

A place is a value of the compiler, as a closure is: named, captured, passed, returned by a definition to the scope it came from. Three rules (ADR 0205):

- **P1** a place does not leave its scope: not in its block's value, a table, or what a host keeps. **A function that reaches it takes it along** (ADR 0307): where a block answers functions, the places their text names, themselves or
  by a function they call, are the enclosing block's from there, `{ c = { var n := 0; R }; rest }` being `{ var n := 0; c = R; rest }`. A buffer whose place goes on is not frozen at the block's end. A function that leaves a loop by its one exit has what it
  names of the loop given on beside it, as the loop's value is.
- **P2** two places lent to one call do not overlap: not the same path, nor one a prefix of the other, nor two segments of one buffer unless proven disjoint.
- **P3** a buffer's version is not read once it is written over (ir.md W7), and the message names the write.

A buffer is `new n`, then `set`, then `freeze`, statements; it is no region. A host's call that writes a buffer in place leaves its storage and makes
its contents another's: the version after it is `the #after b`, the same storage to every pass and another table to the claims, which read contents
(rewrite12-2026-12-02: one name for both was a false fact). A place a host keeps the address of, a struct's or a kept function's, outlives its scope,
so by P1 it is of the entry point's own block outside every loop and every definition: the whole run's.

## 8. The decision, the representations

⟦·⟧ ends at **IR_ℤ**: integers in ℤ, claims as statements. The decision reads it and nothing else; ρ and ι make IR_P of it (ir.md §7).

## 9. Built

Steps 1 and 2 of rewrite-research §6, beside the old compiler (rewrite12-2026-12-02): `eval/` is ⟦·⟧ to IR_A for every construct and host form but
those its result lists; the claims are statements, decided on the IR after the representations of numbers (`ir/prove.go` and its files). Not yet:
the variadic cell list, a callback writing two buffers, a listener JavaScript keeps, windows32 and windows-v3, sets as data, resolution with lines,
and steps 3 to 5. Step 3 is begun (shapes-2026-12-02): a definition's body at a call is a block between two marks, every pass reading it as inlined, and after
IR_P the program's blocks are calls of functions by anti-unification (`ir/outline.go`), on LLVM.
