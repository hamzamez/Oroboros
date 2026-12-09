# Research: a buffer written in a λ the host calls (T1-4)

2026-11-25. hamza: "yes, write the research note. always mathematical and algebraic, and the algebra
leads somewhere better, follow it." The plan's item 3 (CLAUDE.md, the plan in force): "T1-4, a buffer
written in a λ under an ordered host … a research note, then the build, the program counting sort".
**Research, no decision; nothing built** when written. The probes in §2 were run at HEAD 2e564f31 on
this machine, their sources in the session's scratchpad, each quoted below in full where it matters.

> **Status, 2026-11-25: decided and built, all five steps of §7** (hamza: "go ahead", decisions 1–3
> as recommended): step 1 [tableset](../gauntlet/results/tableset-2026-11-25.md) (with
> [elemclaim](../gauntlet/results/elemclaim-2026-11-25.md), ADR 0170), step 2
> [eachbuf](../gauntlet/results/eachbuf-2026-11-25.md), step 3
> [bufread](../gauntlet/results/bufread-2026-11-25.md), step 4 [lendbuf](../gauntlet/results/lendbuf-2026-11-25.md)
> (ADR 0171), step 5 [over](../gauntlet/results/over-2026-11-25.md) (ADR 0172). **Decision 3 was built
> as one marker, not two**: `calls 0..len(a)` and `elems(a)` are both consequences of the host's
> one promise, its j-th call on a(j) for j in a prefix of a's domain, written `f ∈ Q over a` on the
> declaration's parameter, since the claim Q cannot name the declaration's a (ADR 0172's "Why
> not"). Decisions 4 and 5 stay as written.

**The short version:**
- **The state is the table, threaded** (§3.1). After the state translation S, the λ is
  λ_S : B × A → B × R, and under an `ordered` host the call is the left fold of λ_S over the host's
  sequence, the state monad's lift (Moggi 1991). This was decided on 2026-11-20 (T1-4 (a)).
- **In place is Schmidt's theorem, and for a buffer the location is the buffer** (§3.2). A state
  used single-threadedly may be realized as one variable updated in place (Schmidt 1985). A cell's
  value has no address, so its realization needs a reference, ADR 0048's `#ref`. A buffer's value
  *is* an address on every target. Its reference is the identity, and the copy in and out per
  activation that stopped the first attempt (callbacks-written-2026-11-20) is a cell's realization
  applied to a value that already has one.
- **So on the IR the state is passed, not referenced** (§3.3). The λ's region takes the buffer as
  one more parameter and yields its next version; the call consumes the buffer and yields its last.
  That is a loop's buffer variable exactly, which is what callbacks-tier1-research §3.5 asked
  ("an extra parameter of the region and an extra result of the call"). Each of the first attempt's
  three failures is a law of that form, and every analysis reuses the loop's rules. The printers
  coalesce the versions into the one variable the host's closure captures, sound by W7.
- **The algebra goes further than the plan stated, in four places:**
  1. the facts after the call are the region's fixpoint read as a loop, not "the element set
     alone" (§3.4);
  2. a λ that only **reads** a buffer is sound under **any** host, ordered or not, and is refused
     today (§3.6);
  3. a host's count bounded by its argument, `calls 0..len(a)`, is bounded linear logic's resource
     polynomial (Girard, Scedrov and Scott 1992). With the callback's domain the argument's
     elements, it removes the guards the program would otherwise need (§3.5);
  4. **the histogram needs no order** (§3.7). Its activations commute, so a host that applies the λ
     once to each element in any order computes the same table: the middle strength that
     win32evidence-2026-11-20 found every Win32 enumerator promises. It is set aside for hamza, and
     counting sort is the first program that could use it.
- **And one finding on the program's path, not T1-4's own** (§2): an export's `t ∈ Array(0..15)`
  gives `h[t[i]]` no fact, so the index obligation is refused at a read and at a store, in the loop
  form too. Written out as `∀ i ∈ 0..len(t) - 1 : 0 <= t[i] && t[i] <= 15` it is proven. A table's
  set is that formula, and the logic of stage 3 already decides it.
- **Recommended: B, the state passed on the IR** (§6), built in five steps (§7), the first two
  small and on every target.

## 0. What was decided, and what was left

| document | what it says | status |
|---|---|---|
| [callbacks-tier1-research.md](callbacks-tier1-research.md) §3.4, §3.5 | "a buffer can be lent like a cell"; "a written cell or a lent buffer becomes an extra parameter of the region and an extra result of the call, which is §3.4's state passing in SSA form"; every analysis reads the region as a loop of the host's count | research |
| [callbacks-sketches.md](callbacks-sketches.md) §3.3, §3.8 | a buffer is a state binder translated as a cell is, λ(r, h). (r, set(h, …)); "one translation for both state binders"; **T1-4 (a)**, hamza 2026-11-20: "T1-4 agree" | decided |
| [ADR 0143](decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md) | `calls K` and `ordered`, the host's promises; an effect in the λ only under `ordered` (or a count of at most one), a cell or buffer threaded | decided; the buffer not built |
| [callbacks-written-2026-11-20](../gauntlet/results/callbacks-written-2026-11-20.md) §"Not built" | the first attempt stopped at the IR: stale content facts, stores outside a build region, the table released at the reference's creation; "the call borrows the buffer … and returns its next version"; owed the store's domain, the release at b′'s death, the facts after the call; "a claim over a table's element set (`fn(x ∈ elem(a))`) is owed" | designed |
| [ADR 0144](decisions/0144-a-definition-applied-to-a-lambda-is-expanded-before-the-state-translation.md) | a definition of the program's applied to a λ that writes a **cell** is expanded before the state translation | built for cells |
| [win32evidence-2026-11-20](../gauntlet/results/win32evidence-2026-11-20.md) | no Win32 enumerator promises an order; all promise "each once, in turn", the middle strength | evidence |

## 1. The program: counting sort

For a table a over 0..m−1, the histogram is

```
h(v) = |{ i ∈ 0..len(a)−1 : a(i) = v }|,    v ∈ 0..m−1,
```

and counting sort (Seward 1954; Knuth, TAOCP vol. 3, §5.2) writes each v h(v) times in order,
the output's positions the prefix sums of h. It is linear in len(a) + m and stable. Its histogram
is the case T1-4 names: the λ writes the buffer `count[x] := count[x] + 1`, and the host iterates.

```oro
var h := array { 0 : _ ∈ 0..15 }
Array.forEach(t, fn(x) { h[x] := h[x] + 1 })
```

## 2. Measured, today

Each probe compiled by `gen` at HEAD on the targets shown, its first refusal quoted.

| probe | form | result |
|---|---|---|
| loop.oro | the book's histogram (`docs/book/code/state/histogram.oro`) without its guard, `t ∈ Array(0..15)`, called from `main` with a literal and from an export | **refused on every target**: "#vh[t(i)] := … is a store, defined only on its table's domain, and 0 <= t(i) does not follow" |
| readidx2 | an export reading `h[t[i]]`, `h` a parameter of length 16, no store | **refused**: "h[t(i)] is an indexing, and 0 <= t(i) does not follow" |
| readidx3 | an export summing `t[i]`, guarded | proven: the IR's intervals know the element's set |
| storeidx2 | the store with the export's `where ∀ i ∈ 0..len(t) - 1 : 0 <= t[i] && t[i] <= 15` | **proven** |
| hist2 | the histogram under that `where` | proven on Go, the JVM and windows: `h[x] + 1` is bounded by the trip count; **refused on JavaScript**, 2 of 10 operations (a `mul` and an `add` reaching 2⁶⁴) |
| hist4 | `h[3] := h[3] + 1` in a loop over `t`, on JavaScript | refused the same way: JavaScript declares no `max_len`, so a count bounded by len(t) is unbounded there |
| each.oro | the histogram through a definition `each(a, f)` (ADR 0144) | **refused by R3**: "the buffer h is mentioned by a function (no closure over a buffer; spec/local.md §2.1, ADR 0052)" |
| byjs.oro, byjvm.oro | through `forEach` and `forEachOrdered`, guarded | refused by R3, the same message |
| readbuf.oro | a λ that only **reads** a buffer, under `forEach` | refused by R3, the same message |

**Three things this shows that the plan did not say:**
1. **A table's element set is no fact at an obligation.** The IR's intervals read `t[i]` in
   0..15 (readidx3), but the refinement layer, which decides a read's and a store's domain
   (`emit/refine.go`, `indexObligation`), has no fact about the atom t(i). The same set written as
   a ∀ is decided (storeidx2), by the array property fragment's instantiation over the index set
   (logic3-2026-11-20, Bradley, Manna and Sipma 2006). No program in the corpus met it: every
   table element used as an index is masked or guarded first (`crc32`'s `& 255`, the book's
   histogram's `t[i] < 0 || t[i] > 9`). That guard is a clamp, a missing proof.
2. **JavaScript has no bound on a table's length.** Go's and the JVM's are declared (`fact max_len`,
   2³¹ − 1 on the JVM), and a count of a loop over a table is bounded by them. JavaScript prints a
   table as `new Array(n)`, whose length ECMA-262 keeps below 2³² (ArrayCreate's RangeError),
   which is not declared. The sentence must be read into the evidence file before the fact is.
3. **R3 refuses a read as well as a write**, and refuses a definition of the program's (ADR 0144
   expands only a λ that mentions a cell, `expandHigher`'s `mentionsCells`).

## 3. The algebra

### 3.1 The state is the table, threaded

S translates a state binder into the values it threads. For a cell x of S, a λ that writes it is
λ_S : S × A → S × R (callbacks-tier1 §3.4). A buffer is a state binder holding a table (ADR 0052),
and local.md says outright "a cell is a buffer of length one". So with B = the tables of V of length
n, the histogram's λ is

```
λ_S(h, x) = (set(h, x, h(x) + 1), ())  :  B × A → B × 1,
```

and a host that applies its λ to the sequence a₁, …, a_k it fixes computes, with the state lifted
(Moggi 1991),

```
h_S(a, λ_S, b₀) = (w, b_k),   b_{j} = π₁ λ_S(b_{j−1}, a_j).
```

Under `ordered` the sequence is a function of the arguments (Theorem T₁), so b_k is too.

**Linearity holds by the threading, whatever the count.** Each activation consumes the table once
and returns it once, so the k activations are one chain b₀ → b₁ → … → b_k. abstract.md §8.1's
scaling by the host's count applies to a name the λ *captures*, k · 𝒰ₓ(e), and a threaded state is
not captured: it is a parameter of each activation (callbacks-sketches §3.3).

### 3.2 In place is Schmidt's theorem, and a buffer is its own location

**Theorem (single-threading; Schmidt, "Detecting global variables in denotational specifications",
TOPLAS 1985).** If in a program every state value is used single-threadedly, each version read only
before the next is made and never after, then the program has the same meaning when the state is
one variable updated in place. Wadler ("Linear types can change the world!", 1990) gives the same
for a value used linearly, and Hofmann ("A type system for bounded space and functional in-place
update", ESOP 2000) types it.

The IR's W7 is that condition: a buffer is consumed at most once on every path and read only
before it is consumed (ir.md §3). So the chain b₀ → … → b_k of §3.1 may be one variable.

**What the variable is depends on the value.**
- **A cell's value is a scalar**, held in a register or an SSA value, with no address. Realizing its
  state as one variable *the host's closure can reach* takes a location: ADR 0048's reference, `r =
  #ref(x)`, each activation `var x := #deref(r); … #store-ref(r, x)`, and `x := #deref(r)` after
  the call (`core/cell.go`, `callbackCells`, `loadStore`). On the IR that is `cell-ref`, `cell-get`
  and `cell-set` (dyck's IR, quoted in §8).
- **A buffer's value is already a location** on every target: a Go slice, a JavaScript `Array`, a
  JVM `long[]`, an LLVM pointer to the table's storage (ADR 0084: an address is an offset in a
  region, a buffer a view of it). A store returns its own argument. So the reference a cell needs is,
  for a buffer, **the identity**: #ref(b) = b, and #deref(r) = r.

**So the first attempt applied a cell's realization to a value that has its own.** Read through a
reference, the table became a value copied in and out of each activation. That is the source of its
three failures (callbacks-written §"Not built"): the copy out of the reference is a new value with
no relation to the table before the call (failure 1), outside the build region that owns the buffer
(failure 2), and its source's last use is the reference's creation (failure 3). None of these is a
property of the state; each is a property of the copy.

### 3.3 On the IR: the state passed, and a region read as a loop

So the IR keeps the state as values and leaves the location to the printer, as it already does for
a loop's buffer variable. In a sketch (the IR's syntax for it is the build's to fix):

```
(val (%c (callback js/Array.NumAct buf))
  (fn (callback js/Array.NumAct buf)
    (region
      (params (%x int) (%p (buffer int)))      ; the element, and b_{j−1}
      …  (val (%q (buffer int)) (set %p %i %v))  …
      (yield %q))))                            ; b_j; the λ's own result is ()
(val (%w any) (%b′ (buffer int)) (call js/Array.forEach %t %c %b))   ; consumes b₀, yields b_k
```

- **The call consumes the buffer** (W7's "a `call` declared to consume it") and yields its
  successor, as a host call with a primed result does (ADR 0140). The λ's region has one buffer
  parameter more than its claim, and each of its yields passes that parameter's successor. This is
  a loop with the buffer as a loop variable: `init` b₀, `continue` b_j, `break` b_k, with the host
  choosing the trip count.
- **The verifier's rule**, W7 at a callback: the call's lent operand and the region's buffer
  parameter have one type; every yield of the region passes a successor of the parameter (a `set`
  chain from it, or the parameter itself on an arm that writes nothing); the call's buffer result
  is the operand's successor. `len` passes through, len ∘ set = len, so len(%p) = len(%b) =
  len(%b′): the **store's domain** obligation inside the region (ADR 0119) is against the
  operand's length.
- **Each failure of the first attempt is now a law of the form:**

| failure | under state passing |
|---|---|
| stale content facts: "all zero" survived the call | b′ is a new SSA value; its facts are the region's fixpoint (§3.4), never b₀'s |
| a table read out of a reference is outside any build region, its later stores not lowered | b′ is a result of a call inside the build's region; a later `set` on b′ is in that region |
| on windows the table released at the reference's creation | b is consumed by the call and b′ is its successor, in own(b) (W11's closure under results derived from a member), so the release is at b′'s death |

- **The printers coalesce the versions** into one variable: the operand b, the region's parameter,
  each yield's successor and the call's b′. That is out-of-SSA's coalescing of a loop's buffer
  variable (ir.md §9.3), sound by W7, since no two versions are live at once. Go and JavaScript then
  print a closure that captures the variable and stores into it; the JVM captures the array (a final
  reference copy where the variable is reassigned, no clone); LLVM puts the table's pointer in E, no
  `alloca` of a pointer.

**Why not the IR's write-borrow convention** (added 2026-11-25, reading the IR before step 4). A
host call that writes a buffer in place (ADR 0070, `emit/inplace.go`) is B ⊸ B ⊗ R in the core and,
in the IR, a call that takes `%b` and yields R alone: b′ is identified with b, Schmidt's theorem
applied at lowering, and the interval analysis joins the host's declared element set into the
build's buffer fact before the body is analysed (`hostWrites`). That is sound because the host's
writes are bounded by a constant, its parameter's declared set. A λ's stores are not: their values
are computed, a fixpoint over the activations, so the fact after the call is known only after the
region is analysed. With b′ = b the reads after the call would read the fact from before it, the
first attempt's stale "all zero". So the call yields b′ as its own value, as above, and the
write-borrow's identification is the printers' coalescing, not the IR's.

**Why not a reference of a table on the IR** (a `lend`/`unlend` pair around `buf-get`/`buf-set`
statements, the cell's shape for a table, and the shape fieldfree-2026-11-25 gave a struct's table
field): it makes the order of the stores a matter of statement position (W8) where the IR carries a
buffer's order as data dependence (ir.md §1.2's note, after Wadler 1990), and every analysis would
need a path for a table's elements through a reference, where the loop's path already exists. The
struct field is different: there the host holds the address after our code has written it, so the
table really is in a cell the host reads.

### 3.4 The facts after the call: the loop's fixpoint

callbacks-written's design said "the content facts after the call, the element set alone". Under
state passing they are better than that: the region is read as a loop whose trip count is the
host's (callbacks-tier1 §3.5), so b′'s facts are what the loop's rules derive for a buffer variable,
the widening with the loop's own thresholds (Blanchet et al. 2003) and the Houdini invariants
(Flanagan and Leino 2001) included.
- Under `calls 0..`, the trip count is unknown: an invariant the body preserves survives (every
  element in 0..1000 under a guard `h[x] < 1000`), and a count is unbounded.
- Under a count bounded by the argument (§3.5), each element of h is at most the number of
  activations, as hist2's loop proves today: h(v) ≤ k ≤ len(t).

The first is the earlier design's "element set alone" as a special case. The cell's
`ir.PlantCallbackWidenedPlainly` rule (a λ's held references widen with its own thresholds) is
this rule, written for a reference.

### 3.5 The count bounded by the argument, and the domain the argument's elements

Without a bound on the count, `h[x] + 1` is proven only under a guard on h[x], and without the
callback's domain, `h[x]` only under a guard on x: the program would read

```
Array.forEach(t, fn(x) { if 0 <= x && x < 16 && h[x] < 1000000 { h[x] := h[x] + 1 } })
```

as dyck's and kadane's do. Each guard is a clamp, and each clamp names a missing proof.

**The count is a resource polynomial.** ADR 0143's `calls K` takes K a range of constants, an
element of the usage semiring 𝕌. forEach applies its λ "once for each element present in the array"
(ECMA-262 §23.1.3, kept in `gauntlet/stdlib/callbacks-hosts-evidence.txt`), and a table of ours has
every element present, so its count is len(a): a usage that is a term in the call's arguments.
That is bounded linear logic's grade, !_{x<p} A with p a polynomial in the size variables (Girard,
Scedrov and Scott, "Bounded linear logic", TCS 1992; Dal Lago and Hofmann 2009 on its typing), and
in 𝕌 it is an interval whose ends are linear terms. Written `calls 0..len(a)` on the claim, with
the host's sentence in the evidence file as every marker has. The region is then a loop of at most
len(a) trips, and h(v) ≤ len(a) ≤ max_len follows by the loop's rule (§3.4). The upper end is what
the bound needs; the lower end, len(a) exactly, is what §3.7 needs.

**The domain is the argument's elements.** forEach applies its λ to a(0), …, a(len(a) − 1), so the
λ's parameter ranges over the image of a, which a ∈ Array(S) puts inside S. j.md §2.4 already
spells it, `fn(a ∈ elems(x), b ∈ elems(x))` (ADR 0066 item 4), and callbacks-written owed it. Today
the claim says `fn(x ∈ Int)`, which is true and weaker.

**With both, and the finding's ∀** (§2 item 1), counting sort has no guard: x ∈ 0..15 from the
claim, h(x) ≤ len(t) from the count, and the store's domain from len(h) = 16.

### 3.6 A buffer only read, under any host

A λ that reads a buffer and writes nothing has no state to thread: the buffer's version at the call,
b₀, is what every activation reads, and no store intervenes, since the λ writes nothing and the host
holds nothing of ours. So it is the cell's "read only" row (callbacks-tier1 §3.4: "its value at the
call is a value"), with the value b₀ observed rather than copied, as ADR 0069 lets a pure host call
observe a live buffer. On the IR the region reads %b, a value defined outside it, and the call does
not consume it: W7 allows a read before the next consumer. The body is pure, so by **Theorem D** it
is sound under a host that promises **no order and no count**: `strings.FieldsFunc`, `sort.Slice`'s
`less` reading a key table, any of the 77 unordered Go hosts. R3 refuses it today (readbuf.oro). R3's
reason, "two goroutines could hold it", is an escaping callback's (E, C), and an L callback is
neither.

### 3.7 The histogram needs no order

Write τ_x(h) = h[x ↦ h(x) + 1] for one activation's effect. For any x, y:

```
τ_x ∘ τ_y = τ_y ∘ τ_x
```

when x ≠ y, the stores are to disjoint elements (the frame rule); when x = y, both add 1, and +
is commutative and associative. So x ↦ τ_x extends to a monoid homomorphism from the free
commutative monoid on A, the **bags** of elements ℕ^(A), into End(B): the final table is
τ applied to the bag of a's elements, whatever order the host chooses. This is the trace monoid's
case where every pair is independent (Cartier and Foata 1969; Mazurkiewicz 1977), and the
condition is commutativity analysis's (Rinard and Diniz, TOPLAS 1997): each store is a reduction
b(k) := b(k) ⊕ g(x), ⊕ commutative and associative, and b is read only in it. It is the shape of
OpenMP's array reduction.

**Theorem D's correction stands** (callbacks-tier1 §3.4, corrected 2026-11-20): a commutative
action is independent of order, not of count. So the histogram is sound exactly under a host that
applies the λ **once to each element**, in any order: the bag, formers-research §5's level, the
middle strength. win32evidence-2026-11-20 found that every Win32 enumerator read promises it ("each
once, in turn", no order), with its caveat: an early stop by the callback makes the traversal a
prefix the host chooses, so the monoid's soundness also needs the λ never to stop the traversal.

**This is a decision set aside for hamza** (the middle strength's word, CLAUDE.md "To discuss"), and
counting sort is the first program that would use it: on windows, an enumerator's histogram (the
windows of each class, the monitors by size). Under `ordered` the program is sound without it, so
T1-4 does not wait on it.

### 3.8 A definition of the program's, for a buffer

ADR 0144's derivation does not mention a cell's sort: a definition of the program's is the
strongest host (no recursion, no escape, its body in program order), and S applied after the
expansion is Theorem T₁ with the definition's body as the traversal. For a buffer the expansion
makes the λ's store a store in `each`'s loop, which the buffer's existing rules decide. So
`expandHigher` should expand a definition applied to a λ that mentions a cell **or a buffer**. That
puts counting sort on every target, windows included, before any host's callback carries a buffer.

## 4. The targets

| target | host | the region's buffer | today |
|---|---|---|---|
| Go | `each` (ADR 0144); `slices.EqualFunc`, the one ordered Go host declared (`IntEq`), awkward for a histogram | a slice the closure captures | R3 |
| JavaScript | `forEach`, `ordered` | the `Array` the arrow captures | R3; the count unbounded without `max_len` (§2 item 2) |
| the JVM | `forEachOrdered`, `ordered` | the `long[]` the lambda captures, no holder | R3 |
| windows, windows32 | `each`; no element-iterating Win32 host is `ordered` (win32evidence) | the table's pointer in E | R3 |

The JVM's cell needed a holder at 1.6–1.7× a loop (callbacks-written's measurement), because a
lambda may not capture a reassigned local. An array is its own holder, so the buffer's form should
cost what the host's traversal costs; a measurement owed when it is printed.

## 5. Planted faults, before any witness is trusted

| rule | the fault | what must fail |
|---|---|---|
| the order (Theorem D) | a written buffer threaded under a host with no `ordered` | a histogram through an unordered host accepted; it must be refused, naming the order |
| the successor | the call's b′ replaced by b₀ | counting sort's output computed from b₀'s facts: a read of h after the call folded to 0, a wrong answer |
| the length | len(%p) assumed one more than len(%b) | a store at index 16 into a table of 16 accepted; it must be refused |
| the release (windows) | b released before the call | W11 refuses it; unrefused, the λ writes freed memory, a wrong answer or a crash on windows only |
| coalescing | the printer gives the closure a copy of the table (the JVM's `clone()`, as `PlantJavaHolderCopied`) | the histogram prints zeros |
| reading only | a written buffer let through as a read | the read rule accepts a store; it must be refused under an unordered host |
| the count | `calls 0..len(a)` with no evidence row, or read as `0..len(a)+1` | the evidence test refuses the first; the second accepts a count past the bound the program relies on |
| the element set | the ∀ of `t ∈ Array(S)` instantiated with S widened | a store indexed by an element outside the table accepted |
| ADR 0144 | a buffer's definition not expanded | each.oro refused by R3, as today |

## 6. Candidates

- **A. The cell's reference form for a table** (the first attempt): copy in and out per activation.
  *Against*: §3.2; its three failures, and a copy of the table per activation where the target has
  none.
- **B. The state passed on the IR (recommended)**: §3.3. The region's buffer parameter and the call's
  successor, W7's rule at the callback, the printers coalescing the versions. Every analysis is the
  loop's.
- **C. A reference of a table on the IR**: `lend`, `buf-get`, `buf-set`, `unlend`. Sound, and it
  mirrors the cell's IR. *Against*: §3.3's last paragraph; the order of stores by position instead
  of by data dependence, and an element domain through a reference that the analyses lack.
- **D. The program writes its own loop**: always available, and a program's choice. As the mechanism
  it gives up the host's traversal.

**Where B leads for cells.** Under B a written cell is the same form with a scalar parameter: the
region takes the cell's value and yields its next one. A cell's printer still needs its location
(a Go variable, a JavaScript `let`, the JVM's holder, LLVM's `alloca`), so the emitted text could
be byte-identical, and the IR would lose `cell-ref` in callback regions and the λ-specific widening
rule (`ir/interval.go`, callbacks-written's "a λ widens as a loop"). That is one translation for
both state binders, which callbacks-sketches §3.3 chose. It is a rewrite of a path that works, and
no program needs it, so it is a decision below, not a step.

## 7. Decisions for hamza, and the order of building

1. **B: the state passed on the IR** for a buffer written in a λ under an `ordered` host (or a count
   of at most one). Recommended.
2. **A buffer only read, under any host** (§3.6): R3 narrowed to an escaping callback. Recommended.
3. **`calls 0..len(a)`**, a count bounded by a term of the arguments (§3.5), each with its host's
   sentence, and **`elems(a)`** as a claim's domain (j.md §2.4's spelling). Recommended, since
   without them counting sort carries two clamps.
4. **The middle strength** (§3.7): set aside before, and still hamza's. Counting sort through a
   Win32 enumerator would be its first program.
5. **Cells onto B** (§6): not needed; recommended only if the emitted text stays byte-identical.

The order of building, each step with its program, its planted faults and its book section, each
step a time limit of one working session:
1. **The element set as a formula** (§2 item 1): `t ∈ Array(S)` at a parameter puts
   `∀ i ∈ 0..len(t) - 1 : t[i] ∈ S` into Γ, decided by stage 3's instantiation. The book's
   histogram then loses its guard. JavaScript's `max_len` from ECMA-262's sentence with it.
2. **ADR 0144 for a buffer** (§3.8): counting sort through `each` on every target.
3. **Reading only** (§3.6): the read λ under any host.
4. **B** (§3.3): counting sort through `forEach` and `forEachOrdered`, with its guards.
5. **The count and the domain** (§3.5): the guards gone.

## 8. Not here

- The middle strength itself (§3.7), and a law a callback obeys (a comparator's strict weak order).
- A buffer in an escaping callback (E, C): R3's reason holds there.
- Two buffers in one λ, or a buffer and a cell: B threads each as its own parameter, the product
  of states; built when a program writes one.
- A map buffer written in a λ: the same derivation with B the maps of a capacity; built when a
  program asks.
- The cell's IR, for reference: dyck on JavaScript, `(val (%17 (cell int)) (cell-ref %16))`, the
  region's `(cell-get %19)` and `(do (cell-set %17 %29))`, the form §3.2 says a buffer does not need.

## References

- Bradley, Manna and Sipma, "What's decidable about arrays?", VMCAI 2006.
- Cartier and Foata, *Problèmes combinatoires de commutation et réarrangements*, LNM 85, 1969.
- Dal Lago and Hofmann, "Bounded linear logic, revisited", TLCA 2009.
- Flanagan and Leino, "Houdini, an annotation assistant for ESC/Java", FME 2001.
- Girard, Scedrov and Scott, "Bounded linear logic: a modular approach to polynomial-time
  computability", TCS 97, 1992.
- Hofmann, "A type system for bounded space and functional in-place update", ESOP 2000.
- Knuth, *The Art of Computer Programming*, vol. 3, §5.2 (counting sort).
- Mazurkiewicz, "Concurrent program schemes and their interpretations", DAIMI PB-78, 1977.
- Moggi, "Notions of computation and monads", Information and Computation, 1991.
- Rinard and Diniz, "Commutativity analysis: a new analysis technique for parallelizing compilers",
  TOPLAS 19(6), 1997.
- Schmidt, "Detecting global variables in denotational specifications", TOPLAS 7(2), 1985.
- Wadler, "Linear types can change the world!", IFIP TC 2 Working Conference, 1990.

## Paid and bought (this research)

- **Compiler, emission, proofs, refusals**: unchanged; nothing built.
- **Measured**: nine probes compiled at HEAD (§2), about an hour with the documents read first.
- **Owed by it**: the finding of §2 item 1, and JavaScript's `max_len` sentence read from ECMA-262
  before the fact is declared.
