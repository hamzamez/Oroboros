# Maps

**Status: specified and BUILT on all four targets.** §7 was rewritten once: it first specified a
`fold-map` over an enumerated operator list, and doing the algebra showed that to be a corollary of
`keys` rather than a primitive.

A map is a table whose index set is a finite subset of the key type. Everything here follows from
that sentence and from three decisions taken before it was written:

- **F2** — `(m k)` has type `(option V)`, from [growth.md §2.1](../growth.md);
- **no host iteration order**, and §7 derives what replaces it — `keys` in ascending key order;
- **a map is a value or a buffer on exactly the same terms as an array**, derived rather than chosen
  in [arrays-revisited.md §6](../arrays-revisited.md).

This document answers [CLAUDE.md](../../CLAUDE.md)'s three questions for a language addition: what it
means independently of any target, what each target does with it, and whether any disagreement is
observable.

---

## 1. The algebra

[tables.md](tables.md) says a table is a dependent product over a finite index set:

```
    T  =  Π_{i ∈ I} V
```

`(fn (A) B)` has `I = A`. `(array V)` has `I = Fin n`. **`(map K V)` has `I = S`, a finite subset of
`K`.** Three points on one scale, and reading is application at every point.

### 1.1 The map is the first construct whose domain condition nothing can discharge

growth.md §2 reads that scale as three answers to one question:

| | domain | the condition | who discharges it |
|---|---|---|---|
| `(fn (A) B)` | all of `A` | trivial | the **type**, statically |
| `(array V)` | `[0, len)` | `0 ≤ i < len a` | the **refinement layer**, in QF-LIA |
| `(map K V)` | the keys present | `k ∈ dom m` | **nobody, at compile time** |

`dom m` is a function of the program's input. For an exported definition that quantifies over all
inputs, and it is not a statement in linear integer arithmetic at all — it is **set membership**. No
relational domain helps; the gap keeps not being a linear one.

**So a map read must be fallible, and that is the first LANGUAGE-INTERNAL argument for sums.**
[sums-research.md](../sums-research.md) justified sums from errors, Win32 contracts and dispatch, all
of them outside the language. Go says the same thing with comma-ok.

---

## 2. The type

```
(map K V)
```

**`K` must be a type with the language's `=` and, on every host, a dictionary that decides by it:
the integers and the strings** (ADR 0189 item 7,
[mapstrings](../../gauntlet/results/mapstrings-2026-11-30.md)). A map's domain condition k ∈ dom m is
decided by Δ_K ([ADR 0186](../decisions/0186-equality-is-the-diagonal.md)), and a lookup by a hash h
with x = y ⇒ h(x) = h(y). A Boolean's and a product's key are refused by name. What follows is
the reasoning as it stood when `=` was integer equality only, kept for its history. A map's
domain condition is `k ∈ dom m`, which is decided by equality on `K`, so:

> **`(map K V)` is well-formed exactly where `=` is defined. The language's own equality already
> refuses the key types a map cannot have.**

`(map string V)` becomes well-formed when strings do, and needs no new decision here.

`V` is any type, including a range: `(map int (int 0 65535))` declares the **value range**, through
the mechanism [elemwidth](../../gauntlet/results/elemwidth-2026-08-27.md) built for
`(array (int 0 255))`. That is `wordcount`'s last unproven operation, and it is free.

### 2.1 A product as the value (ADR 0128 item 7)

For V = V₁ × … × Vₙ, a tuple or a record (a record is the tuple of its canonical order), m(k) is n
components, and a map of them is a partial function K ⇀ V₁ × … × Vₙ. The IR says so directly:
`insert m k v₁ … vₙ` stores the components, `read m k` yields the option's tag and n slots
(ADR 0042), and the map's type is `(map K (prod V₁ … Vₙ))`, the verifier checking each read's and
insert's count against it (W4). The rewrite to that form is `emit/mapprod.go`, after the checker and
before lowering. A literal of products is the map its inserts build. Each host holds the components
the way hand-written code holds a record:

| target | the value | insert | read |
|---|---|---|---|
| Go | `struct{ c0 V₁; …; cₙ₋₁ Vₙ }` | `m[k] = struct{…}{v₁, …}` | `r, ok := m[k]; v₁ := r.c0` |
| JavaScript | an array | `m[k] = [v₁, …]` | `r = m[k]; v₁ = r?.[0]` |
| the JVM | the record shared by the components' shape (as several results) | `m.put(k, new Tup_…(v₁, …))` | `b = m.get(k); v₁ = b == null ? 0 : b.f0()` |
| windows | n cells of a slot of 2 + n (§8.4) | a claim of k's slot and n stores | a find and n loads |

**The intervals keep a hull for each slot** beside the join of them all (`ir/columns.go`,
mapclaim-2026-12-23), so a count of 0..9 beside a total of 0..100 is known in 0..9.
**Not built**: a header's declared `Map(K, A × B)`, a set a definition's parameter would claim, which
the reader still refuses as no type; a definition taking such a map unclaimed is inlined and works.

### 2.2 A value of any size (ADR 0189, mapvalues-research)

A map of integers m : K ⇀ ℤ is a table by its own domain, and its values over a run are one set, the hull of what is inserted:
**a map's values are a table's element class** (`ir/ztable.go`). `insert m k v` joins v into the class's element, a read's
`'some` payload is the element joined into the read, a literal's values join it; ρ of the class is the least fixed point every
integer's is (`ir/big.go`'s rung), so where what is inserted leaves both words the class is ℤ's, `(map K int)` is
`(map K big)`, and what is read is held exactly, coming back into the word where its own fact lies there. Nothing is a sink by
being inserted. A map given to a host fixes its class, as a table given to one does; a map's keys are a table of their own.

| target | the value | ownership |
|---|---|---|
| Go | `*big.Int` | an insert takes its value: math/big's passes do not write into it after (`ir/modes.go`) |
| JavaScript | `BigInt` | immutable |
| the JVM | `BigInteger` | immutable |
| windows | K(ℕ\*)'s numeral, in a table of them at the key's index (§8.4) | the table's: a table of numerals owns them (`ir/ownnum.go`) |

**A literal's values are the hull of its entries**, as a table literal's: read as its type's range, the word, a literal past it
was given a false fact (mapvalues-2026-12-17). **Not built**, refused by name (`ir/mapnum.go`): on windows, a map of integers
past the word as a function's parameter or result where it is not inlined.

---

## 3. Constructors

### 3.1 The literal — a graph

```
(map (1 10) (2 20) (5 50))
```

`(array e…)` is a table given by its **graph** with the index set implicit. A map's index set is not
implicit, so the graph carries both columns.

This overloads `map` between type and term exactly as `array` is already overloaded — `(array V)` a
type, `(array e…)` a term — and is disambiguated the same way: **a type has bare type names, a
literal has parenthesised pairs.** There is no collision with `js.map` or any host `map`, because
`tg.Prims` is keyed by the **qualified** name, which is the reason match.md gives for `=` being safe.

**A read is at a key of any size** (ADR 0234): every key enters a map as a word, so dom(m) ⊆ S, and m[k] = m[r(k)] where k ∈ S and 'none elsewhere. An insert's key is a word's.

**Duplicate keys are an error**, by match.md's precedent for a repeated name in one clause. A graph
is a function; two rows for one key is not one.
Two keys known while compiling are compared there; of any others the literal owes that they differ, a claim proven or guarded as an index's bound is: `map { a : 1, b : 2 }` stands in the arm of `a != b`
(2026-12-27, until when nothing asked, and `len` counted one key twice). A map with keys nobody can tell apart is filled, `var m := map(2)`, where a second store replaces the first.

### 3.2 There is no rule form, and the reason is the algebra

`(#table n f)` exists because a table given by a rule needs **no memory** — the index set is `Fin n`
and `n` is a number. A map's index set is the point of the map, so a "rule" form would still have to
store the key set, and `(map-of keys f)` is then just a `build-map` over `keys`. It buys nothing and
is refused.

### 3.3 The buffer — `build-map`

```
(build-map m cap body)            ; a mutable map m, scoped. Returns an immutable map.
(#insert m k v)                    ; consumes m, returns m
```

`(build-map m cap body)` is sugar for the core form `(build-map cap (fn (m) body))`, n-ary and
sequential, by the law of [tables.md §2.4](tables.md): a scoped buffer's λ is a binder.

Identical in discipline to `(local b (#table n 0) …)` and for the reason arrays-revisited.md §6 derives:
**the discipline is about aliasing, and aliasing does not care what the index set is.** So:

- a **frozen map** is an immutable value; `(map K V)` reads are **pure**;
- a **map buffer** is linear and scoped; its reads are **impure**;
- the linearity check is `occurrences` on the residual, not a type. **Until 2026-09-25 no check looked
  at a map buffer**: a map used twice, and an `insert` into a frozen map, were both accepted and gave
  wrong answers. Both are now refused, by the walk that checks `build` and `set`
  ([tables.md §2.5](tables.md), S and linearity);
- the freeze copies nothing.

`wordcount` already has this shape on every target: it threads the map through the loop as a loop
variable and returns it.

**In J a map buffer is written in program order** (ADR 0058, local.md §2.1): `var m := map(8)`, then
`m[k] := v` for today's `insert`, `m[k]` a read giving `option`; the state translation gives today's
threaded chain back.

### 3.4 `insert` extends the index set by a POINT, and that is a real asymmetry

growth.md §1.1:

```
    append :  Buf V → V → Buf V           dom' = Fin (n+1)      len' = len + 1
    insert :  Map K V → K → V → Map K V   dom' = dom ∪ {k}      |dom'| ∈ {|dom|, |dom|+1}
```

Append keeps an **equation** — `len b = len b₀ + i`, provable by induction on iterations and inside
the existing linear fragment. Insert keeps only an **interval**: whether the key was already present
is a fact about the input.

**`remove(m, k)` is m[k ↦ ⊥]** ([ADR 0279](../decisions/0279-a-key-is-removed-by-writing-that-it-is-absent.md), [0288](../decisions/0288-a-key-is-removed-by-a-function-that-is-lent-the-map.md)), a function of the language that is lent m, `inout`; its core term is `(#remove m k)`, and the value written into m is `(#removed m k)`:

```
    remove :  Map K V → K → Map K V       dom' = dom ∖ {k}      |dom'| ∈ {|dom| − 1, |dom|}
```

```oro
export fn f(k ∈ 0..9) (0..2) {
    var m := map(8)
    m[1] := 10
    m[2] := 20
    n = len(m)
    remove(m, k)
    assert len(m) <= n && len(m) >= n - 1
    case m[1] { 'some(_) -> 1; 'none -> 2 }
}
```

It is total: where k is absent, m[k ↦ ⊥] = m and nothing happens, on every target. What was there is asked by a read before it. Each entry after it is one there was, so what a claim says of a map's values holds still.
Go's is `delete`, JavaScript's `delete m[k]` of an object and `Map`'s own of a text's key, and windows' closes the slot (§8.4).

---

## 4. Operations

```
(m k)          →  (option V)      indexing is APPLICATION
(#insert m k v) →  the buffer      only inside build-map
(remove m k)   →  the buffer      §3.4
(len m)        →  |dom m|
(keys m)       →  (array K)       ascending, §7.3
```

**A map's `len` is an observer of the map as it is there** (ADR 0069): |m ⊕ {k ↦ v}| = |dom m ∪ {k}|, so an insert
changes it, where a table's is changed by no store, len ∘ set = len ∘ π₁. It is bound where it is written
([readorder](../../gauntlet/results/readorder-2026-11-30.md)).

That is the whole surface. `(has m k)` is not a primitive because it is
`(case (m k) (some _) true (none) false)`, and a name that adds nothing should not exist.

### 4.1 `(m k) : (option V)` does not break "indexing is application"

It is still application. What changes is that **the result type is decided by the domain kind**, and
that is where the difference between the three points on §1.1's scale *should* show: each pays for its
domain condition in its own coin — the function's is free, the array's is a proof, the map's is a
**value**.

---

## 5. Reduction

### 5.1 β-tab, a second clause of β

[tables.md](tables.md) makes `((array 1 2 3) 1) → 2` a clause of β rather than a fourth rule: a rule
is an intensional presentation of a function and a graph an extensional one. The map clause is the
same, with the sum in the result position:

```
    ((map … (kᵢ vᵢ) …) kᵢ)  →  (some vᵢ)          kᵢ literally present
    ((map … ) k)            →  (none)             k literally absent
```

Both premises require the key and every literal key to be integer literals, where equality is
decidable by inspection. Otherwise the term is stuck and reaches the boundary.

### 5.2 A static map leaves NOTHING

This is the two-level language, and it is why F2 is affordable:

```
(case ((map (1 10) (2 20)) 1) (some v) v (none) 0)
→ (case (some 10) (some v) v (none) 0)         β-tab
→ 10                                            the sum's own reduction (sums.md)
```

No map, no tag, no allocation, no dispatch. Free where it is used to **think**.

It also gives [closures-direction.md](../closures-direction.md) the static-level map library it says
the language should have, for no new machinery: a compile-time keyword table, a memo table, or a
lookup written as data all reduce away.

### 5.3 A dynamic map read IS the host's own fallible read

```
(case (m k) (some v) A (none) B)
```

The map survives to the boundary and the `case` is eliminated against the host's own two-valued read:

```go
if v, ok := m[k]; ok { A } else { B }
```

So **F2's option is not a thing we add, it is a thing the host already has and we were discarding.**
sums.md measured a locally-consumed sum at **1.00× against hand-written Go with 0 allocs**, and this
is that shape.

**What is unmeasured is an option that ESCAPES** — stored into a table, returned across a boundary —
where a real representation is needed and the niche encoding sums.md left open becomes the question.
That is named here and not answered.

---

## 6. Capacity, and why all four targets agree because of it

```
(build-map m cap …)
```

**A map buffer has a declared capacity.** Inserting beyond it is a condition the program must handle,
exactly as `tree.oro`'s node table is capped at 512 and the program says what happens when a document
is deeper.

This is the load-bearing decision in the document and it deserves its argument.

**The reason is windows.** Three hosts bring a hash map that grows unboundedly; windows brings none
and CLAUDE.md's rule is explicit — *a target does not get to decline a language construct*. So a map
means writing a hash table for windows, **in Oroboros** (§8.4). A growing hash table rebuilds into a
larger allocation, and **that is not expressible**: `build` fixes its length up front, and a nested
`build` returns a frozen `array`, not a buffer that could replace the outer one. Growth of the
*backing store* is precisely the unsolved question growth.md exists to name.

Three ways out, and the third is chosen:

- **(a) Let the three hosts grow and windows not.** Refused: the disagreement is observable — the same
  program succeeds on three targets and fails on one — which is a Tier 2 construct in the core, the
  thing [ADR 0001](../decisions/0001-parasite-model.md) exists to refuse.
- **(b) Solve growable buffers first.** Honest, and it makes the map wait on the larger question it
  was supposed to be independent of. growth.md's finding is that the map is primary *because* a
  growable array has a workaround; making the map depend on growth inverts that.
- **(c) Give every map a declared capacity.** Chosen. All four targets agree exactly, no growable
  buffer is needed, and the failure is **visible** rather than latent.

The precedent is this repository's own and it is celebrated rather than tolerated: the JSON tokeniser's
`(set stk sp …)` carries `sp < cap` and nothing can discharge it, so **the compiler makes the parser
say what happens when the nesting is deeper than the stack** — and a recursive-descent parser has the
same limit, the C stack, and is never asked. A capacity does not create the limit; it makes it visible.
It is also Low\*'s lesson: *the restriction is the mechanism.*

And a capacity is a **declaration**, which is this project's answer to ADR 0003, ADR 0012 and
ADR 0019 alike.

> **Trigger to revisit:** a program whose distinct-key count genuinely cannot be bounded before the
> loop runs. Reading input to EOF is the named candidate, and it is the same candidate growth.md names
> for the growable array — which is evidence the two should be reopened together.

A **literal** map's capacity is its size, so §3.1 needs nothing.

**Decided (ADR 0121, hamza's B′): the capacity is a claim on `len`.** A map of capacity c is in
Map_c = {m ∈ Map(K, V) : len(m) ≤ c}, so `var m := map(c)` gives m that set, and a binder may state
it as a separation, `set { m ∈ Map(Int, Int) : len(m) <= 16 }`. An insert is partial on Map_c,
m[k ↦ v] ∈ Map_c iff k ∈ dom m or |dom m| < c, and the state translation marks each insert into a map
place with the claim len(m) < c, decided as a store's domain is (ADR 0119):
- from |dom m| = 0 at `map(c)`;
- from an insert adding at most one key, len(m) ≤ len(m′) ≤ len(m) + 1;
- from Houdini's |dom m| ≤ i for a loop that threads the map.

A program past its capacity is refused on every target, where Go grew the map and windows dropped
the key. Presence, the k ∈ dom m half, is not yet a fact, so filling a map exactly and then updating
its keys is refused (capacity-2026-11-16).

---

## 7. Iteration, derived

The four hosts disagree about iteration order, and the disagreement is
**observable**:

| | order |
|---|---|
| Go | **randomised on purpose**, per iteration |
| JavaScript | **specified**: integer-like keys ascending, then string keys by insertion |
| Java | `HashMap` unspecified; deterministic in practice, not by contract |
| windows | whatever we write |

So the language must say something. What it should say is **derived**, not chosen
— and this section replaces an earlier one that guessed.

### 7.1 What free structure the index set carries

A table is `Π_{i∈I} V`. An eliminator that consumes the whole table, rather than
projecting one index, is a fold. Which kind depends entirely on `I`:

- `(array V)` has `I = Fin n`, which is **linearly ordered** → the entries form a
  **list** → the free *monoid*.
- `(map K V)` has `I = S ⊆ K`, a finite set with **no order** → the values form a
  **multiset** → the free *commutative* monoid.

**The universal property does the work.** The free commutative monoid on X is the
finite multisets over X: for any commutative monoid M and any `f : X → M` there
is a **unique** homomorphism extending `f`. So a fold over a map is well-defined
**iff** its target is a commutative monoid. That is forced.

Idempotence is *not* also required, and the distinction matters: the entries form
a set, but the **values** form a multiset, because two keys may hold the same
value. Which is exactly why `sum` is legal.

### 7.2 Commutativity is necessary and not sufficient — and the gap is repairable

`argmax` — *which key holds the maximum* — steps over K×V and is **not**
commutative: `(a,5) ⊕ (b,5) = (a,5)` while `(b,5) ⊕ (a,5) = (b,5)`. The algebra
agrees it is ill-defined, which is a derivation rather than an implementation
limit.

But ⊕ fails commutativity **only on ties**, so supplying a total order `≤_K` and
breaking ties with it gives "max by `(v, then −k)`" — a max over a total order,
hence commutative, associative and idempotent. `argmax` becomes a legitimate
commutative monoid.

### 7.3 So the eliminator is `keys`, ascending

The repair generalises past `argmax`: **supply the missing structure rather than
restrict what consumes it.** An order on K turns the multiset back into a list,
and a fold over a list needs only a function and a seed.

```
keys : Map K V → Array K          in ascending ≤_K order
```

Both halves are derived. The result is an `Array`, whose index set is `Fin n` and
therefore **ordered**, so producing one from an unordered index set *requires*
supplying an order — and the only order available canonically is the one on K
itself. A host's iteration order is not canonical, so sorting by `≤_K` is what
makes `keys` the same on four hosts **precisely because it ignores all four**.

Insertion order is the other candidate and the algebra rules it out: a map is a
**set**, it has no insertion order, and keeping one would mean storing it.

`≤_K` comes for free: `(map K V)` is well-formed exactly where `=` is defined,
`=` is integer equality, and `int` carries `≤` alongside it. A future
`(map string V)` needs a total order too, and byte-lexicographic order is
available and portable even where *collation* is not.

### 7.4 What that does to `fold-map`

An earlier draft of this section specified `(fold-map m op z)` with `op` drawn
from an enumerated list of commutative monoids, on the grounds that
commutativity is undecidable. **It is a corollary, not a primitive:**

```
fold-map m ⊕ z  ≡  foldl ⊕ z (map m (keys m))
```

It survives only as an **optimisation** — when ⊕ is a commutative monoid you may
skip the sort, O(n) instead of O(n log n). *That* is where an operator whitelist
belongs: as a licence to optimise, never as the only surface. It is not built.

The earlier design also failed on its own terms, which is worth recording: the
reason to iterate a word count is to report *the top N words*, which is `argmax`
— and §7.2's version of `argmax` was refused. It answered a question nobody asks
and refused the one everybody does.

### 7.5 The cost, stated

`keys` sorts. On Go, JavaScript and Java that is the host's own sort, by the order on K: ℤ's, or the
strings' (ADR 0187), which is code points' and so neither JavaScript's own nor the JVM's. On windows
there is none, so the slots' keys are gathered and sorted in place by a heap, n log n comparisons and no
second table (until 2026-11-30 each key's rank was counted, n·slots).

## 8. What each target does

### 8.1 Go

```go
m := make(map[int]int, cap)     // (build-map cap …); a constant cap above 256 is 256 (ADR 0215)
m[k] = v                        // (#insert m k v)
v, ok := m[k]                   // (m k) → the option, eliminated in place
len(m)                          // (len m)
```

`m[k]++` is one `mapassign` where `m[k] = m[k] + 1` is a `mapaccess` **and** a `mapassign`, measured
at 1.21× in the first baseline. That is a fusion of `insert` with a read and belongs in the target
file as a declared idiom, not in the language.

### 8.2 JavaScript — a plain object, not `Map`

[maps-2026-08-30](../../gauntlet/results/maps-2026-08-30.md), re-taken:

| | |
|---|---|
| `Map` vs object, string keys | object wins **1.56×** (the old 3.25× did not reproduce) |
| `Map` vs object, **integer keys** | object wins **3.67×** |
| plain `{}` vs `Object.create(null)` | **plain `{}` wins**, by 3% |

So `(map K V)` lowers to a **plain object**, and `(map int V)` — the case being built first — is where
the margin is largest, because V8 stores integer-like keys in the *elements* backing store rather than
a hash.

**A string key is a `Map`'s** (mapstrings-2026-11-30). A string is any name, and an object answers for
its prototype's, `toString`, and loses a store under `__proto__`. An object with no prototype is right
and 1.4× faster at a lookup; it counts its keys by listing them, and ADR 0121's guard asks `len` at each
insert, so a word count was quadratic. `Map.size` is O(1).

**A map is the pair of its object and its count**, since `Object.keys(m).length` is **O(n)** where `len` is O(1) elsewhere, and a capacity has `len` asked at
each store ([jsmaps-2026-12-27](../../gauntlet/results/jsmaps-2026-12-27.md)). The count is a property of the object, under a symbol, so it goes where the map goes: into a process's record, out of a block, into another map.

```js
const $size = Symbol("size");
const m = {[$size]: 0};                                       // map(cap); a literal's is its rows' number, or its keys listed where two may be one
const $new = m[$k] === undefined; m[$k] = v; if ($new) m[$size]++;      // m[k] := v
if (m[$k] !== undefined) { m[$size]--; delete m[$k]; }       // remove(m, k)
m[$size]                                                      // len(m)
```

No key is a symbol, `Object.keys` lists none, and `Object.assign` copies it with the rest. A map has a count where its length is asked and every object it may be is made in this function and written here alone. One the function answers is
handed over without it, `delete m[$size]`; one that is given from outside, or given to a host's function, has none and is listed at each `len`.

### 8.3 Java

```java
java.util.HashMap<Long,Long> m = new java.util.HashMap<>(cap);
m.put(k, v);
Long v = m.get(k);   // null means absent — ONE lookup, unlike containsKey+get
m.size();
```

`get` returning a boxed `Long` makes the fallible read one hash rather than two, and the boxing is
already there because `HashMap` cannot hold primitives.

**`merge` is preferred over `getOrDefault`+`put`**, reversing baseline R5. Measured three times now:
R5 said 2.59× slower, native-java-2026-08-25 said 1.19× faster, maps-2026-08-30 said **1.22× faster**.
`targets/java/util.oro` already declares **both** and the program picks; a number that has failed to
reproduce twice should not decide anything on its own.

### 8.4 windows — we write it, in Oroboros

Open addressing with linear probing, over a `build-map` of the declared capacity: one buffer of keys,
one of values, one bit of occupancy — or a key sentinel, since `build` zero-fills and 0 is therefore a
distinguished key value that must be handled explicitly.

**It should be written in Oroboros and not in `emit/`.** Adding a case to `emit/*.go` for a host
function is the single most common way to get this architecture wrong, and a hash table is a library.
It is also the first library the language writes for itself, which is a real test of
[general-purpose.md](../general-purpose.md)'s claim.

The capacity decision of §6 is what makes this writable at all.

**Realized after the decision (ADR 0120).** The map is the table of its cells, ρ_M : Map(K, V) →
Table(ℤ), slot s holding the used flag at 3s, the key at 3s + 1 and the value at 3s + 2, n = slots(c)
= min{2ʲ ≥ 2c}, and one cell more, the last, |dom m|, which an insert of a new key raises, so `len` is a load; its abstraction d(t) = {(t[3s + 1], t[3s + 2]) : t[3s] = 1}. Each operation is a term
over that table (`targets/llvm/lang.oro`'s `map_*`), stated by a `realize` line and substituted on the
IR after the decision (`ir/maps.go`), so every statement about a map, its capacity included, is
decided on the map, the same on all four targets. **A value of w ≥ 2 components** (§2.1) is held in
w cells, so a slot is s = 2 + w cells, its abstraction d(t) = {(t[s·i + 1], (t[s·i + 2], …,
t[s·i + 1 + w])) : t[s·i] = 1}, w = 1 the table above; `mapw_claim` and `mapw_find` give a slot's
first component cell, and `ir/maps.go` writes w stores or loads for the program's w
(mapvalue-2026-11-18). Until 2026-11-16 the map was rewritten into the
table before reduction (`emit/winmap.go`, deleted), by a tracker of which binders hold maps, and the
tracker's loss of a `var` buffer was the book's finding 71.

**A removal closes its slot** (`map_shift`; Knuth 3, §6.4, Algorithm R). Linear probing leaves no gap between a key's home and its slot, so the slots after the one taken out, up to the first empty, are asked in order, and one whose key's
home is not after the hole moves into it and leaves the hole behind. No mark for "gone" is kept, so a table never fills with them. A string's key that is removed stays allocated until its map is given back.

**A string's key** is held by its address (a string is never released), found by FNV-1a's hash of its
bytes mod 2³², a fold of them and so a function of the string, and compared by `eq_string`; the terms are
`lang.oro`'s `maps_*`, at every width. **A value that is no integer** is held in its cell by an injection
into the words and read by its retraction: a Boolean's 0 and 1, a string's address. **A read keeps the
fact the decision gave it**, ascribed to its payload, since the table's one hull holds flags, keys and
values alike.

**A value of any size** (§2.2) is K(ℕ\*)'s numeral, a table that is owned, and the map factors through a table of them:
m = t ∘ m′, m′ : K ⇀ [0, c] a map of words, injective, and t : [0, c] → ℤ a table of numerals of c + 1 places, c the
capacity. A key's index is its place of first insertion, |dom m′| then, which the capacity's claim (ADR 0121) keeps in [0, c],
so every index is in t's domain with no proof of its own. `insert m k v` is j = m′(k) if k ∈ dom m′ else |dom m′|,
`insert m′ k j` and `t[j] := v`; a read is `(tag, j) = read m′ k` and `t[j]`, j = 0 where k is absent; `len` and `keys` are
m′'s; a literal maps each key to its position, its values the table in that order; a frozen map's table is frozen
with it, and a copy into a `var` copies both, each numeral put in the new table copied. A removal keeps m′'s values the places [0, |dom m′|), each once: the
last place's numeral is put in the one left, and the key that had the last has it now, found by asking every slot (`map_renumber`). So nothing is built for a map's numerals: their ownership, an overwrite's release, the borrow of a read and the drop at
the map's death are a table of numerals' (`ir/ownnum.go`), and m′ is realized as any map of words (`ir/mapnum.go`,
mapvalues-2026-12-17). The cost is one probe more per insert and one load more per read.

---

## 9. What it costs the analyses

| | effect |
|---|---|
| **Linearity** (ADR 0018) | unchanged — `insert` consumes and returns, exactly like `set` |
| **Refinement** | **nothing to discharge** — there is no positional index. The domain condition moves into the type, which is what F2 *is* |
| **Value range** | `(map int (int 0 65535))` through elemwidth's mechanism — `wordcount`'s last unproven operation, free |
| **Intervals** | `(len m)` is an interval `[min(1,k), k]` after k inserts, not an equation — §3.4 |
| **Termination** | a loop over a growing map is a worklist; `tree.oro`'s explicit trip bound is the precedent, and a declared capacity is a bound |

The refinement row is the interesting one: **F2 does not add an obligation, it removes one.** An
array's `0 ≤ i < len` is discharged in QF-LIA; a map's `k ∈ dom m` is discharged by the program,
because the option makes it say what happens when the key is absent.

---

## 10. Refused, with reasons

| | why |
|---|---|
| `(map bool V)`, `(map (K₁ × K₂) V)` | no dictionary of theirs is built — §2 |
| a rule form, `(map-of keys f)` | buys nothing over `build-map` — §3.2 |
| unbounded growth | not expressible for windows, and letting three hosts grow is an observable disagreement — §6 |
| a general `fold-map` | derivable from `keys`; it is an optimisation, not a primitive — §7.4 |
| `(has m k)` | is `(case (m k) …)`; a name that adds nothing should not exist |

---

## 11. Open

1. **The escaping option's representation.** §5.3 — free when consumed locally, unmeasured when
   stored or returned. The niche encoding sums.md named is the candidate.
2. **JavaScript's removals**: `delete` of an object's integer key, as often as keys are put in, is about three times a `Map`'s
   ([remove](../../gauntlet/results/remove-2026-12-24.md)): which of the two a map is could be chosen by what is done with it.
3. **A total order on keys as a tie-break**, which would make `argmax`-shaped folds well-defined —
   §7.2. Available for `int`; wanted only when a program needs it.
4. **`build-map`'s name.** It is consistent with `build` and it is clumsy. `build` cannot simply be
   overloaded, because its length argument is what fixes the index set.
5. **Our hash table against the host's**, on Go. This is the parasite test and it needs the map to
   exist first: if ours came close, that would be evidence the rule is being applied to something the
   hosts are not actually good at.
