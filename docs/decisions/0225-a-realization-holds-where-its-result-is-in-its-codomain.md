# 0225. A realization holds where its operands and its result are in its declaration's sets; amends 0088

Date: 2026-12-12
Status: Accepted (by the algebra; plan item 5's step 2, realize-research §3)

## Context

A target states several host operations for one name of the language, `realize OP = A, B, …`, the first holding everywhere and
each later one chosen per instance where the facts prove its domain (ADR 0088 item 4). Every later realization stated so far is a
**restriction of the domain**: LLVM's `srem` is the remainder where the divisor is a positive constant, `udiv` the quotient on ℕ.
So the choice asked of an instance only whether its operands lie in the parameters' sets.

JavaScript's are not all of that kind. Its `&` takes two integers through ToInt32, and since ∧ descends to ℤ/2³², what it answers
is ToInt32(a ∧ b): **the operation followed by a reduction into S₃₂**. It is the and exactly where a ∧ b is in S₃₂, whatever its
operands. `(a & b) >>> 0` is ToUint32 of it, the and where the result is in U₃₂. While JavaScript was read by spelling a second
rule chose among them, by the declared result's set (`selectRealizations`, ADR 0083 item 2), and a target that states its
realizations was excused from it.

## Decision

**A host operation q : A → R realizes the language's operation at an instance where the operands' facts lie in A, its `where`
holds, and the result's fact lies in R.** The narrowest such is chosen, its parameters' and its result's widths counted together;
of two as narrow, the first stated.

For a host operation that is the language's on its domain the third condition is a theorem: op(x̄) = q(x̄) ∈ R. For one that is
the language's reduced into R, q = π_R ∘ op, it is the whole condition, π_R being the identity on R and nowhere else. One rule
says both, and the declaration already states what it needs, its result's set.

**JavaScript states its realizations** (`targets/js/realize.oro`), which the browser's layer glues: `&` is `js.and_s53`, the split
by 2³² that holds on the whole word, then `js.and` and `js.and_u32`; `|` and `⊕` likewise; `>>` is `js.sar`, then its two 32-bit
windows. The LLVM family's and Go's choices are unchanged: 0 of their compiles differ.

## Why not

- **Keep the second rule for JavaScript** beside the first: two choices of one thing, on one target read off names.
- **State the 32-bit windows as `where`s on the operands** (`js.and(a ∈ S₃₂, b ∈ S₃₂)`): true, and less than the host gives:
  `x & 255` is in the window for every x of the word, and it is the common case.
- **State the 32-bit operator first**, as the search found it: a first realization holds everywhere (ADR 0088), and this one does
  not. What the search did about it was to refuse a result no realization held; with the split first there is none.
- **A new word in the declaration**, `reduces into S₃₂`: the result's set says it.

## Consequences

- No operation of the language is found by spelling on Go, the browser or the LLVM family. The search and `opAlias` serve the plain
  JVM alone and go when it is archived. Still read off a declaration's name on every target: a fused operation's form (`mul_wrap`),
  a word's rendering (`decimal_word`), the shift and mask of a quotient by 2^k, and a sort's equality (`eq_string`), plan item 6's, stated since [ADR 0226](0226-a-target-states-its-residues-its-shift-and-its-equalities.md). `selectRealizations`, the second rule, served JavaScript alone and is deleted, with the IR text's
  bare realization name: a choice is `via NAME` on every target.
- **A first realization holds on the word**, so a constant outside the target's words is refused there (an operation's result
  outside them is the decision's to refuse): the second
  rule's refusal by the operands had caught one such operand, a pass's own constant past the word (randombits-2026-12-12), which
  printed was a wrong answer.
- Under `-checked`, an operation whose result is proven only after its operands are trapped keeps the form its facts give.
