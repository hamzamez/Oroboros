# 0166 — A block in a library file is the file's child, and a path names one module

Date: 2026-11-24
Status: Accepted (hamza, 2026-11-24: "build it now. always mathematical and algebraic", on the book's
§4.6, asking whether `use holder.inner` could reach a block in a library file). Builds
[ADR 0064](0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md) item 1's "a child
module … nested" for a program's library files, where the loader had refused every block. Built
([childmod](../../gauntlet/results/childmod-2026-11-24.md)).

## Context

A file reached by `use` holding `module inner { … }` was refused: named absolutely, the block made
`use inner` resolve only after something else had read `holder.oro`, a name's meaning depending on
load order (core/reduce.go, `TestALibraryFileIsOneModule`). hamza asked for `use holder.inner`.

## The derivation

1. **`.` is a member, `/` a path's segment** (the book's §4.2): `holder.inner` is the definition
   `inner` of `holder`, and a module is no member. With `.` meaning both, `a.b` would not say which.
2. **Paths are a tree**, Seg* under the prefix order (ADR 0025), and a file is a node of it. A block
   in the file of P is then the child P/X, one level down, exactly where a file `P/X.oro` would be.
   The block's name is relative to its file, and `use P/X` names the file to read: no load order.
3. **A path names one module.** The map from paths to modules is a function only if no path is both a
   file `P/X.oro` and a block X of `P.oro`; that is decidable at resolution, from either side, and
   refused naming both.
4. **The entry file has no path** (a program is no module, ADR 0025), so its blocks stay absolute, and
   a `use` path stays absolute everywhere: a block reaches its sibling by `use P/Y`.

## Decision

1. A block `module X { … }` in a library file P is the module P/X.
2. `use P/X` reads `P/X.oro`, or failing that `P.oro`'s block X; reading `P.oro` loads the file
   whole, its own module and its children.
3. A path both a file and a block is refused, naming both.
4. A bare `use X` that matches no file, where a loaded file holds a block X, is refused at its first
   use saying `write use P/X`.

## Why not

- **`use holder.inner`**: derivation 1; it would make `.` ambiguous everywhere.
- **The block absolute, as before**: the load-order dependence the refusal existed to prevent.
- **Keep refusing every block in a library**: ADR 0064 item 1 decided children nested, and target
  files already nest them (a type's companion, `go/encoding/hex/InvalidByteError`); the refusal was a
  stricter rule than the decision, for the absolute reading's sake.
- **The file preferred silently when both exist**: a path then means whichever the loader tried
  first, the defect of the absolute reading again.

## Consequences

- The book's §4.6 teaches a library's block as its child, the refusal of the bare name first.
- `TestAChildModuleIsABlockOfItsParent` replaces `TestALibraryFileIsOneModule`, with three faults.
