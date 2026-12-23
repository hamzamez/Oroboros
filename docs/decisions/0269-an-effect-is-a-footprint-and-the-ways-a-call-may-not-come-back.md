# 0269 — An effect is a footprint and the ways a call may not come back, computed once

Date: 2026-12-22
Status: Accepted (hamza, 2026-12-22: "yes I agree to all three"), on [effects-research](../effects-research.md). **Built** ([effect](../../gauntlet/results/effect-2026-12-23.md)): the ways a call may not come back, found once of the IR, and the trees' effect held to be no less by a test of every program; the footprint's places, and item 5's report ([orderreport](../../gauntlet/results/orderreport-2026-12-23.md)). Extends [0010](0010-effects-as-structural-rules.md)'s one bit and [0261](0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md)'s triple, the world an argument every call has.

## Context

Eleven walks of the compiler each ask whether something does anything, by rules that differ. A λ that may `abandon` is refused under a host that promises no order of its calls, and one that may never end is accepted there. [0267](0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md) needs two more readers.

## Decision

1. **An effect is (φ, o)**: φ the places read and written, the parts of the world among them; o a subset of *abandons*, *endless*, *waits*. Both are joined by union, bottom up over the definitions, once. A λ's is its call's; what a scope makes is not seen outside it; a process masks *abandons*.
2. **Every reader is a condition on it** (effects-research §3). The old rules are replaced one at a time, each its own commit with the emitted text compared, and one that answers differently is a finding.
3. **A λ that may not end is refused under a host that promises no order**, as one that may `abandon` is.
4. **A step on a shared cell calls the language's operations, the program's definitions, and `pure` host functions, and no other**, until a program needs more.
5. **`oro check` names the calls whose order may matter**, and the place: *"line 6: requests may call hit(n) in any order, and what each is answered depends on it"*. No program writes an effect.

## Why not

- **Effects in headers** (Koka's rows): a program would write what the compiler finds.
- **Labels, `console`, `clock`, `net`**: each a promise of its own, where a place needs no law but Bernstein's.
- **The order kept in the effect** (Gordon's quantales): no reader asks which came first.
- **Two more walks beside the eleven**: a twelfth and a thirteenth answer to one question.
- **A word now for "this host call comes back"**: item 4 refuses a step that logs, which returns what to log and lets its caller do it. The word is chosen when a program cannot.

## Consequences

- Programs newly refused by item 3 are counted before it is turned on; compile time is measured with the first reader.
- `window` and `console` (0264) stay, complete because a console is written only through a handle some call gives: a test over the declarations asks that every such call is named.
- Benton, Kennedy, Hofmann and Beringer's conditions (2006) are read and compared with effects-research §3 before the first step.
