# 0168 — A buffer holding a C string is one, and an ∃ is decided by a witness

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-24: "plan approved, go ahead. always mathematical and algebraic, if
the algebra leads somewhere better follow it", on [assessment-2026-11-24b](../assessment-2026-11-24b.md)
§5 item 3, whose text was "the C string from Win32 into a `String`"). The algebra led elsewhere, and
this ADR records where and why. Amends [ADR 0091](0091-a-c-string-is-the-kernel-of-the-nul-homomorphism.md)'s
"a C string returned or filled by Win32, decoded … into the kernel", and extends
[ADR 0145](0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)'s procedure with
two rules. Built ([trpload](../../gauntlet/results/trpload-2026-11-25.md)).

## Context

TinyRetroPad's LoadStartupFile opens the path its Open dialog wrote into a 128-byte buffer:
`CreateFileA(CmdFile, …)`. In J the dialog answers that buffer, `Option(Array(0..255))`
([trpdialogs](../../gauntlet/results/trpdialogs-2026-11-24.md)), and `CreateFileA`'s path is
`p ∈ String where nulfree(p)` (ADR 0091). The plan said to decode the buffer into a `String`.

## The derivation

1. **What a C-string parameter takes is K = (B ∖ {0})***, the bytes before the first NUL, read at an
   address. The language's `String` is Σ*, Unicode scalars, and reaches K by e_S(s) = enc(s), defined
   where ¬ν(s): that is ADR 0091.
2. **A byte table holding a 0 reaches K too**, by e_B(b) = b[0, μ(b)), μ(b) = min{i : b[i] = 0},
   defined exactly on {b : ∃ i ∈ 0..len(b)−1 : b[i] = 0}. On the LLVM layer a table and a string
   cross a C call alike, the address after the length (llvm.md §4, `cstr` and `elems`), so e_B is
   the identity on the address: no copy, no scan.
3. **The decode the plan named is dec ∘ e_B into Σ*, and it is partial** (bytes need not be UTF-8).
   Followed by e_S to reach Windows again, the round trip enc ∘ dec is the identity on valid UTF-8 and
   undefined off it, where e_B alone is total. TinyRetroPad's path goes to `CreateFileA` and its text
   to `SetWindowTextA`, Windows to Windows: neither ever needs Σ*. So the better design is e_B, and
   the decode waits on a program that uses Windows' text as text.
4. **So a C-string parameter's domain is the union of e_S's and e_B's**, two sets with two
   representations. A residual is monomorphic, so the union is resolved per call by the argument's
   sort: each C declaration has a derived variant per subset of its C-string parameters given tables,
   the parameter's set `Array(0..255)` and its `nulfree(p)` replaced by `∃ i ∈ 0..len(p)-1 : p[i] == 0`.
   This is ADR 0132's derived variant, chosen by a sort where ADR 0132's is chosen by a form.
5. **The `∃` is the logic's, and needs two rules the procedure lacked.**
   - *An ∃ in Γ in positive position is a fresh constant* (Skolem's normal form): Γ, A ⇒ ∃x φ ⊢ ψ iff
     Γ, A ⇒ φ(c) ⊢ ψ, c fresh, through conjunctions and an implication's consequent, never under a ∀
     or an antecedent.
   - *An ∃ goal holds by a witness* (Herbrand): Γ ⊢ ∃ x ∈ S : ψ if Γ ⊢ t ∈ S ∧ ψ(t) for some t of the
     index set (the reads' indices, so a Skolem constant, and the ends of S). Sound, and incomplete in
     the same way Theorem A's instantiation is.
6. **Where the 0 comes from.** GetWindowTextA's promise `r > 0 ⇒ b[r] == 0` gives the witness r.
   GetOpenFileNameA's is a promise about its struct's field after the call: OPENFILENAMEA's nMaxFile
   says the buffer must hold the path "including the terminating NULL character", and a buffer too
   small is a failure, so `r != 0 ⇒ ∃ i ∈ 0..len(o.lpstrFile) - 1 : o.lpstrFile[i] == 0`, assumed where
   the program reads the field back, the projection renamed to that read's binder. And a program's own
   store, `t[got] := 0`, is a witness of its own.
7. **A C function's result is its C type's whole value set** (ADR 0126), a theorem of the prototype,
   checked against the SDK's. The refinement layer assumed it only of pure operations; an impure
   call's let-bound result now has it, GetFileSize's count 0..2³²−1, which the read's segment owes.

## Decision

1. A C declaration's C-string parameter `p ∈ String where nulfree(p)` takes a byte table holding a 0:
   the call is the derived variant `F#nulM` (M the mask of table arguments), its parameter
   `Array(0..255)`, its obligation `∃ i ∈ 0..len(p) - 1 : p[i] == 0`. The loader derives the variants
   (`emit/cstrbuf.go`), and the pipeline chooses them by the checker's typing of the residual
   (`CStringBuffers`), before the check and the obligations.
2. A host `where` holding a quantifier is decided by the logic, as an `assert` is.
3. The logic Skolemizes a hypothesis's positive ∃ and proves an ∃ goal by a witness from the index
   set and the set's ends.
4. A host `ensure` may speak of an `inout` struct's field, `o.f`; it is assumed where the program reads
   that field after the call. GetOpenFileNameA and GetSaveFileNameA promise their path's 0, with the
   page's sentence in host-ensures-evidence.txt.
5. An impure C call's let-bound integer result is in its C type's set.
6. The refusal names the declaration, the argument and the parameter's own obligation, not the
   residual's binder.

## Why not

- **Decode into a `String`, as planned**: partial where e_B is total, a copy and a scan where e_B has
  neither, and no program here uses the text as text. It stays the trigger-gated item it was.
- **A second declaration per representation** (`CreateFileA_buf`): every C-string parameter in every
  header twice, and a declaration that is no longer its prototype's one reading. The variant is
  derived, as ADR 0132's segments are.
- **A set name `CString` in the checker**: ADR 0091 rejected a sort with subtyping on strings; here no
  subtyping is needed, because the union is resolved per call, statically.
- **`nulfree` decided by the argument's sort inside the refinement layer**: that layer has no sorts,
  and `nulfree` of a table would mean its opposite (no 0 against a 0).
- **A conversion the program writes, `cstr(b)`**: it would be the identity on the address plus nothing,
  the identity ADR 0091 refused to name for strings.
- **Choosing the variant in the reducer**: the argument's sort is not known before the residual is
  typed (a field read back, a block's frozen buffer).
- **Keying the choice by the call's node**: the checker opens each binder into a copy, so a node under
  a binder is a copy's; a name's node survives opening, so each candidate call gets a head of its own
  and the choice is keyed by that (CLAUDE.md's lesson on term pointers).

## Consequences

- TinyRetroPad's LoadStartupFile is J (`examples/trp/file.oro`), on both triples, and its composition
  with PickOpenFile builds; the window's text goes back to Windows as a file's name (the book's §19.9).
- Every Win32 declaration with a C-string parameter takes a buffer with no change to its text.
- The decode into `String`, `dec ∘ e_B`, waits on a program using Windows' text as text.
