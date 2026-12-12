# 0226. A target states its residues, its shift and its equalities; amends 0088

Date: 2026-12-12
Status: Accepted (by the algebra; plan item 6's first step, ADR 0083 item 1)

## Context

Since ADR 0088 and 0225 each target but the plain JVM states which host operation realizes each operation of the language. Five
things were still read off the name of a declaration:

1. **An operation's default form**, by a search over every declaration of the target (`plan.Spellings`). On windows `/` is stated as
   a term, guarded, whose instance the IR puts in its place; the search had `sdiv` ready, a partial operation, for any `/` a pass
   left unrealized.
2. **A fused operation's form**, by the suffix `-wrap`: JavaScript's `mul_wrap`.
3. **A word's rendering**, by the suffix `.decimal-word`.
4. **The shift and the mask of x / 2^k and x % 2^k** on a natural, by the spellings `>>`, `shr`, `sar`, `&`, `and`.
5. **The equality of each sort**, by the name `eq_KEY`.

## Decision

Each is stated, by what it is.

1. The printers read the statement: the first declaration's form and the checked one's, none where a term realizes the name.
2. **`realize OP = A, B wrap W checked C`**: W is **the residue's operation**, π ∘ op, where π reduces an integer to its
   representative in the signed window of the target's `repr wrap` bits. It holds on every operand, which a later realization does not,
   so it is its own clause and not one more in the list. Its result's set must be that window, and the loader asks it. A target whose
   operation wraps at the width itself (Go, the JVM, the LLVM family) states none. The IR records it as it records any choice, `via`.
3. `decimal` at the word is **a later realization by its domain**, `realize decimal = go.decimal, go.decimal_word`.
4. **`repr shift N by SHR, AND`**: on [0, 2^N) the target's shift is the floor by 2^k and its mask the remainder. The LLVM family
   states no `repr shift`, the rewrite being LLVM's own; its line had been read by nothing.
5. **Δ at a sort is a name the target realizes**, `realize eq_string = js.eq_string`, by a host operation or a definition of its own;
   a sort it states none of is the language's term (`lib/eq`). A host's set of its own keeps its companion's `eq_S` (ADR 0219).

## Why not

- **Write x / 2^k as the language's own `>>`**, whose realization the facts choose: the same function, and the choice is one of
  cost. JavaScript's `>>` on the whole word is `Math.floor(x / 2 ** k)`, slower than the quotient it would replace, so the rewrite
  must know where the host's shift is one instruction, which is what the line says.
- **The residue as a later realization**: a later one is chosen where the result is proven in its set, and a fused product's is not.
- **Equality's sorts as later realizations of `==`**, told apart by their parameters' sets: a table's and a map's are declared over
  `Any`, which holds an integer too, so the list would need the sorts beside the names, and the names say them.

## Consequences

- On Go, the browser and the LLVM family nothing is read off a declaration's name but a checked form's, in a program that names one.
- 0 of the corpus's compiles change.
