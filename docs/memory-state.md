# The memory model: what is decided, and what of it is built (2026-12-21)

hamza, 2026-12-21: *"we have researched and decided a lot about it, and this looks to me like something we already decided … we said
the modes are sugar for the underlying logic, but we may not have implemented all of it. don't leave anything, let see what we have
before we add anything."* Written for the first item of assessment-2026-12-21f's plan, after `occur` (qp-2026-12-21) met three walls.
Nothing here is proposed; each line is a decision, where it is written, and whether the code has it. **Corrected the same day**, each row read again against its
ADR's status and the code: `inout` and `linear` as one word was withdrawn on 2026-11-30, `FindTextA` and ownership's step 4 are built, and of `occur`'s three walls
one is the compiler's (§3).

## 1. The answer, first

**The frame is decided, and built for tables; ADR 0256's epochs do not use it.**

- **Decided** (ADR 0191 item 3, 2026-11-28): *a window ends at a call that can reach its owner: the owner itself, or an object connected
  to it by a call they shared. An owner not claimed new falls back to every impure call.* window-research §3 specifies it as a
  connection graph over the function's host values, with Theorem W: a value read from an object's memory means what a copy would until
  the first call that may write what its owners reach. That is the frame rule, with "reach" over-approximated by the graph.
- **Built for windows** (tables a host answers): `ir/lent.go`, W18, by the states since 2026-12-25 ([epochs](../gauntlet/results/epochs-2026-12-25.md)), today ([conngraph](../gauntlet/results/conngraph-2026-12-21.md)).
- **Not used for an object's own state.** ADR 0256 (2026-12-20, a day before the graph) names an object in the logic with its epoch,
  and began a new epoch at every call that is not pure, for every object; since 2026-12-25 the name has the state of its place (`ir/stateat.go`). Its "Why not" weighed the reach and
  set it aside: *"W18 follows them for one table, and gave up at the first that is handed on. Nothing measured asks for more."* Both
  premises are gone: the graph handles what is handed on since conngraph, and `occur` asks.

So the first wall of `occur` is not a new design: it is ADR 0191 item 3, built for a window's memory, not yet applied to what a pure
call reads of an object. A value of `Bytes(x)` or `Lookup(x, p)` is a read of x's state, a window in all but representation.

## 2. Every decision, and its state

### 2.1 Views and the surface (ADR 0084; pointers-research Parts II and III)

| decision | what it says | built |
|---|---|---|
| 0084 items 1–4 | an address is an integer offset in a region; ownership is a view in the logic, a separation algebra on ranges, Presburger-decided; no load or store without a view; Theorem V, memory is values | **yes**, the portable part ([views](../gauntlet/results/views-2026-10-30.md)) |
| 0084 item 5 | the root region, `ptrtoint` as coordinates, on a target that offers it | no: an OS target (Tier 2) |
| **0084 item 6, Option D** | **the binders are abbreviations of view formulas**: no mode a fraction, `linear` exclusive lent and returned, `var` a fresh region, a segment the splitting law, a linear result a move, `out S` a region the host fills; a formula with ↦ and ∗ written only where no binder says it | **in part.** The binders are built, and `x ↦ _` exists as `#given` in a declaration's `ensure` (ADR 0191). The binders are **not expanded** into the formulas: `linear` and `inout` are flags with their own code, and no test expands each one and checks it means its formula. **∗ does not exist** in a claim. |
| 0084 item 6 | two segments of one buffer lent at once, proven disjoint | **yes** (segments, 2026-12-12) |
| 0084 item 7 | a definition returns a linear result, owned only, generative | **yes**; a segment moved out, **yes, by a copy** on Go and windows (run 2026-12-21, §5); its storage handed on, **no** (on windows a part's `free` needs its base) |
| 0084 item 8 | uninitialized memory never visible; `out S` a set of tables the host fills | **yes**; uninit as a typestate (U1) **no**, by measurement |
| 0084 item 9, P2 | a host's pointer parameter is a view lent for one call, its mode from SAL | **yes**; what it does told to LLVM (`captures(none)`, `noalias`, `readonly`…) **no**, speed alone |
| 0084 item 10, P3 | a handle a host type with equality, its failure a niche | **yes** (ADR 0146) |
| 0084 item 11, P4 | a pointer the host keeps is a protocol of views (FindTextA) | **yes**, as `kept` ([keptstruct](../gauntlet/results/keptstruct-2026-11-30.md), `examples/native/find-win.oro`) |
| 0084 item 12, P5 | a family indexed by a constant, one declaration per member | **yes** (ADR 0141) |
| 0084 item 13, P6 | memory the host returns: owned, persistent, or **lent for an epoch** (`GlobalLock` to `GlobalUnlock`) | owned and persistent **yes**; the epoch **yes** ([lock](../gauntlet/results/lock-2026-12-22.md)) |
| 0084 item 14 | a codec, a partial isomorphism; a record's layout a codec | layouts **yes** (6d); a product of codecs **no** (trigger) |
| 0084 item 15 | shared and atomic views | **no**: concurrency's (ADR 0081) |

### 2.2 What a call is lent, keeps and gives back (ADR 0191; window-research)

| decision | what it says | built |
|---|---|---|
| 0191 item 1 | the claims are 0084's formulas, `b ↦ _` taken and given; `linear`/`inout` are {x ↦ _} f {x′ ↦ _}, `kept` x ↦ _ taken and not given back | `x′ ↦ _` and `r ↦ _` **yes**, read by the loader (`emit/unwritten.go`); the words **not** desugared into them (as 2.1) |
| 0191 item 2 | the default is the weakest claim: an impure call given an object answers a window; it may write any table it is given | **yes** |
| **0191 item 3** | **a window ends at a call that can reach its owner, by the connection graph; an owner not new falls back to every impure call** | **yes for windows** ([conngraph](../gauntlet/results/conngraph-2026-12-21.md)); **not for an object's state** (§1) |
| 0191 item 3 | `GlobalLock`'s view, taken back by `GlobalUnlock`, the end required once | **yes** ([lock](../gauntlet/results/lock-2026-12-22.md)) |
| 0191 item 4 | a variadic of places, the mode on its list | **no**: none asked (hamza, 2026-11-29) |
| 0191 item 5 | what a call is lent it owns separately, x ↦ v ∗ y ↦ w: a place lent once per call | **yes**, as a rule (no ∗ written) |
| 0191 item 6 | `nonempty` gone; `inout` and `linear` one word, `comma_ok` gone | the first **yes**; the other two **withdrawn** 2026-11-30 (its "Why not", [words](../gauntlet/results/words-2026-11-30.md)): `t ∈ Array(V) inout` lends the place, `linear` the table's elements, and the set cannot say which |
| window-research §4, W18 | a read of a window after the call that ends it refused, naming the copy | **yes** |
| not-built (0191) | `self′ == self` of a host object: a call that leaves the object as it was ends no window | **no** (trigger: a program whose copy costs; `unzip` measured none) |
| not-built (0069) | a lent **object** a later call ends (`json.Decoder.Buffered`) | **no** (trigger) |

### 2.3 What a pure call reads of an object (ADR 0256)

| decision | what it says | built |
|---|---|---|
| 0256 item 1 | `pure` says a call does nothing; it is a function of its arguments as they are where it stands | **yes** |
| 0256 item 2 | no pass moves a pure call of an object past an impure one | **yes** (`ir/plan`) |
| 0256 item 3 | the logic names an object with its epoch; **every impure call begins one, for every object** | **reversed** (ADR 0261): a statement begins one for the objects it may reach ([frame](../gauntlet/results/frame-2026-12-22.md)) |
| 0256 item 4 | what never changes of an object is a `spec`, given the name alone | **yes** (gif's frames, cipher modes, a hash's size since today) |
| 0256 "Why not" | the epoch on the IR, an object a value for each state, as a buffer is: "the right shape", carried-research's | **yes**, 2026-12-25 (ADR 0294, `ir/stateat.go`) |

### 2.4 Callbacks and λs lent (ADR 0143, 0171, 0199, 0200, 0260)

All **built**: a λ at a callback is second-class and lent what it writes (0143, 0171); several buffers as one borrow (0260); what a
callback is lent is a `spec` only the host gives (0200, callback-lent-research); a window keeps an Option and a table (0199). Left:
per-window state at `GWLP_USERDATA`, a host object holding our code (`Scanner.Split`), each a trigger.

### 2.5 The compiler's own storage (ADR 0096–0100, 0238–0245; ownership-research; containment-research)

A value's storage released at its death, regions by size class, a dead region serving the next, one allocator subsuming the frame and
the record: **built**. ownership-research's one set of rules: steps 1 to 3 **built** (ownheap, ownrule), and step 4, Go's two passes on
the same signatures ([ownstep4](../gauntlet/results/ownstep4-2026-12-16.md)). containment-research: steps 1 and 2 **built**, a word moved out of a dying table **not** (a leak, no
wrong answer). carried-research §2.5, an owner part of the type: the same, by its step 7. None of this is the frame of a host object;
it is who frees what the program made.

### 2.6 What a sort promises (ADR 0231, 0233)

`elems(t)` is a set; `sort.by` promises its answer in order and holds each element as often as the table did (`sort.alike`, `sort.count`):
**built**, for the language's `sort.by`. Go's `sort.Ints` says none of it.

## 3. `occur`'s three walls, against this: one is the compiler's

Measured 2026-12-21 in a scratch worktree, the epochs as they are and with none begun (`PlantObjectsTimeless`, the most any frame rule could give):

1. **The frame of a host object is the wall.** Decided, 0191 item 3; built for a window's memory; not applied to 0256's epochs (§1). With no epoch begun `occur` is proven, 35 of 35
   operations and 10 of 10 loops; with them, `size(x) == len(t)` is not known where `places` is called, the calls between beginning epochs. The one claim owed is `New`'s, `r ↦ _`: `ReadFile`, `Fprintf` and `Writer.Write` state theirs already.
2. **A permutation keeps a pointwise fact**: no wall. `sort.by` carries it today (0231, 0233); Go's `sort.Ints` says nothing.
3. **A pure call's table and its term**: no wall. `Bytes` made pure would hide a window (0191's Consequences); a declared length, `size(self)` pure, `len(${self}.Bytes())`, is an integer and enough.

What the measurement does not show: that the graph gives this program all that no epoch does, which is the build's to show. And the program guards its segment, `lo <= hi && hi <= len(t)`:
the bisection's claim, s[r − 1] ≤ i < s[r], was not established as first written, which is the logic's and no part of the memory model.

## 4. Not built, and nothing decided against it

From not-built and the documents, every item of the memory model left: Option D's expansion of the binders into formulas, and ∗; 0191's graph for an object's state (the epochs); `self′ == self` of a host object; a lent object
(`Buffered`); a segment moved out without a copy; the frame inside a program's own buffer (§5); a host function writing two tables; a product of codecs;
LLVM's attributes from the modes; a variadic of places; shared and atomic views; uninit as a typestate; the root region; a word moved out of a dying table; per-window state; a host object holding our code. Each has its trigger in
not-built.md; the first and the epochs have none, being the decided form of what is built.

## 5. The formulas in ordinary programs (hamza, 2026-12-21: "come up with a program, or programs for the book chapter. or is something else blocking it?")

Programs written in the language as it is and run, each asking for `↦` or `∗` outside a host declaration:

| program | today | what it wants |
|---|---|---|
| two parts of one buffer lent to one call, `mix(b[0:4], b[4:8])` | runs; overlapping, refused, saying why | nothing: two modes are the `∗` |
| two parts handed back, `split(b, m) (head linear, tail linear)` | runs, on Go and windows, each part a copy | the storage and no copy; the two modes are the `∗` |
| a packet: `b[0] := n`, then the body into `b[1:n + 1]`, `ensure b'[0] == n` | **accepted since 2026-12-22**; it was refused, a correct program | the frame inside a buffer, [built](../gauntlet/results/frame-2026-12-22.md): a loop that writes one part keeps what is known of the rest. No notation |
| the same frame written by hand, `ensure ∀ k ∈ 0..lo - 1 : b'[k] == b[k]` | **accepted since 2026-12-22**; it was not established | the same |
| `fn line(s ∈ Scanner) (r ∈ Array(0..255)) ensure r ↦ _`, its body `Scanner.Bytes(s)` | **since 2026-12-22 refused where it is written**, and accepted with `Clone` ([given](../gauntlet/results/given-2026-12-22.md)); it was refused by the reader, as a host declaration's alone | `↦` on a definition, decided at its body as every claim of a result is (ADR 0072), so the refusal is where the fault is and not at a caller |
| a list held in a table, reversed in place, then read by its links | runs; neither loop that follows links is proven to end, and its length is refused as at most 8 | a set defined by induction, the list segment (Reynolds 2002), whose clauses are where `∗` is written; the logic has none. **Looked at since** ([induction-research](induction-research.md)): the k-th cell, a `spec`, says it with neither |
