# 0175 — A callback's tables are its arrow's sets: `elems(a)` and `calls 0..len(a)`

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "Agreed to all, go ahead", on the words audit's second pass,
[words-audit.md](../words-audit.md) §6.5 item 1). **Reverses [ADR 0172](0172-a-callback-over-a-table-is-a-fold-over-a-prefix-of-it.md)'s
spelling**, `f ∈ Q over a`; its derivation and its analysis stand. **Built**
([arrow](../../gauntlet/results/arrow-2026-11-25.md)).

## Context

ADR 0172 wrote a host's promise that its j-th call is on a(j), j in a prefix of a's domain, as a
new word after a callback parameter, `over a`. Its "Why not" rejected the note's `elems(a)` on the
grounds that a named claim (`NumAct`, shared by four hosts) cannot name a declaration's a. But j.md
§2.4 already decides another place for it: the arrow as a binder's set, in a telescope where a
binder's set names the binders before it (ADR 0062 item 2, ADR 0066 item 4), `cmp ∈ fn(a ∈
elems(x), b ∈ elems(x)) (Int) pure`. Written at the parameter, the arrow names a.

## The derivation

1. What the analysis reads of `over a` is two facts: each claim parameter is an element of a
   (its seed, the table's element interval; the refinement layer's element bounds), and the count
   is at most len(a) (the trip bound B). `over` also said the j-th call is on a(j) in order, and
   for two tables the pairing of a(j) with b(j), which no analysis reads.
2. Each fact is a set in the decided arrow: `x ∈ elems(a)`, elems(a) = {a(k) : k ∈ 0..len(a) − 1},
   the image of a; and `calls 0..len(a)`, ADR 0143's count K with its upper end a term over an
   earlier binder, a usage in 𝕌 whose ends are terms (bounded linear logic's grade).
3. So `over` was a second spelling of the arrow (the words audit's R1), and separates the two
   facts it fused: the elements and the count are independent claims, which EqualFunc's two tables
   and one count show (`x ∈ elems(a), y ∈ elems(b)`, `calls 0..len(a)`).

## Decision

1. **A host declaration's callback parameter may be an arrow**, `f ∈ fn(x ∈ S, …) (R) markers`, a
   claim of its own named after its declaration and parameter (`js/Array.forEach~f`, `~` an IR identifier's character and no J name's), declared
   beside the signature.
2. **`x ∈ elems(a)`**, a an earlier binder: the claim parameter's set is a's element set (Array(S)'s
   S; a host table type's, `Int`), and the parameter is recorded as a's element, the loader's
   `(over i k…)` with k −1 where a parameter is no table's.
3. **`calls 0..len(a)`**: the count's default lower end and a's length its bound, the loader's
   `(calls-len i k…)`; another lower end is refused until a host promises one.
4. **`over` is refused**, naming the arrow; `Prim.Over` and `Prim.CallsLen` carry the two facts,
   and B is the least length of the count's tables.
5. Each marker has its host's sentence: `elems(a)` and `calls 0..len(a)` rows in
   callbacks-hosts-evidence.txt, the sentences `over`'s rows had.

## Why not

- **`over a`** (ADR 0172): a second spelling of a decided form, and one that fused two facts.
- **`elems(a)` on a named claim**: the claim cannot name a; at the parameter it can, which is the
  telescope's point.
- **The ordering and the pairing kept as a word**: no analysis reads them; a host promising more
  than its elements and its count (a comparator's pairs, say) will ask for a set that states it.

## Consequences

- JavaScript's forEach, some, every and findIndex, the JVM's forEachOrdered and Go's EqualFunc are
  written in the arrow; their named claims `NumAct`, `NumPred`, `LongAct` and `IntEq` go.
- Every program's emitted text is unchanged, and the book's §18.6 shows the arrow.
- A program's own definition taking an arrow at a parameter, `fn by(t, c ∈ fn(…) …)`, is j.md's
  too and not built here; ADR 0173's comparator law is the first that would ask.
