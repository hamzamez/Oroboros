# fragments: a fragment is its package's

2026-11-27. The plan of [assessment-2026-11-26](../../docs/assessment-2026-11-26.md) §5, item 3′
(hamza, 2026-11-26: "put the separate task in the plan"). [ADR 0184](../../docs/decisions/0184-a-fragment-is-its-packages.md).
Time limit: half a working session, met.

## What was built

1. **The ownership law** (`emit/target.go`'s `loadProvides`). A fragment `provides T M` is read
   only from a file in M's package (its path's first segment) under its root, and the nearest
   root with a fragment of a package owns it. The test is made on the file's path and its header
   lines (`core.FragmentModules`) before any parse.
2. **A misplaced fragment named** (`Target.Misplaced`, `core.Env.Misplaced`, `core/reduce.go`'s
   unbound-module message). The message names its file and the folder it belongs in.
3. **tally's host module in its folder**: `examples/tally/tallyhost/{go,java}.oro` providing `tallyhost`,
   where `host-go.oro` provided `tally/host` from package `host-go`. The tooling test's copy keeps
   each source's place relative to the entry (`gauntlet/stdlib/tooling_test.go`).
4. **The book**: chapter 18 §18.3 shows the refusal for a fragment in another folder before the
   working form, and target-system.md §8.1 states the law.

## What was measured

- A program in a scratch folder holding a copy of `lib/` (`copy/lib/io/go.oro`) compiles on Go,
  JavaScript, the JVM and windows. At 0c693bcb it was refused, "io.print-line is declared twice".
- A program in the session's scratchpad, which holds seven stale worktrees, each with a `lib/`,
  reaches its own refusal (`0.5 + 0.5` is N where `Int` is required) in 41 s. At 0c693bcb it was
  refused after 31 s at the first stale copy that did not parse.
- `TestAFragmentIsItsPackages`:
  - a copy of the library beside the program is no fragment of `m`, and is recorded as
    misplaced;
  - under the planted fault, every fragment read wherever it lies, `m.f` is declared twice;
  - the program's own `m/` overrides the library's.
- tally on Go and the JVM, through its generated declarations: the four acceptance runs pass
  (`TestAcceptanceProgramsRun/tally-*`).
- Chapters 4 and 18: 72 and 44 blocks hold.
- Inside the repository, `count` on Go compiles in 172–258 ms at 0c693bcb, against 176–202 ms
  now, alternated.

## What failed first

- **The first reproduction compiled**: `use io` and `use sort` from a scratch folder worked. The
  failure needs another `lib/` under the program's directory, which the recorded runs had (the
  scratchpad's worktrees). It was found by reading every recorded instance of the message,
  whose paths named `scratchpad\w37\lib\io\go.oro`.
- **A layer of misplaced fragments only stood in for a target**: the first version let a
  library layer holding nothing but misplaced records become the target where none was found.
  The records are now collected apart and joined to the target at the end.
- **`host` was a misleading name**: on JavaScript and windows, where tally has no fragment, the
  unbound-module hint read `use host` as lib's block `os/host` and suggested `use os/host`. The
  module is `tallyhost`.
- **`TestALibraryMayProvideANative` wrote its fragment out of its package**: `lib/words-go.oro`
  providing `std/words`, package `words-go`. It now writes `lib/std/words-go.oro`.
- **The tooling test flattened tally's sources** (`filepath.Base`), so `tallyhost/go.oro` landed as
  `go.oro` in package `go`. The copy keeps their places.

## Paid and bought

| | |
|---|---|
| compile time | inside the repository unchanged within the noise (`count` 176–202 ms against 172–258); a program in a large folder still reads every file's header lines (41 s in the scratchpad), owed below |
| run time | none |
| code size | none |
| proofs | read off the full check |
| refusals changed | tally's two fragment files renamed (their "a target fragment" refusals now at `tallyhost/go.oro` and `tallyhost/java.oro`); a misplaced fragment's module names it |
| compiler lines | `emit/target.go` +101 −2, `core/source.go` +14, `core/reduce.go` +13; the test 42 |
| language lines | none: tally's two files moved, its module renamed `tallyhost` |
| emitted text changed | none expected; read off the full check |
| rules made less general | a fragment outside its module's package is no longer read: no fragment in the repository was one but tally's, moved |
| owed | the library layer from the program's packages, so the walk touches only the packages the program uses |

## What was not built

- **The layer as a function of the program** (ADR 0184's last "Why not"): the target is loaded
  before the program and read once through `Library()`. Reading only the used packages' folders
  needs the layer built lazily, or the closure of the program's `use` paths computed before the
  target.
