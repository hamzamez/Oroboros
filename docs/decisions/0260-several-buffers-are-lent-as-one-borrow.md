# ADR 0260: Several buffers are lent as one borrow

Status: Accepted (2026-12-20, by the algebra of ADR 0171, which hamza decided; the not-built entry's trigger, a program: `examples/os/dups.oro`). Extends [ADR 0171](0171-a-buffer-written-in-an-ordered-hosts-lambda-is-lent-to-the-call.md).

## Context

A λ an ordered host applies during a call may write a buffer of the caller's: the call is a borrow, B ⊗ X → B ⊗ R, of the operation's lending variant F#lend, the buffer lent to it and handed back (ADR 0171). A λ that wrote two
was refused, "writes two buffers: not built". `dups`, the files of a tree that are the same, writes two as it walks: each file's path and its size.

## Decision

**B₁ ⊗ … ⊗ Bₙ is one borrow.** The monoidal product of buffers is a buffer's object, so a λ that writes n of them is λ_S : B₁ ⊗ … ⊗ Bₙ ⊗ A → B₁ ⊗ … ⊗ Bₙ ⊗ R, and the call the left fold of it, as for one.

1. A host operation with one callback under an ordered claim has variants F#lend, F#lend2 … F#lend4: lent its buffers after its own arguments, handing them back as its first results, in the order of the places the λ writes.
2. The λ's last n parameters are the buffers, and each exit hands their versions back first. Each is its own loop variable to the analyses, its fixpoint b′ of its own.
3. A table of tuples, several columns of one place, is still refused: one column a buffer.

## Why not

- **The buffers packed into one table of pairs**: it is the same product, held as two columns, and the refusal was of a table of more than one column too; lending columns would be the same work with a second meaning to keep.
- **The second table written after the walk**, a size asked of each path again: a system call a file, where the walk had the size in hand, and the language's limit paid by the program.
- **Any n**: four covers the programs there are, and each variant is a declaration of the target's.
