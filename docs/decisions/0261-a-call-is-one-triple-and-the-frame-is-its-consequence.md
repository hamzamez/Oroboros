# 0261 — A call is one triple, and the frame is its consequence

Date: 2026-12-21
Status: Accepted (hamza, 2026-12-21: "what does the algebra say? … if it is better to build the whole thing now, why wait?", then "I agree to 1 to 6"). Completes [0084](0084-an-address-is-an-integer-and-ownership-is-a-view.md) item 6 and
[0191](0191-what-a-call-is-lent-is-a-formula.md) items 1 and 3; **reverses [0256](0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md) item 3**. **Item 1 built** ([signature](../../gauntlet/results/signature-2026-12-21.md)); **items 2 to 5** ([frame](../../gauntlet/results/frame-2026-12-22.md), [given](../../gauntlet/results/given-2026-12-22.md), [ended](../../gauntlet/results/ended-2026-12-22.md)), but for a read moved past a call, which still asks `pure`; **item 6 built** ([lock](../../gauntlet/results/lock-2026-12-22.md)), by the formulas (hamza, 2026-12-22).

## Context

What a call does with the memory it is given is asked in four places, and each has an answer of its own: a window's end (`ir/window.go`, the connection graph), what is known of an object (`ir/epoch.go`, every impure call changes every object), a read a printer moves (`ir/plan`, any effect stops it),
and a table's release (`ir/modes.go`, from the types). Two contradict each other: of a declaration that does not say whether a call keeps a table, the window's rule says it may, and release's says it does not wherever the call answers no table. No declaration shipped makes that a wrong answer
(the one address a call answers of a table it is lent, `lstrcpynA`'s, is taken by no call); the next one may.

Two correct programs are refused for want of the rule the four share ([memory-state](../memory-state.md) §3, §5): `occur`, whose index is forgotten at the first line it prints, and `packet`, whose length, written first, is forgotten when its body is written after it.

## Decision

1. **A call is one triple, {P} r̄ = f(x̄) {Q}, and is read as one signature.** Of each parameter with memory it says two things, whether the call may write it and whether it may keep it (a part of it held by the host, or by an answer, after the call); of each answer, whether its memory is new.
   The two are a product of two orders of two elements, and **what a declaration leaves unsaid is the top of it: written and kept**, so that a claim forgotten refuses or leaks and never lies.

   | said | may write | may keep |
   |---|---|---|
   | nothing | yes | yes |
   | `x' == x` | no | yes |
   | `x' ↦ _` | yes | no |
   | both | no | no |
   | `linear`, `inout` | yes | no |
   | `inout kept` | yes | yes |
   | `pure` | no | by an answer alone, unless `x' ↦ _` |

   The modes are written as they are and mean these rows. Every reader reads the signature, and none a flag.
2. **The frame rule is asked once.** {P} f {Q} gives {P ∗ R} f {Q ∗ R}: what a call cannot reach is after it as it was. *Can reach* is over-approximated by the connection graph (0191 item 3), whose components each have a version; a call begins a new version of the components it touches, and an owner that may
   be anyone's is touched by every impure call. A window ends, a fact of an object is lost, and a read may not be moved past a call, at one thing: a new version of what it reads.
3. **Of a program's own buffer the parts are ranges.** What writes b only at indices of [lo, hi) leaves every fact of b outside it: a segment lent, or a loop whose stores are all proven inside. The disjointness is Presburger's (0084 item 2).
4. **`x ↦ _` is a claim of any function**, not of a host declaration alone: `ensure r ↦ _`, the answer is new, and `ensure x' ↦ _`, x is given back and no part of it kept. Of a host's it is believed; of a program's it is decided at its definition, as every claim of a result is (0072).
5. **A fact lost says at what**: a refusal that rests on a fact a call or a write ended names it.
6. **A view lent until a named call** (0084 item 13, `GlobalLock` to `GlobalUnlock`) is a row of the signature and no new pass. If it needs notation, that is hamza's first.

## Why not

- **The graph applied to the epochs alone**, the first proposal: a third reader with the window's answer copied into it. flexibility-research §9.3: what is known is contributed to, and no new place answers the same question.
- **An object a value for each state, in the IR**, 0256's "right shape": the version *is* that value's name, and it is a function of the IR, so it is computed beside it and no pass that asks nothing of memory changes. It would go in the text if a printer needed what it cannot compute.
- **The default of a C parameter "lent for the call"** (0084 item 9 read alone): right of most of Win32, and a claim nobody made. The declaration says it, once, where the prototype was read.
- **`∗` written in a header**: two modes say it (`mix(b[0:4], b[3:7])` is refused today). Where no mode does, a list in a table, it stands in the clauses of a set defined by induction, which the logic has not; a research note first.

## Consequences

- Some declarations owe `x' ↦ _`, found by the compiler, each read off its host's source.
- Facts survive calls they did not, so programs are accepted that were refused, and a test proven true is no longer run: emitted text may change, and each change is judged.
- The versions are flow-insensitive in who is connected and flow-sensitive in when. An object joined late is joined from the start.
