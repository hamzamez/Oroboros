# 0199 — A window keeps what its scope could, and a definition lent it is specialized to it

Date: 2026-12-01
Status: Accepted: the algebra decides it, and the last of TinyRetroPad's modules does not compile without it (hamza, 2026-12-01: "keep
going, always mathematical and algebraic, follow the algebra where it leads"). Extends
[0133](0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md) items 5 and 6. **Built**:
[trpwindow](../../gauntlet/results/trpwindow-2026-12-01.md).

## Context

A callback's state is a cell of the entry point's block, held in static memory, one for the run (Theorem 1). Its leaves were integers,
Booleans, pointers and handles. A window's state is more: handles that are not there before WM_CREATE, and a document's path. And a
definition lent the state, `fn save(s ∈ State inout, …)`, was inlined at every call, since its place was a parameter the reducer knew only
there: TinyRetroPad's procedure over 30 such definitions was one term of all of them, which does not reduce within the limit.

## Decision

1. **A leaf that is an `Option` of a handle or a pointer is one pointer**, NULL its `'none`: the section written and the retraction read, r ∘ s
   = id, what a struct's field is (ADR 0164).
2. **A leaf that is a table of integers of N elements is N cells**, [0, N) → V ≅ Vᴺ: a static region after its length, N the length its initial
   value gives it, a constant. A read is a copy, a value, since a later write is another's; a write is N stores and owes `len(t) == N` and
   the elements' set. N is in the slot's name, so an IR file's calls carry it (ADR 0038).
3. **A component is read and written alone**: `s.l` loads l, `s.l := e` stores l, by the frame rule (local.md §2.1), and no other leaf is touched.
4. **A definition lent a slot is specialized to it**, f(…, N, …) = f_N(…): a slot's reference is a static value, so f_N is f's residual at it
   (Jones, Gomard and Sestoft 1993), a definition with no cell parameter, decided once and kept as a function (ADR 0113). One f_N for each f
   and N. A definition whose `where` or `ensure` names the place is left as it was.
5. **A kept call is marked once** with its `where` (ADR 0113, 0028): its normal form is the call under its mark, which is a fixed point. An argument
   with an effect is bound, f(e) = let x = e in f(x), and the mark reads the name.

**Added 2027-01-01** ([kepttable](../../gauntlet/results/kepttable-2027-01-01.md)): *item 2 holds on every target, and an entry is read and
written where it stands.* On Go and in the browser a table of a kept function's state was refused, and there its elements may be texts too, since
what holds them is given back by the host. The index of an entry owes `0 <= i < N`, and N is known, so the store's laws are all it needs. Why not
a table of any length on the two targets that could hold one: the program would then be one target's for a reason nothing in it says.

## Why not

- **An index of elements written in place**, `s.path[i] := v`: a table in a record is written whole (data.md §4.7). No program has asked. (*One asks since 2027-01-01: built, above.*)
- **A table of any length, held by a pointer**: whose storage it is, and when it dies, is a question the static slot does not have.
- **A read that is the region itself**: it would change under what reads it at the next message, a value that is none.
- **Passing the slot's address to f**: every read through it is of an unknown place, which is what f's inlining was for.
- **Reading a notification's lParam** (`NMHDR*`): the memory is the sender's, lent to the message. What a host lends a *callback* is a formula ADR
  0191 states for calls only. A wall, for hamza (trpwindow-2026-12-01 §4).

## Consequences

- TinyRetroPad's window compiles: 33 definitions functions of their own, 5.7 s where the inlined program took 28.
- A window's handles are Options, which a program eliminates where it uses them: nothing is sent to a window that is not there.
