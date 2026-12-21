# The memory model: what is decided, and what of it is built (2026-12-21)

hamza, 2026-12-21: *"we have researched and decided a lot about it, and this looks to me like something we already decided … we said
the modes are sugar for the underlying logic, but we may not have implemented all of it. don't leave anything, let see what we have
before we add anything."* Written for the first item of assessment-2026-12-21f's plan, after `occur` (qp-2026-12-21) met three walls.
Nothing here is proposed; each line is a decision, where it is written, and whether the code has it.

## 1. The answer, first

**The frame is decided, and built for tables; ADR 0256's epochs do not use it.**

- **Decided** (ADR 0191 item 3, 2026-11-28): *a window ends at a call that can reach its owner: the owner itself, or an object connected
  to it by a call they shared. An owner not claimed new falls back to every impure call.* window-research §3 specifies it as a
  connection graph over the function's host values, with Theorem W: a value read from an object's memory means what a copy would until
  the first call that may write what its owners reach. That is the frame rule, with "reach" over-approximated by the graph.
- **Built for windows** (tables a host answers): `ir/window.go`, W18, today ([conngraph](../gauntlet/results/conngraph-2026-12-21.md)).
- **Not used for an object's own state.** ADR 0256 (2026-12-20, a day before the graph) names an object in the logic with its epoch,
  and begins a new epoch at every call that is not pure, for every object (`ir/epoch.go`). Its "Why not" weighed the reach and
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
| 0084 item 7 | a definition returns a linear result, owned only, generative | **yes**; a segment moved out, **no** (trigger) |
| 0084 item 8 | uninitialized memory never visible; `out S` a set of tables the host fills | **yes**; uninit as a typestate (U1) **no**, by measurement |
| 0084 item 9, P2 | a host's pointer parameter is a view lent for one call, its mode from SAL | **yes**; what it does told to LLVM (`captures(none)`, `noalias`, `readonly`…) **no**, speed alone |
| 0084 item 10, P3 | a handle a host type with equality, its failure a niche | **yes** (ADR 0146) |
| 0084 item 11, P4 | a pointer the host keeps is a protocol of views (FindTextA) | **no**: until a program needs FindTextA |
| 0084 item 12, P5 | a family indexed by a constant, one declaration per member | **yes** (ADR 0141) |
| 0084 item 13, P6 | memory the host returns: owned, persistent, or **lent for an epoch** (`GlobalLock` to `GlobalUnlock`) | owned and persistent **yes**; the epoch **no** (trigger: a clipboard reader; hamza 2026-11-29: a formula on the declarations, ADR 0191 item 3) |
| 0084 item 14 | a codec, a partial isomorphism; a record's layout a codec | layouts **yes** (6d); a product of codecs **no** (trigger) |
| 0084 item 15 | shared and atomic views | **no**: concurrency's (ADR 0081) |

### 2.2 What a call is lent, keeps and gives back (ADR 0191; window-research)

| decision | what it says | built |
|---|---|---|
| 0191 item 1 | the claims are 0084's formulas, `b ↦ _` taken and given; `linear`/`inout` are {x ↦ _} f {x′ ↦ _}, `kept` x ↦ _ taken and not given back | `x′ ↦ _` and `r ↦ _` **yes**, read by the loader (`emit/unwritten.go`); the words **not** desugared into them (as 2.1) |
| 0191 item 2 | the default is the weakest claim: an impure call given an object answers a window; it may write any table it is given | **yes** |
| **0191 item 3** | **a window ends at a call that can reach its owner, by the connection graph; an owner not new falls back to every impure call** | **yes for windows** ([conngraph](../gauntlet/results/conngraph-2026-12-21.md)); **not for an object's state** (§1) |
| 0191 item 3 | `GlobalLock`'s view, taken back by `GlobalUnlock`, the end required once | **no** (P6's epoch) |
| 0191 item 4 | a variadic of places, the mode on its list | **no**: none asked (hamza, 2026-11-29) |
| 0191 item 5 | what a call is lent it owns separately, x ↦ v ∗ y ↦ w: a place lent once per call | **yes**, as a rule (no ∗ written) |
| 0191 item 6 | `inout` and `linear` one word; `nonempty`, `comma_ok` gone | **no**: 49 declarations say `inout`, 188 `linear` |
| window-research §4, W18 | a read of a window after the call that ends it refused, naming the copy | **yes** |
| not-built (0191) | `self′ == self` of a host object: a call that leaves the object as it was ends no window | **no** (trigger: a program whose copy costs; `unzip` measured none) |
| not-built (0069) | a lent **object** a later call ends (`json.Decoder.Buffered`) | **no** (trigger) |

### 2.3 What a pure call reads of an object (ADR 0256)

| decision | what it says | built |
|---|---|---|
| 0256 item 1 | `pure` says a call does nothing; it is a function of its arguments as they are where it stands | **yes** |
| 0256 item 2 | no pass moves a pure call of an object past an impure one | **yes** (`ir/plan`) |
| 0256 item 3 | the logic names an object with its epoch; **every impure call begins one, for every object** | **yes**, `ir/epoch.go`; the coarse rule, §1 |
| 0256 item 4 | what never changes of an object is a `spec`, given the name alone | **yes** (gif's frames, cipher modes, a hash's size since today) |
| 0256 "Why not" | the epoch on the IR, an object a value for each state, as a buffer is: "the right shape", carried-research's | **no** |

### 2.4 Callbacks and λs lent (ADR 0143, 0171, 0199, 0200, 0260)

All **built**: a λ at a callback is second-class and lent what it writes (0143, 0171); several buffers as one borrow (0260); what a
callback is lent is a `spec` only the host gives (0200, callback-lent-research); a window keeps an Option and a table (0199). Left:
per-window state at `GWLP_USERDATA`, a host object holding our code (`Scanner.Split`), each a trigger.

### 2.5 The compiler's own storage (ADR 0096–0100, 0238–0245; ownership-research; containment-research)

A value's storage released at its death, regions by size class, a dead region serving the next, one allocator subsuming the frame and
the record: **built**. ownership-research's one set of rules: steps 1 to 3 **built** (ownheap, ownrule), step 4, Go's two passes on
the same signatures, **not**. containment-research: steps 1 and 2 **built**, a word moved out of a dying table **not** (a leak, no
wrong answer). carried-research §2.5, an owner part of the type: the same, by its step 7. None of this is the frame of a host object;
it is who frees what the program made.

### 2.6 What a sort promises (ADR 0231, 0233)

`elems(t)` is a set; `sort.by` promises its answer in order and holds each element as often as the table did (`sort.alike`, `sort.count`):
**built**, for the language's `sort.by`. Go's `sort.Ints` says none of it.

## 3. `occur`'s three walls, against this

1. **The frame of a host object**: decided, 0191 item 3; built for a window's memory; not applied to 0256's epochs (§1). With it,
   `sa.New(t)` claimed new would make x's state end only at a call touching x's component, and the text's length would survive the
   `Fprintf`s. It needs, as conngraph did, true claims on the declarations the program calls: `New` keeps `t` (no `t′ ↦ _`), makes a
   new Index (`ensure r ↦ _`); `os.ReadFile` answers a new table.
2. **A permutation keeps a pointwise fact**: decided, 0231/0233, for `sort.by`. `occur` can use `sort.by`; or Go's `sort.Ints`
   declared with the same promise, the plan's next item.
3. **A pure call's table and its term**: 0256 item 1 has a pure call's value equal its symbol at equal arguments; built for an integer
   (two `BlockSize`s are equal), not for a table's length (`len(Bytes(x))` against the value `b`). Decided; not built.

## 4. Not built, and nothing decided against it

From not-built and the documents, every item of the memory model left: Option D's expansion of the binders into formulas, and ∗; `inout`
and `linear` as one word; 0191's graph for an object's state (the epochs); `self′ == self` of a host object; a lent object
(`Buffered`); P6's epoch (`GlobalLock`); P4 (FindTextA); a segment moved out; a host function writing two tables; a product of codecs;
LLVM's attributes from the modes; a variadic of places; shared and atomic views; uninit as a typestate; the root region; ownership's
step 4 on Go; a word moved out of a dying table; per-window state; a host object holding our code. Each has its trigger in
not-built.md; the first two and the epochs have none, being the decided form of what is built.
