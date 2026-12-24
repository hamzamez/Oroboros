# Types, layer 1

**Record**: the type checker, deleted with the old compiler, 2026-12-06 ([ADR 0203](../decisions/0203-staging-is-evaluation.md)); a value's sort is the evaluator's as it stages, and every flow the IR's verifier's ([ir.md](ir.md) W5). Its text and its notation are what they were when it was written.

Written before the code, per [state.md §6](state.md). The argument is in
[types-direction.md](../types-direction.md); the picture is in [types-sketch.md](../types-sketch.md).

> **Status, 2026-09-28. Built, and narrower than it was.** `emit/check.go` runs on every residual
> before lowering, in `cmd/build` and `cmd/gen` (the pipeline is `ir.Entry`). Since it was first
> written (2026-08-15), three things moved:
> - **An integer's sort is ℤ** ([ADR 0026](../decisions/0026-an-int-is-an-integer.md),
>   [ADR 0033](../decisions/0033-an-integers-representation-is-chosen-on-the-ir.md)). A range, the
>   unsigned word and a range above the word are one sort here. Which realization holds a value is
>   chosen on the IR by its fact, and checked there, by the verifier's rule W5.
> - **Refinements are built** ([refinements.md](refinements.md)): indices, divisors and every
>   declared precondition are obligations the refinement layer discharges or refuses.
> - **The structural forms are the language's**: `loop`/`again`, `if`, `let`, a host call's
>   continuation, a tuple from a loop or a scope, and an ascription. `fold-range`, `loop2` and
>   `make-vec`, which §4 once listed, belong to the retired portable layer; they remain on `blas` and
>   the book's `tutorial*` targets and are checked there.
> - **A table's constructor is typed** (2026-09-29, §3.1, [tabletype-2026-09-29](../../gauntlet/results/tabletype-2026-09-29.md)).
>   Until then every table and map form was *unknown*, which agrees with everything, so
>   `(array 1.0 2.0)` under a result declared `f64` compiled to a Go function returning `[]float64`.

---

## 1. The gap, measured

```lisp
(def main (fn () (io.print-line (f64.add "hello" 1.0))))
```

| | |
|---|---|
| reduction | happy — β and δ are untyped |
| Go | build fails, with the message pointing at *generated* code |
| Java | build fails |
| **JavaScript** | **builds and prints `hello1`** |

So the effective type safety of an Oroboros program depended on which target it was emitted for,
which is the opposite of what this project claims. That is the whole of the case for a checker of
our own, and it is a measurement rather than a principle. Today the program is rejected identically on
every target:

```
main: in argument 1 of io.print-line: in argument 1 of num/f64.add:
      a string literal is string, but f64 is required here
```

## 2. What is checked, and where

> **The residual, before lowering.**

Not the source. The residual is **monomorphic, first-order and closed**
([types-direction §3.3](../types-direction.md)) — reduction has specialised every generic definition,
and a closure may not survive staging — so checking it needs no type schemes and no generalisation.

**Not in a backend.** A target's declarations carry argument types even where its host has no type
layer (`targets/js/` declares them and never uses them), which is what lets one checker serve every
target, including the one that would otherwise catch nothing.

**Three other checks share the work, each with its own question:**

| | asks | where |
|---|---|---|
| this checker | does every host call and language operator get arguments of its declared types, and every form agree with itself? | `emit/check.go` |
| the refinement layer | is every index, divisor and declared precondition inside its domain? | `emit/refine.go`, [refinements.md](refinements.md) |
| linearity | is every buffer used once? | `emit/linear.go`, ADR 0018 |
| the IR | which representation holds each value, and does every value flow into a position of its own? | `ir/typing.go` (unification), `ir/verify.go` (W5), [ir.md §4](ir.md) |

## 3. The judgement

A type is one of the target's declared type names, a range `(int LO HI)`, or **unknown**.

```
type(integer literal)      = int
type(float literal)        = f64
type(boolean literal)      = bool
type(string literal)       = string
type(name)                 = whatever has been demanded of it, or unknown
type((p a…))               = p's declared result type
```

Checking is a walk. At every primitive application, each argument is **demanded** to have the
primitive's declared argument type, and the argument's type must **agree** with the demand:

| the argument's type | what happens |
|---|---|
| equal to the demand | fine |
| **unknown**, and the argument is a name | the name is **bound** to the demanded type — the inference half |
| unknown, otherwise | fine; nothing is learned |
| `any` on either side | fine: `any` demands nothing ([target-files.md §2](target-files.md)) |
| the same host type under two keys | fine: what they realize is what they mean (`Target.SameHostType`) |
| a subtype of the demand | fine, by a declared `axiom T ⊆ I` (`*os.File` where an `io.Reader` is wanted, [interfaces.md](../interfaces.md)) |
| **two integer types** | fine: the sort is ℤ (below) |
| a **different** concrete type | **error** |

A binder's type holds for its body only: a name's entry is restored when the binder's scope ends.

### The integer sort is ℤ

`int`, `(int 0 255)`, `(int 0 18446744073709551615)` and `(int 0 +inf)` are all types of integers,
and they agree with each other (ADR 0033). A declared range is a **claim about values**, and whether
a value satisfies it is not a question of sorts:
- that a value lies in a declared range is an obligation (ADR 0028), discharged on facts or refused;
- which realization holds it, the signed word S, the unsigned word U or exact precision, is ρ of its
  fact, chosen on the IR;
- a value held exactly that reaches a position declared in the word is refused there
  (`ir.SelectBig`), with the message this checker used to give: *"… is WIDER than the word of target
  …"*.

**One exception is a capability, not a representation.** ℤ, an unbounded range, on a target that
declares no bignum cannot be held at all. That disagreement stays here, and says so: *"… needs
arbitrary precision — … and the target declares none."*

### 3.1 The table type: introduction, elimination, store

Two type constructors join the scalars and the declared names: **Table(σ)**, spelled `array σ` or
`buffer σ`, and **Map(κ, σ)**, spelled `map κ σ`. A type former is its rules, and a table's are
three kinds (built 2026-09-29: [tabletype](../../gauntlet/results/tabletype-2026-09-29.md) the first,
[tableelim](../../gauntlet/results/tableelim-2026-09-29.md) the other two).

**The element may be open.** An element is a type, or one of two **open elements**, which are
unification variables, not wildcards:
- `?`, the unknown element: nothing is known yet;
- `?int`, the element **sort ℤ with its realization open**. Which realization holds an integer is
  the IR's choice (ADR 0033), so learning that a table holds integers fixes the sort and nothing
  more. `(set b 0 104)` must not make `b` a table of `int` that `hex.Encode`'s
  `(buffer (int 0 255))` then refuses.

A variable is **solved** by the first thing that fixes it: a store's value, or the demand on an
element that is read. A value of the integer sort solves `?` to `?int`, and any other type solves
it to that type. `?int` is not solved further. Solving is monotone: an element, once known, is only
checked against after that.

**The two constraints are bounds, not equations** (sumofsums-2026-10-06). A store of τ says τ ≤ σ, a
lower bound. A read whose value goes where ω is demanded says σ ≤ ω, an upper bound. A solution exists
when ⋁ stores ≤ ⋀ reads, and the principal one is the **least**, the join of what is stored. Solving at
a read takes an upper bound for the answer, so the order of the residual decided the type: `tally`'s
captures are `string`, read first by `strings.Compare`, whose parameter is `bytestring`. Two rules keep
the stores first where they can be:
- **a loop's exits are typed with its variables' solved types.** A clause chain lists its exits first,
  so a buffer filled in a loop was returned before its store solved it. When the loop's value still has
  an open element after one walk, the chain is walked again, with the solutions in scope;
- **the IR's unifier applies a call's parameter demands last**, after every defining constraint
  (constants, results, stores, a build's buffer). They fill only what is unknown, and a known type meets
  its demand at W5, by subsumption. **The function's declared result is a demand too**, on each yield,
  met with the parameters' (spec/ir.md §2.2, localtab-2026-10-14). A zero-filled element that nothing
  fixes is the integer, by defaulting (the same section).

Not built: a table whose first constraint is a read and second a store, on one name, is still solved by
the read. No program has that shape.

**Introduction.**

```
type((array e₁ … eₙ))       = array ⊔eᵢ      the join of the entries: their common type; ?int if
                                              all are integers; ? if they disagree or n = 0
type((table n (fn (i) e)))  = array type(e)   with i : int, joined the same way
type((alloc t))             = buffer ?
type(b) in (build n (fn (b) e))   = buffer ?  the scope's buffer, solved by its stores
type((build n (fn (b) e)))  = type(e), frozen: buffer σ becomes array σ (ADR 0031);
                              a table demand is checked on the frozen value, at the exit
type((map …)), type(m) in (build-map k (fn (m) e))  = map ? ?
type((keys m))              = array ?
```

When a table form is **demanded** at a table type, the demand is its type, and each element it
states (a graph's entries, a rule's body) is demanded at the element type. That is how
`(array 104 105 33)` meets `hex.Encode`'s `(array (int 0 255))`: each literal is an integer, and the
integer sort is ℤ.

**Elimination.** A table is a function on `[0, len)` (tables.md), and its eliminators are
application and its domain bound:

```
a : Table(σ),  i : int   ⊢   (a i) : σ        an open ? is solved by the read's demand;
                                              ?int reads as int, the sort
a : Table(σ)             ⊢   (len a) : int
```

This is what makes the type system close under its own reductions. `((table n f) i)` reduces to
`(f i)`, whose type is the rule's σ, so the application must have type σ too. That is subject
reduction (Wright and Felleisen, 1994), and without the elimination rule a read was *unknown*, which
agrees with every demand.

**Store.** `set : Table(σ) × int × σ → Table(σ)`: the index is demanded at `int` and the value at σ,
and the result is the buffer's type. When σ is open, the store's value solves it on the buffer's
root name (`(set (set b i x) j y)` writes to `b`), so a second store is checked against the first:
`(set (set b 0 1.5) 1 "x")` is refused. `insert` is typed the same way, and its map's elements are
not solved: a map's value type is not yet read anywhere a solution could be used.

**The relation**, for open elements and host aliases:

| | |
|---|---|
| a table whose element is open, against a table type or a host type that realizes one (`double-array`, which Java realizes as `double[]` = ρ(`array f64`)) | the elements agree: `?` with anything, `?int` with any integer element |
| a language table against a host type that realizes it | agrees, when ρ gives both the same host type |
| `map ? ?` against a map type | agrees |
| an open table against anything else concrete | **error**: *"… is a table, but f64 is required here"* |

Open elements do not tell a table from a buffer: which tables may be written is linearity's question
(ADR 0018, ADR 0020), not a type's. Two **known** language tables are compared as before, invariantly
and constructor by constructor, so a target that declares `[]byte` still refuses an `[]int` program.
That is why a scope's value is frozen as it leaves: `hex.Encode` gives back `buffer (int 0 255)`, and
the scope's value is the `array (int 0 255)` that `os.text-of` reads.

**Why this is sound and loses nothing.**
- *Sound.* Every term whose value is a table is introduced by one of the forms above or by a
  declaration, so its type is Table(σ). The relation never equates a table with a scalar, and every
  read and store is typed at σ.
- *Loses nothing.* An open element agrees with every element the old unknown agreed with, until a
  store or a read fixes it, and a program whose stores disagree was never correct. An integer never
  fixes a realization.
- *The IR is untouched.* Open elements never reach the IR, which types tables by unification
  (`ir/typing.go`). W5 reads this relation over the IR's types, which name every element or say
  `any`. The alias rule compares host types, which W5's last step already does. So the relation W5
  reads is unchanged on every input it sees.

**Not built.** A map's eliminator: a read gives `(option V)` (maps.md), and the checker does not type
options. And an element is not solved through a copy: `(let t b …)` gives `t` the type `b` had when
bound.

### 3.2 Subsumption at a join (2026-10-01)

A target declares a subsumption A ≤ B with `implements`: a value of type A may stand where a B is
wanted, and the coercion is the identity (ADR 0030's `string ≤ go.bytestring`; a concrete type below
its interface). At an argument the direction is plain: the value flows into the parameter.

A conditional is a **join point**: either branch's value flows into its result. So its type is
constrained from below by both, ty(a) ≤ ty(if) and ty(b) ≤ ty(if), and the least solution is the
join:

```
Γ ⊢ c : bool    Γ ⊢ a : A    Γ ⊢ b : B    A ≤ B    ρ(A) = ρ(B)
──────────────────────────────────────────────────────────────
Γ ⊢ (if c a b) : B
```

and the mirror with B ≤ A. So `(if (< (len fs) col) "" (fs i))`, a literal on one side and a host
string on the other, is a host string. It is not a `string`: the way back is a decode (ADR 0030),
and a signature declaring one is refused.

**Two of the host's own types join above both** (ADR 0266): with S the types that reach a value and D those its uses take, it is of a declared T with S ≤ T ≤ D,
any such T being right, since the coercion is the identity on the value; the largest is taken, and none is a refusal that names S and the use. So
`if zip { gzip.NewWriter(out) } else { hex.Dumper(out) }`, copied into and closed, is an `io.WriteCloser`. The entries of a table meet at its element so, which is one type
(`ir/hostjoin.go`, `joinHosts`).

For the language's types beside the host's, two side conditions, each a limit and stated as one:
- **A and B are comparable, strictly.** A least upper bound of two incomparable types need not exist
  or be unique (`*os.File` and `*strings.Builder` are both an `io.Writer` and an `io.StringWriter`),
  and choosing one would be inference the declared relation does not license. Two names of one host
  type subsume each other and are equal already.
- **ρ(A) = ρ(B): one host representation.** The IR types a join by the same rule (below), and its
  value is held in one host variable. With `string` and `go.bytestring`, both Go's `string`, nothing
  is converted.

The relation is `emit.Target.JoinSameRepr`, one definition. **The IR reads the same one**
(`ir/typing.go`, `joinFlows`): unification solves equations, and a join is an inequality, so after
unifying, each value that several values flow into (an `if`'s result, a loop's parameter and result,
a function's result) is raised to the join of its sources' types while one is strictly larger. Types
only move up a finite order, so it ends. A source keeps its own type.

**A table's element is such a value**: its entries flow into it, and what is stored, and a read is of it
([hostdouble](../../gauntlet/results/hostdouble-2026-12-24.md)). So `array { s, h }[i]` of a `String` and a `go.bytestring` is a
`go.bytestring`, as `if c { s } else { h }` is. A store makes another version of the table, whose element holds both; the one before
it, a caller's perhaps, keeps its own, and a wider table is refused where the caller's is wanted. A map's values are held to the same.

| rule | planted fault | caught by |
|---|---|---|
| the join is the larger | the smaller returned | `TestAConditionalJoinsAtTheLarger` |
| the IR raises a function's result | the first yield's type kept | the same test |
| a table's element holds its entries | its first entry's (`PlantElementFirst`) | `TestATablesElementHoldsItsEntries` |

### 3.3 The empty interface: a box every one-value type enters (2026-10-08)

**Our `any` is not a type and a host's `any` may be one.** The language's `any` is the absence of a
claim (target-files.md §2): consistent with every type in both directions, gradual typing's dynamic
type (Siek and Taha 2006). `(a any)` is filled in at each call by the argument's own type, so a
declaration over it is a template with a fixed number of holes. Go's `any` is the **empty
interface**: an existential ∃X. X (an interface is ∃X. X × Πᵢ(X → Tᵢ), target-files.md §2a, here
with no methods), a box holding a value and its type. A value of it has one type, so a table of them
is an ordinary table, and Go represents `...any` as exactly that, `[]any`.

**Every type is below it, vacuously.** T ≤ I iff methods(I) ⊆ methods(T), and methods(I) = ∅, so the
derivation target-files.md §2a declines for an interface in general (recursive method signatures,
coinduction) is trivial here: there is no signature to compare. A target says which type is its
empty interface, `(implements any go.Value)`, and the relation is then derived:

```
Γ ⊢ e : T    T is one host value
──────────────────────────────────      for I declared by (implements any I)
Γ ⊢ e : I
```

**One host value at one host type**, because a box holds a value and its type
(`Target.oneHostValue`): an integer (the word), a float, a boolean, a string, a host type, or a frozen
table whose set has one representation, `Array(String)`, `Array(F64)`. **Not a table of integers**
([ADR 0190](../decisions/0190-a-value-reaches-a-host-by-a-stated-representation.md) item 4): which of
Go's integer slices holds it is chosen (Theorem D′), and a box shows it, so one enters by the
declaration that names its type and fixes its class, `go.ints(t)`, `go.bytes(t)`, `go.runes(t)`,
`go.uint16s(t)`, `go.int_slices(t)`, each the identity on the table. An integer enters as the word,
and at another of Go's types by its conversion, `go.as_int32(n)`. A scope's value is frozen at its exit, so a box demand on a `build` is checked there, not on
the live buffer inside it (`tabletype.go`), as a table demand already was. **Not** a tuple or a sum, which are several values
at a boundary; **not** a live buffer, which a box would let the host alias while the program still
writes it (ADR 0018); **not** a function, which may not escape staging; **not** `any`, which is no
type. As for every interface, ⟦coerce⟧ is the identity in meaning and the host inserts the box: a
table written at the call is built at the declared element, `[]any{42, "x"}`. Go's own variadic call
builds the same table, and `-gcflags=-m` shows the two treated alike (variadic-2026-10-08): the
table does not escape, and each boxed value escapes in both.

**What a box shows.** A host that reads the type of what it is given, `%T`, `%x`, `json.Marshal`,
`binary.Write`, is given the one the program stated
([boxes](../../gauntlet/results/boxes-2026-11-30.md)); until 2026-11-30 a table of integers went in at
the width chosen for it, and `json.Marshal` of [97, 98, 99] could be `[97,98,99]` or `"YWJj"`.

It is not the language's: a target realizes a box where its host has one (Go's `any`, Java's
`Object`, any JavaScript value), and Windows, whose x86 has no box without one in the core, declares
none.

| rule | planted fault | caught by |
|---|---|---|
| a one-value type enters the box | `oneHostValue` false | `TestEveryOneValueTypeEntersTheEmptyInterface` |
| a tuple, a buffer and a table of tuples do not | `oneHostValue` true | the same test |
| only the declared box is the top | the rule for every interface | the same test |

## 4. The structural forms

Their types are the language's, not a target file's ([target-files.md §4](target-files.md)):

| | |
|---|---|
| **`loop`/`again`** | each variable takes its initial value's type (walked outside the loop's scope); each `again` argument agrees with the variable it feeds; each exit agrees with the loop's type. A clause body may sit under a `let` or a host call's continuation, and the chain is walked through both (ADR 0015, ADR 0027) |
| **`if`** — `(if c t e)` | `c : bool`; the branches agree. Two integer branches **join in ℤ**, and the wider types the conditional. Two branches comparable under a declared subsumption, of one representation, join at the larger (§3.2) |
| **`let`** | the binder takes the value's type, for the body |
| **a host call with several results** | its arguments are demanded as declared; the continuation's parameters take the declared results, and the term has its body's type |
| **a tuple from a loop or a scope** | each projection Pⱼ is walked, and its type is the j-th name's (ADR 0031, [tables.md §2.5](tables.md)) |
| **`(the T e)`** | e is checked against T, and the term has type T. It is how a declared result above the word survives inlining |
| **the language's integer operators** | `+ − · / %` take `(int, int)` and give `int`; the orders and `=` give `bool` |
| **tables and maps** | by §3.1: introduced with their constructor and an element that may be open, eliminated by application (at σ) and `len` (at `int`), stored into at σ, which solves an open element. A map's read is not typed. The IR types every element, by unification (`ir/typing.go`); their domains are the refinement layer's and their linearity is linear.go's |

## 5. What this deliberately does not do

- **Representation.** Which host type holds a value is the IR's, checked by W5 (§3).
- **Refinements.** Built, as their own layer ([refinements.md](refinements.md)).
- **Polymorphism.** The residual has none left; the *source* does, and checking source would need it.
- **A stuck application.** `((fn () "hamza"))`'s operator has no declared type to disagree with;
  lowering to the IR refuses it ([def.md §4](def.md)).

## 6. What must not happen

The checker must **reject no program that is currently correct.** Every example, every gauntlet
program, and every generated file must pass unchanged. If one does not, either the checker is wrong
or a target file is — and given the record, the target file is a live possibility: `fold-range`'s
declared type was false for months, `stmt`'s result type was never implemented, and `loop2`'s was
correct only by luck.

That is the acceptance test, and it is more interesting than the negative one. One bug in the checker
itself is worth keeping: the first version skipped `KFn`, reasoning that a bare abstraction is an
escaping closure the emitter rejects anyway. But **the top-level term of every residual is an
abstraction**, so it checked nothing at all. A checker that accepts everything is indistinguishable
from a correct one until you have a case it must reject.

## 7. `sig` — a claim, checked in two directions

```lisp
(module num/vec)
(export dot)
(sig dot ((a vec-f64) (b vec-f64)) f64)
(def dot (fn (a b) …))
```

A signature is checked against **both** implementations of the name (`emit.CheckSignatures`):

| the target | what is checked |
|---|---|
| **provides it natively** — blas declares `num/vec.dot` as `cblas_ddot` | the target's declared argument and result types against the signature |
| **derives it** — Go has no native `dot` | the *definition's* residual: parameters take their declared types, and the body must produce the declared result |

The first is **the job no host compiler can do.** The library's definition and the target's native
declaration are two implementations of one statement, and they live on *different targets*, so no
single host compiler ever sees both. That is [modules.md T2](modules.md)'s substitution soundness,
machine-checked.

```
num/vec.dot: argument 2 is int in target blas, but vec-f64 in its signature
```

**And the IR checks the claim's sorts, as a second line** (`ir/claim.go`, 2026-09-29). Each yield
meets its declared result by sort: the relation above, with ℤ one sort, lifted through tables and
maps element by element and reading a host alias as the table it realizes. Before, W5 compared a
yield with the function's result, which lowering sets to the declaration only for a table, so for
every other declaration it compared the yield with its own type and could not fail.

**The claim's representation half is the IR's** (`ir.CheckClaim`). With the integer sort ℤ, a body
the checker types `int` agrees with a result declared `int`, even where the value is held exactly. So
the definition is lowered on its own and its values held exactly are chosen: one that reaches a
result declared in the word is refused. A missing operation on the target's rung (windows has no limb
form for a quotient by 2³²) is not a violation of the claim; it is refused where the definition is
used.

### Parameters are named

`((a vec-f64) (b vec-f64))`, not `(vec-f64 vec-f64)`. A refinement attaches to a **name**:
`(where (= (len a) (len b)))`, and a parameter's range is the same claim as a `where` on it (ADR
0028). A bare type is still accepted, which is the shape `prim` uses, so the two grammars have not
diverged.
