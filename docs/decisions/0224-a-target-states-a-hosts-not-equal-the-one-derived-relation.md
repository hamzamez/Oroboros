# 0224. A target states a host's ≠, the one derived relation; amends 0088

Date: 2026-12-11
Status: Accepted (by the algebra; plan item 5's step 1, realize-research §4)

## Context

On a target that states its realizations (ADR 0088), the compiler reads a host operation as one of the language's only by a
statement, `realize OP = A, …`, never by the host's name (ADR 0089). The names a target may state are Σ_L's. The language
has no ≠ of its own: `a != b` is D's `!(a == b)`, and a program on a stating target writes the host's own, `llvm.ne` or
`go.!=`, when it wants it. Nothing could state it, so a guard by the host's ≠ gave its arm no fact, and the IR's own
verifier refused a correct program in its own words: `if llvm.ne(d, 0) { a / d } else { 0 }` on windows, "IR_P does not
verify … π states %1 ne %2, which its arm's guard does not imply". On Go and the browser, not stating yet, the spelling
search read `!=` as ≠, and their statements would lose it (realize-research: `shortcircuit-go` refused).

## Decision

**`!=` is a name a target may realize**, `realize `!=` = llvm.ne`, and it denotes ≠ = ¬ ∘ =, the one relation derived from a
language operation that hosts declare as an operation of their own. The IR reads a host operation stated for it as ONe, the
relation it has always had (its intervals, its doubles, its printers). Nothing else is added: `<`'s converses and negations
are Σ_L's `>`, `>=`, `<=` already, and a host operation that is none of the language's stays read by no statement.

## Why not

- **`!=` in Σ_L**: the language would hold two names for one relation, against ADR 0017 and 0186 (≠ is D's `!` of `=`), and
  every target would have to realize it.
- **Reading the host's ≠ off its name** (`opAlias`): the spelling ADR 0088 removed, which is how `sdiv`'s neighbour
  could be taken for `/`.
- **Refusing a host's ≠ in a guard, with its reason**: the program is correct and the fact is its host's meaning.

## Consequences

- windows' programs guarded by `llvm.ne` prove what `!(a == b)` proves.
- Go's and the browser's statements (plan item 5) state their `!=` beside `=`, and no fact is lost when they do.
