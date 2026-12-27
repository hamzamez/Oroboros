# What a C struct owns

2026-12-27, on the library's branch. [ADR 0305](../../docs/decisions/0305-a-c-struct-owns-what-its-parts-own.md), from [ownership-research](../../docs/ownership-research.md), "What a C struct owns"; the raylib binding's wall 19.

    pub set TextureId = host "i32"
    pub set Texture = record { id ∈ TextureId, width ∈ Word, height ∈ Word }
    repr Texture c(id, width, height)
    pub fn load(w ∈ Word) (t ∈ Texture) ensure t.id ↦ _ { host expr call LoadTexture(w) lib "pic" }
    pub fn show(t ∈ Texture) () ensure t' ↦ _ { host stmt call ShowTexture(t) lib "pic" }
    pub fn unload(t ∈ Texture) () where t.id ↦ _ { host stmt call UnloadTexture(t) lib "pic" }

| a program | |
|---|---|
| `t = pic.load(3); pic.show(t)` | refused: *what pic.load gives is not given up on every path: pic.end or pic.unload takes it* |
| `pic.unload(t); pic.show(t)` | refused: *is read after pic.unload, which takes it* |
| `pic.unload(t); pic.unload(t)` | refused, the same |
| `u = t with { width : 7 }; pic.unload(u)` | runs: u has the same `id` |
| `pic.end(t.id)`, a call that takes the part | runs |
| a font's texture given back alone, and its table after | runs; without the table's, refused |
| `fn wide(…) (t ∈ pic.Texture) ensure t.id ↦ _ { … }`, of the program's own | runs |

**As it is built.** The struct crosses in a cell, and its parts are values of their own on this side. A claim is a step beside the call, an identity: `given` of what is read out of the cell, `taken` of what was written into it. The state machine that asks what is given up sees one call more, and has no rule for structs. `emit/parts.go`.

**What building it found.**

- *A call that said nothing of a struct was taken to keep nothing of it.* The struct is a copy the host only reads, which is true of its bytes and says nothing of what they name. A handle given alone has had to say `ensure h' ↦ _` since ADR 0261; now a struct says it too, `ensure t' ↦ _`, where a part of it is to be given back. The research said the opposite, and was wrong.
- *0 may be a thing's name.* `'none` of a pointer is NULL, and a thread's first slot is 0. So an `Option` of such a number crosses by each function's `niche` alone, and is refused in a struct's field and in a cell the host's functions share.
- *A global atom is given to no program without a window station*: `GlobalAddAtomA` answered none in a console program of the test's, and `AddAtomA` did not. (Not looked into further.)

**Tests**: `TestWhatACStructOwns` (15 programs, 3 declarations refused), `TestANumberNamesAThing` (run: two of a thread's slots and an atom; five programs refused). Faults: `PlantPartOfANumber`, `PlantPartsNotTaken`, `PlantStructKeepsNothing`, `PlantNumberNoKind`.

## Paid and bought

| | |
|---|---|
| run time, code size | none: neither step prints more than a name, which LLVM drops |
| compile time | a pass over a target's declarations that say it, at its load; not timed, owed |
| compiler | emit +196 −13, eval +41 −5, ir +22 −13, core +18 lines, comments with them |
| language | one form of a claim, `t.l ↦ _`; no word |
| refusals | new: what the table above says, and a claim of a part that is a number or is not there |
| emitted text | none expected, no declaration of ours saying it; the batch's check says |

## Not built

Win32's handles: `CloseHandle` does not say that it takes one, so `CreateFile`'s and the two in `CreateProcess`'s struct are not owed yet. It is the kind's whole vocabulary that has to be read first, since `GetStdHandle` and `GetCurrentProcess` answer handles that are not to be closed ([not-built](../../docs/decisions/not-built.md)). `SOCKET` as a kind. `implicit` of a number that names a thing.
