# 0200 — What a callback is lent is a fact only its host gives

Date: 2026-12-01
Status: Accepted (hamza, 2026-12-01: "I agree to the recommendations. D it is", on
[callback-lent-research](../callback-lent-research.md); and "agree" to its surface, §11). Builds
[0145](0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)'s `spec` as far as a symbol with no body, extends
[0053](0053-the-arrow-is-a-claim-on-a-host-parameter.md)'s claim with a `where`, [0141](0141-a-family-member-is-its-c-function-at-a-constant.md)
to the messages a program is sent, and enforces [0084](0084-an-address-is-an-integer-and-ownership-is-a-view.md) items 3 and 12 at both
ends of a message. **Built**: [lent](../../gauntlet/results/lent-2026-12-01.md).

## Context

A window procedure is called with `(m, w, l)`, and for some m, `l` is the address of memory Windows lends until the procedure returns. A reader that takes
the integer believes three things: that the triple is a message of its number, that it is one Windows sent, and that it is this call's.
Measured: below 1024 only the program itself can make one that is not; from 1024 up anyone can.

## Decision

1. **A target declares a symbol of the logic**, `spec f(x ∈ S, …) (R)` with no body. It is computed by nothing; what is known of it is what the host's
   claims say, and congruence. It stands in a `where`, an `ensure` or an `assert`, and nowhere else.
2. **A callback's claim has a `where`**, over its parameters, after its result: what the host promises of what it gives the λ, assumed there.
3. **What a message lends is read by a declaration that asks for it**: `message(m, w, l)`, which WNDPROC's claim and DLGPROC's give, and the message's
   number. A struct behind a code that another read gives is asked by `code(m, w, l) == k`, which the first read's `ensure` gives.
   A read is a copy, a record or a buffer of the program's; a write is the same the other way. Nothing lent is named.
4. **A C call's argument may be `size(r)`**, r a struct it takes the address of: the layout's size on the triple. A declaration's parameter that its
   `where` is over and its C call does not pass is the claim's. A void C function's value is what it writes, A × 1 ≅ A.
5. **What a program sends is its own, or a member.** `SendMessageA` and `PostMessageA` take m ∈ 0x8000..0xBFFF, WM_APP's range, whose integers are integers to
   every window; every other message is a member (ADR 0141). `DefWindowProcA` asks `message(m, w, l)`; `DispatchMessageA` and
   `IsDialogMessageA` ask `queued(…)` of the message's fields, which `GetMessageA` gives.
6. **A fact of one call of a callback is not kept to the next**: a spec is refused in a loop's `invariant`.

## Why

> **Theorem 1.** If every message the program sends or posts below 1024 has the memory its `l` says, then at every activation with m < 1024
> `l` is what m's page says, for the activation's extent. The premise is item 5, the conclusion Windows' promise.

> **Theorem 2.** Γ ⊢ message(t) exactly where Γ ⊢ t = (m, w, l). *Proof.* {(m, w, l)} is a model of the symbol under Γ's one fact of it, and t
> outside it is false there; the other way is congruence. ∎ So an integer is an address only where it is proven to be the one given.

Bool ≅ {0, 1} by χ, so a spec in Bool is the linear fragment's equation `f(…) == 1`, and the decision needed no new procedure.

**Added 2026-12-24** ([picture](../../gauntlet/results/picture-2026-12-24.md)): item 2's `where` may be written in the arrow of a parameter, with no name given to the claim, and may speak of the call's other parameters, each as it is at the call: `Shuffle`'s i and j are below its n.

## Why not

- **A reader that takes the integer** (C's): an address made up, another message's `l`, and one kept past its call each compiled. Run: two crashes and a
  wrong answer.
- **`l` a kind of its own**, as a handle is: it states neither which message nor which call. Run: a crash and a wrong answer.
- **The message a variant decoded before the procedure**: sound, and a library's definition over this; a set of all messages is a list
  nobody finishes, and the answer's set depends on the message.
- **`l ↦ S` written for each message in the claim**: the family's law in one place, where a reader's page is beside its declaration and the family is open.
  ADR 0084's formula is what each reader's claim means.
- **`(m, w, l) ∈ MESSAGE`**, a set with no elements listed: the same meaning, and `set … = host` would be a type and a predicate.
- **A predicate for each code**, with `⇒` in the `ensure`: a spec in a set of integers says it by an equation.
- **The symbol indexed by its activation**: what item 6 refuses is the only way a fact of one reaches another.
- **`sizeof(r)`, a constant, or a size for each triple**: the windows family is one set of files, and `size` is `repr`'s word.
- **A read in place**, second-class through every binder: 1 to 2 ns of a message's 41.

## Consequences

- A program that sends a message by a raw number outside WM_APP's range is refused, and declares the member.
- **The members themselves are sound only for their window's class** (finding 216): 1078 is one message to a rich edit control and another to a tooltip. The kinds
  are next (callback-lent-research §12).
- A memory the program lends outward for longer than a call is P4's `kept`, not this.
