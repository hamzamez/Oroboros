# 0163 — A list of C strings is a prefix code's concatenation, and its parts are ker ν ∩ λ⁻¹(true)

Date: 2026-11-24
Status: Accepted (hamza, 2026-11-24: "go ahead. always mathematical and algebraic, and where the algebra
points to something better, don't ignore it", on the open dialog's filter). Amends
[ADR 0091](0091-a-c-string-is-the-kernel-of-the-nul-homomorphism.md)'s planned list of C strings, and
applies [ADR 0136](0136-a-struct-field-is-a-value-and-its-pointer-is-the-layouts.md)'s law to it.
Built ([cstrings](../../gauntlet/results/cstrings-2026-11-24.md)). Its word `nonempty(s)` is `s != ""` since
2026-11-30 ([ADR 0191](0191-what-a-call-is-lent-is-a-formula.md) item 6).

## Context

TinyRetroPad's open dialog passes `lpstrFilter`, `"All Files",0,"*.*",0,0`: Win32's double-NUL list
(C's `PCZZSTR`, `_NullNull_terminated_`), here of (description, pattern) pairs. The same format is
`SHFILEOPSTRUCTA`'s `pFrom`, `REG_MULTI_SZ` and an environment block. strings.md §9 planned it as
"the list of C strings, (B\*₀)\* → bytes, s₁ 0 … sₙ 0 0".

## The derivation

1. **The field holds the value, and the pointer is the layout's** (ADR 0136). The filter's value is
   the list of pairs; the double-NUL string is its representation. So the record's field is
   `lpstrFilter ∈ Array((String, String))`, and `pFrom ∈ Array(String)`.
2. **The encoding.** E(s₁, …, sₙ) = s₁·0 ⋯ sₙ·0, then the table's own trailing 0 (llvm.md §4); a
   tuple's components are flattened in order. **Theorem.** C = {s·0 : s ∈ (Σ ∖ {0})⁺} is a prefix
   code: each codeword ends in its only NUL, so none is a proper prefix of another. A prefix code
   generates a free submonoid (every prefix code is a code: Berstel, Perrin and Reutenauer, *Codes and
   Automata*, ch. 2),
   so E is injective on lists, and a C reader decodes it from the left, each part to its NUL,
   stopping at the first empty part, the second NUL in a row, since no codeword begins with 0.
3. **ADR 0091's plan was not injective.** With parts in (B\*₀)\*, the empty string allowed: [] and
   [ε] both encode as the one NUL, and [a, ε, b] reads back as [a]. A part must be non-empty.
4. **Non-empty is the same algebra as NUL-free.** By the free monoid's universal property a
   homomorphism Σ\* → (𝔹, ∨, false) is fixed by the set G ⊆ Σ of generators it sends to true:
   h_G(s) = "s holds a scalar of G". ν = h_{U+0000}, and `nulfree` is ¬ν (ADR 0091); λ = h_Σ, true
   exactly on a non-empty string, is `nonempty`. A part is in ker ν ∩ λ⁻¹(true), the conjunction of
   two homomorphisms into one monoid, each decided on the term as ν is: a literal by its scalars,
   `a ++ b` by h(a) ∨ h(b), `string_of(c)` by the facts on c, `if` by both arms, a read of a literal
   table by each of its entries (their join, the n-way choice of the book's finding 101), and
   anything else by a guard.
5. **The image is a regular language**, E((Σ∖0)⁺\*) = ((Σ∖0)⁺0)\*, recognized by a finite monoid as
   ker ν and valid UTF-8 are (ADR 0112). It is the theorem behind the encoding, not a set a program
   writes: the program writes the list.
6. **The empty list is NULL's meaning.** E() is the one NUL, which a reader reads as no part at all:
   "no filter". The field needs no `Option`.
7. **A `const char *` field round-trips as the identity.** `LPCSTR` is the host's promise not to
   write through the pointer, so after an `inout` call the field is the value written, not read back:
   a C string or a list of them, read back, would be ADR 0091's C string into ours, which nothing
   needs here.

## Decision

1. **`nonempty(s)` is a word of Σ_L**, λ, total and pure: Go `len(s) > 0`, the JVM `!s.isEmpty()`,
   JavaScript `s.length > 0`, windows its UTF-8's length (`lang.not_empty`). Decided by structure at
   a `where`, as `nulfree` is (strings.md §9), and both by one procedure, h_G on the term.
2. **A struct field whose set is a table of strings, or of tuples of strings, is a list of C
   strings**: `const char *` to E(t), the call's term, each part claimed
   `nulfree(s) && nonempty(s)`.
3. **A `const char *` field is not read back** after an `inout` call.
4. OPENFILENAMEA's `lpstrFilter ∈ Array((String, String))`; SHFILEOPSTRUCTA and SHFileOperationA
   declared with `pFrom ∈ Array(String)`.

## Why not

- **A string with embedded NULs as the field**, `"All Files\u{0}*.*\u{0}"`, its set the regular
  language E's image: the representation in the place of the value (ADR 0136), and a regular
  expression notation J does not have, needed only to state an image the encoding already proves.
- **ADR 0091's (B\*₀)\***: not injective (derivation 3).
- **A list of non-empty strings as a new set**, `{s ∈ String : nulfree(s) ∧ s ≠ ""}`: the language
  has no string equality (strings.md §4), and λ is the homomorphism that equality would be used to
  state; a word of Σ_L each target realizes in one expression.
- **`Option(Array(…))` for a filter that may be NULL**: the empty list already means it.
- **The encoding as a J definition in a header module**: the layout derives it from the field's set,
  as it derives a C string's `s + 8` from `String`, so every list field has it without a declaration
  naming it.

## Consequences

- strings.md §9 states λ and the list; inventory.md lists `nonempty`.
- A list read back from a host (an environment block, `REG_MULTI_SZ` from the registry) is ADR
  0091's C string into ours, not built.
- The encoding's loop runs at each call; a literal list is not folded at compile time (owed).
- An empty literal list, `array {}`, is refused today: its reads reach the claim through the cell's
  binding, where the decision does not see the table, so the vacuous join over no entries (built,
  sound) is not reached. Owed.
