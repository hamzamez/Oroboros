# 0171 — A buffer written in an ordered host's λ is lent to the call

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "go ahead", on [callbacks-buffer-research](../callbacks-buffer-research.md)
§7 decision 1, B; T1-4 (a) decided 2026-11-20). Builds ADR 0143's buffer row, decided and not built.
**Built** ([lendbuf](../../gauntlet/results/lendbuf-2026-11-25.md)).

## Context

ADR 0143 let a λ the host applies during the call write a cell where the host promises the order of
its calls, the cell threaded through a reference (ADR 0048). A buffer was "lent like a cell" by the
same decision and refused by R3. The cell's reference form does not carry over: read through a
reference, the table is a value copied in and out of each activation, outside its build, its
pre-call facts kept (callbacks-written-2026-11-20).

## The derivation

1. After S the λ is λ_S : B × A → B × R and the host call the left fold of λ_S over the host's
   sequence (Moggi's lift of a traversal); under `ordered` the sequence is a function of the
   arguments (Theorem T₁).
2. So the call is a borrow, B ⊗ X → B ⊗ R, which S already threads (ADR 0070): the call's value is
   the buffer's last version, then the host's result, and the place is rebound to it.
3. In place is Schmidt's single-threading theorem (TOPLAS 1985), and a buffer's value is its own
   location on every target, so no reference and no copy: the printers coalesce the versions.
4. But b′ is the IR's own value, not identified with b as an in-place write-borrow's is: a host's
   writes are bounded by its declared set, a constant joined before the body is analysed, and a λ's
   stores by a fixpoint over the activations, which the reads after the call need.
5. A host's cell beside the buffer (InitOnceExecuteOnce's block) is the product state B × C, each
   factor threaded as alone: the cell's reference to a fresh copy of its value, read back after
   the call.

## Decision

1. Each host operation with one callback parameter whose claim promises an order (`ordered`, or a
   count of at most one) has a derived **lending variant** `F#lend` (emit/lend.go): F's arguments
   and the lent buffer, typed `buffer any`; its claim `Q#lend` taking the buffer after the claim's
   own parameters and handing it back before its result; its results b′, then F's.
2. The state translation rewrites a call whose λ writes a buffer to `(F#lend a… λ′ b)`, λ′ =
   fn(x̄, p) { (#borrow p (fn (p) body[b ↦ p])) }, and R3 admits that λ. A λ that only reads a
   buffer is a value at the call under any host (bufread-2026-11-25).
3. On the IR the `fn` statement takes the lent buffer as its operand, `(fn τ %b REGION)`; its
   region's last parameter is the buffer and each exit hands its version first; the call's first
   result is b′, the region's fixpoint. W4 and W5 check the operand, the parameter and b′ as one
   type; typing and Finalize union them; the interval analysis reads the region as a loop whose
   state is the buffer; a host's in-place writes skip it.
4. Every printer prints the λ with its claim's own parameters, closing over the caller's table
   (plan.Alias), each exit returning what follows the buffer's version, and the call as its host's
   own (plan.HostCall); on LLVM the table's pointer travels in E.
5. A cell in scope beside a borrow is threaded as the product state, its argument and read-back the
   host cell's own (core/outcell.go's hostCellRef, hostCellBack).

## Why not

- **The cell's reference form** (the first attempt): a copy of the table per activation, outside
  its build, its facts stale, released at the reference's creation.
- **A reference of a table on the IR** (`lend`, `buf-get`, `buf-set`): stores ordered by position
  where the IR orders a buffer by data dependence, and an element domain through a reference no
  analysis has (the note's §3.3).
- **The IR's write-borrow convention**, b′ = b: sound for a host's constant set, stale for a λ's
  stores (the note's §3.3, added before the build).
- **The lent buffer typed by the host**: a host's buffer parameter fixes its element
  representation (W5), and this one is the λ's, its representation its own facts' (a Uint32Array).
- **A variant per element type**: one `buffer any` variant, the type being the operand's by
  equation, as `map`'s `Any` is.

## Consequences

- Counting a table through JavaScript's forEach, the JVM's forEachOrdered and Go's EqualFunc
  prints what a person writes: the closure stores into the caller's array, and the JVM needs no
  holder (the cell's cost 1.6–1.7× a loop).
- The region's fixpoint chooses the table's representation: a Uint32Array where its elements are
  proven in [0, 10⁶].
- A count bounded by the host's number of calls, `calls 0..len(a)`, and the λ's domain `elems(a)`
  remain step 5: a guard on a name read once is the program's today.
