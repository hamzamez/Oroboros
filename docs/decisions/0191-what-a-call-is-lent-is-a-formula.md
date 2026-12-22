# 0191 — What a call is lent, keeps and gives back is a formula, and the default is the weakest

Date: 2026-11-29
Status: Accepted (hamza, 2026-11-29: "agree to C" on a result a later call invalidates, then "does it need the new
word?" and "how many other words are there only because we have yet to implement the claims?" and "I agree"; on the
variadic of places "agree to b, refuse it now"; on a λ over a lent cell "refuse"). Builds on
[0084](0084-an-address-is-an-integer-and-ownership-is-a-view.md) item 6; amends
[0069](0069-an-observer-at-a-host-parameter.md), [0070](0070-a-header-is-the-callers-view-of-a-borrow.md),
[0048](0048-a-host-writes-a-cell-through-a-reference.md), [0046](0046-a-variadic-call-is-its-declaration-applied-to-a-word.md).
**Item 5 built** ([modes](../../gauntlet/results/modes-2026-11-29.md)), **items 2
and 3** ([unwritten](../../gauntlet/results/unwritten-2026-11-29.md), [window](../../gauntlet/results/window-2026-11-29.md); `GlobalLock`'s, [lock](../../gauntlet/results/lock-2026-12-22.md)), `kept`'s triple at a C struct ([keptstruct](../../gauntlet/results/keptstruct-2026-11-30.md)), and **item 6 as corrected** ([words](../../gauntlet/results/words-2026-11-30.md)): `nonempty` is
gone, `comma_ok`, `inout` and `linear` stay ("Why not").
**Item 3 corrected 2026-12-20** ([unzip](../../gauntlet/results/unzip-2026-12-20.md)): a window read in an arm is asked from its making,
a printer keeps its order, and a handle read out of one is a value, whose use ends it as its owner's does.

## Context

`Scanner.Bytes` answers a window into the scanner's buffer, valid until the next `Scan`: a representation whose
abstraction function reads the host's state, d : H × State → S, faithful while that state is unchanged. Declared as a
table it is a wrong answer (`SECON` for `first`, run). And a host that writes a table it is given, declared without
`linear`, is one too: `utf8_encode("....")` read after `io.ReadFull` gave 97 and not 46 (run). Both are a claim
forgotten.

## Decision

1. **The claims are ADR 0084's formulas**, in `where` and `ensure`: `b ↦ _`, the view of b's memory, taken and given.
   The words are names for them: `linear` and `inout` are {x ↦ _} f {x′ ↦ _}; `kept` is x ↦ _ taken and not given back;
   a resource that must be handed on, `relevant`'s case, is given and not taken; an `_Out_` is given only.
2. **The default is the weakest claim, so that forgetting one refuses and never lies.**
   - **A call that is not pure, given a host object, answers a window**: its table lives until a call that can reach its
     owner. `ensure r ↦ _` is the claim that r is new.
   - **A call that is not pure may write any table it is given**, unless its declaration says it does not.
3. **A window ends at a call that can reach its owner**: the owner itself, or an object connected to it by a call they
   shared. An owner not claimed new falls back to every impure call. A read, or a value that may share the window's
   memory, after its end is refused, naming the read, the call that ended it and the copy to write; so is one that
   leaves the function. (As built, ownership in place of the graph: an owner is the function's own where it is new and only
   ever a receiver, window-2026-11-29.) `GlobalLock` gives a view `GlobalUnlock` takes back, the same formulas, the end required once.
4. **A variadic of places is the mode on its list**, `a ∈ Array(go.Value) inout variadic`: lend(a · b) = lend(a) ∗
   lend(b), so a mode on the list is a mode on each element. `cell(T)` leaves the target files. A spread of a buffer is
   refused until a program asks, since Go wants a list of pointers there.
5. **What a call is lent it owns separately**, x ↦ v ∗ y ↦ w: a cell or a buffer is lent to one call once; a definition
   with a mode is called by its name; a λ's parameter is no place; and a λ that uses a cell the same call is lent is
   refused.
6. **Words that go when their claim is there**: `nonempty` and `comma_ok` now; `nulfree` and `ascii` with strings as
   tables under `++` (ADR 0190 item 3); `inout` and `linear` one word. `pure`, `ordered` and `calls` stay: their claims
   are about the run, and no logic of traces exists. `out τ` stays: no static list of sets, and no `var x ∈ S`, replaces it.

## Why not

- **`lent`, a word on the window**: the polarity is wrong. Forgotten, it is a wrong answer; `↦` forgotten is a refusal.
  **Corrected 2026-11-29**: this said that a script read 6 declarations of `targets/go` the window default touches, and
  hamza was told 12 for the written table's. The compiler's own count is 20 (28 with those given no object) and 88
  ([window-research.md](../window-research.md) §9).
- **A window ended by any effect**: it declares `Scanner.Bytes` and refuses `File.Write(out, Scanner.Bytes(s))`, which is
  what the function is for.
- **The scope form** (`with_bytes(s, fn(v) { … })`): a definition over C, and alone it protects nothing; changing the
  owner inside and letting v out both printed `SECON` (run). The trailing block's spelling waits for a program.
- **Reach by type** ("a File is no Scanner"): an interface or a wrapper may hold the other. Only what the program
  connected, and what is new, counts.
- **`until GlobalUnlock(h)`**: a formula across two calls is what ADR 0084 keeps `↦` in a `where` for.
- **The mode inside the set**, `Array(go.Value inout)`: the same meaning, and a set holding a mode is what
  [0135](0135-a-cell-parameter-is-the-mode-inout-not-the-set-cell.md) removed.
- **Two copies of one place, value-result's reading**: the last written back wins, and `fmt.Sscan("1 2", a, a)` answered 1
  where Go's own answers 2.

- **`comma_ok` withdrawn now** (item 6 said so; corrected 2026-11-30): its claim is not there. Go's `errors.AsType`
  answers (e, ok) with e ∈ E **only where ok**, and nil where not. Written as a declaration of two results the header
  would claim e ∈ E, a false claim, and a program could read the nil; a component's set under another component's value
  is a claim no header states. `comma_ok` is that claim's name, and goes when a header can write it.

- **`inout` and `linear` one word** (item 6 said so; corrected 2026-11-30): they are one shape of claim over two resources,
  and the set does not say which. `t ∈ Array(V) inout` is x ↦ t, a place holding a table, which the definition replaces
  and may not write into; `t ∈ Array(V) linear` is ∗ᵢ t + i ↦ _, the table's own memory, which it writes into. Both are
  written of one set, so one word would have to lose one of them.

## Consequences

- The rule trusts `pure`: a host function declared pure that answers a table of its object's memory would hide a window,
  so the pure declarations are read for one before it is built.
- `bytes.NewBuffer` is declared with a hidden `bytes.Clone`, since Go's takes the bytes: the program moves the buffer or
  writes the copy.
- Theorem L's premise, that the host runs only inside a call, falls with concurrency (ADR 0081).
