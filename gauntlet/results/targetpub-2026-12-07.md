# A target module's interface is what it marks `pub` (plan item 10, set-aside-2026-12-07 item 1)

Date: 2026-12-07. hamza: "I like pub better it is consistent". A target module had no interface: every declaration in it
was every program's, so Win32's raw calls with a protocol (a search open until FindClose, a block freed once) could not be
made the target's own. ADR 0078's rule now holds for every module, whatever its layer.

## The algebra

A module is a theory, and an importer sees its reduct to the interface I ⊆ Σ (ADR 0021, 0078). A target's own definition
is a theorem of its theory, and the operations it uses are symbols of Σ, not of I. Hiding them restricts the signature
morphism into the program, and the target's definitions, inside the theory, still see all of Σ. Which side is written is
Parnas's answer, the one ADR 0078 took for programs: the interface is the decision, and the secrets are the default.

Why a protocol makes a symbol private (set-aside §1.1): "f is an open search" holds after FindFirstFileA and stops after
FindClose. The logic's facts are true for good, and the memory model's linearity is built for tables. The target's scope
keeps the protocol by construction. Hiding the raw calls is the cheap sound answer; linear handles are the derivation for
when a program must hold one.

## Built

- **The reader** (`core/jreadtarget.go`): `pub` before a declaration in a `module` or `provides` block. It emits
  `(pub NAME…)` beside the item, the relation a program module's reader makes. Outside every module it is refused, since
  a declaration there is the target's realization (R_T), no program's.
  - `pub` is a declaration word, so `cOutsAhead`'s look-ahead stops at it. The first run found this: a declaration with
    no C call read on into the next one's `&written`.
- **The loader** (`emit/target.go`): each module's `Interface` (its `pub` names) and `Members` (what its block
  declares), from `declareModule` and from a fragment's items alike, merged across layers. `Hides(path, name)` is a member
  not in the interface.
  - Membership is what a block declares, not a name keyed under the module's path: the surveys' generated files declare
    `set go/io.Writer = host …` at the file's top level, which is no block's member and stays every program's.
- **Resolution** (`core/reduce.go`): `alias.name` into a target module the program did not contribute (`!m.glued`) is
  refused when hidden, with ADR 0078's message and "this one is the target's own". `TargetTheory` gains `Hides`.
- **The surveys' generator** (`gauntlet/stdlib/jdecl`) writes `pub fn` and `pub NAME ∈ set {…}`, and its `PrimLine`
  counts both spellings.
- **The migration** (`cmd/pubmark`): 3,003 declarations in 128 files marked `pub` at the offsets the target parser itself
  reports (`core.TargetItemStarts`), not by a pattern. A local `fn` inside a body starts a line too, and a pattern would
  have marked it. After it the dry run finds nothing left. Test fragments and test target modules in 11 test files
  marked, the first check naming the ones the first search missed (`module windows/mv`, `module x`).
- **The book**: every quoted listing of a migrated file shows its `pub` (33 lines in chapters 4, 20 and 21, by a script
  that changes a quoted line only where the file holds it with `pub` inserted), and one sentence in each of chapters 4
  and 20 says why; the book session told (exchange L50).
- **The spec**: target-files.md §1d; modules.md §0's table.

## Planted faults

- `PlantTargetPubUnread` reads no target's interface. A program naming a fragment's private definition then compiles
  (`cmd/build`'s `TestATargetModulesInterfaceIsWhatItMarksPub`, which also holds that the target's own definition uses its
  private sibling, and that a module marking nothing hides its member).
- `core`'s `TestPubMarksAModulesMember`: `pub` outside a module refused, `pub` read into the interface and an unmarked
  sibling not, and the migration's offsets skipping a marked item.

## Paid and bought

- **Emission**: byte-identical (the check's emission step); no program names a member that is not `pub`.
- **Compile time**: one map lookup per qualified name resolved into a target module; the check's sweep notes it.
- **Compiler lines**: reader +90, loader +60, resolution +10, the migration tool 90, tests +60.
- **Target and library lines**: 3,003 declarations prefixed, in targets/, lib/, examples/tally/tallyhost, and the book's
  five fragments (the book session told, exchange L50).
- **Rules made less general**: none. A program may name less only where a target says so, and none says so yet.

## Not built

- The first private members, with item 3: FindFirstFileA, FindNextFileA and FindClose behind `fileapi.search`; GlobalAlloc
  and GlobalFree the target's own; FINDTEXTEXA's raw text behind a definition that appends its zero.
- A set or a type hidden by `pub`: a set named in a header resolves by its own path, which this step does not judge.
