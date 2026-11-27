# 0184 — A fragment is its package's

Date: 2026-11-27
Status: Accepted (the plan's item 3′, hamza 2026-11-26: "put the separate task in the plan"; the
plan approved, "go ahead with item 3′"). Amends target-system.md §8.1 (where fragments are found)
and [ADR 0166](0166-a-block-in-a-library-file-is-its-child.md) (the namespace a tree), and
completes [ADR 0025](0025-a-module-path-is-the-hosts.md) ("the file is the path") for a target's
fragments. **Built**: [fragments-2026-11-27](../../gauntlet/results/fragments-2026-11-27.md).

## Context

A program outside the repository using `io` and `sort` failed: "io.print-line is declared twice".
The same file inside the repository compiled. The library layer of a target is its fragments,
`provides T M { … }` in library files (target-system.md §8.1), and `loadProvides` found them by
walking each root of the search path whole, the program's own directory first. Every `.oro` file
under the program was read as a possible fragment. A copy of `lib/` anywhere below the source
(a worktree, a backup, a vendored copy) gave a second `provides go io`, glued with the first, and
every name of `io` was declared twice. Where that copy's syntax was older, the build was refused
naming a file the program never named. The layer was a function of the disk, not of the program.

## The derivation

1. **The namespace is a forest.** A module path is a node of a tree of paths (ADR 0166), and a
   file under a root r is the node its path relative to r names (ADR 0025, 0064). The trees are
   the packages, a path's first segment: `io`, `os`, `clock`.
2. **A fragment states a section of its module over a host.** For the sections of a module to
   be well defined, the set of fragments of M must be a function of M and the search path, as the
   module's file is: SearchPath(P) is the first root holding P.oro.
3. **Ownership.** A fragment `provides T M` in file F belongs to M iff F lies in M's package tree,
   pkg(F) = pkg(M). This is the least restriction that excludes a file another package owns. A
   library says what its own modules are on a host, and no other library's: the same rule that
   keeps a module from defining a name of Σ_L (defects-2026-10-26), stated for packages. It
   admits every fragment the library had: `lib/io/go.oro` (io), `lib/os/go.oro` (os/host), the
   book's `clock/go.oro`. A stricter rule, F a child of M, would refuse `lib/os/go.oro`, which is
   the os package speaking for its own `os/host`.
4. **Between roots, ▷.** Two roots may both hold package p (the program's own `io/` and lib's).
   The layers of a target are overridden between directories, the nearer winning (target-system.md
   §7.2), and so is a module's file. So the nearest root holding a fragment of p owns p, and the
   others' fragments of p are not read. Gluing them would declare each name twice, and choosing
   per name would mix two libraries.
5. **Judged before parsing.** pkg(F) is F's path, and pkg(M) is read off the fragment's header
   line, `provides T M {`, as `IsFragment` reads it. So a file out of its package is never parsed,
   and an old copy that no longer parses cannot refuse the program.

## Decision

1. `loadProvides` reads a fragment of M only from a file in M's package under its root, and the
   nearest root with a fragment of a package owns it (`filePackage`, `modulePackage`,
   `core.FragmentModules`).
2. A fragment out of its package is recorded (`Target.Misplaced`, `core.Env.Misplaced`) and named
   where its module is found unbound: "… provides it, but a fragment is read only in its module's
   package (ADR 0184): move it into M/, beside the program or in lib/."
3. tally's host module moves from `examples/tally/host-go.oro` providing `tally/host` (package
   `host-go`) to `examples/tally/tallyhost/{go,java}.oro` providing `tallyhost`, a name no library
   block takes (`host` met lib's `os/host` block in the unbound-module hint).

## Why not

- **Dedupe identical fragments** (⊔ is idempotent: a name declared twice alike glues to itself).
  That cures the exact copy but not an old one, whose different bodies conflict or do not parse,
  and the program would still be refused for a file it never named.
- **The child rule, F a child of M**: it refuses the os package's own `lib/os/go.oro` for
  `os/host`, a package speaking for its own module, which nothing in the algebra forbids.
- **Prune the walk by name** (`.git`, `node_modules`): a list of cases for a law.
- **Read fragments only of the packages the program uses**: the layer would then be a function of
  the program, and the walk would touch only those packages' folders. The target is loaded before
  the program and read once through `Library()`, so this needs the layer to be built lazily or from
  a closure of the program's `use` paths. It is recorded as owed with its measurement.

## Consequences

- A program outside the repository compiles beside a copy of `lib/`, on four targets.
- A program's own folder for a package overrides the library's instead of colliding with it.
- Chapter 18 shows the refusal for a misplaced fragment before the working form.
- The walk still reads every file's header lines under the program's directory: 41 s in a
  scratchpad holding seven worktrees, where HEAD failed after 31 s; inside the repository it is
  unchanged.
