# A map's keys are released with it (containment-research §5, step 2)

Date: 2026-12-07. After wordrelease-2026-12-07, G4 on windows still grew by 6.6 MB a call: its words reach the map's cells by
address, and an address escapes. This step builds the containment the note derives: a word moved into the map's cell, a key
read out as a borrow, and the map's release a drop glue over its keys.

## What failed first, and what each failure taught

1. **A key read out as a renaming of the map** made the map unowned. `maps_key` joins the String at a cell's address with
   `""` in an `if`, and a renaming counted each such join as a move of the map's own storage, six moves. A borrow is no
   storage of its owner. It is its own value: a borrow class, the values the moves' edges join it to, whose every use is the
   owner's use (an escape the owner's escape), and which never moves the owner.
2. **`keys(m)`'s table escaped through a π**, a fault older than this step. An `if` records its arms' yields as moves before
   the walk enters the arms. A π registered only when its arm is walked made the yield an escape of its source, so
   `keys(m)`'s table had never been released, and through the borrow its escape reached the map. Every π's renaming is now
   registered before any use is read (`PlantPiLate` keeps the old order).
3. **W11 refused the map's release as a use after release.** The use was the release of `keys(m)`'s own table, placed just
   after the map's. A borrower's release reads its own storage, not the borrows in it, so the release machinery is no use of
   the owner.
4. **The peak did not move: the leak was never the 500 keys.** It was the 65,036 words a call already in the map: a word is
   moved into a cell only on the probe's exit that claims a slot, and `place` gave up on a loop that moves the value on
   some exit. A move inside a loop leaves it (`leaves`, leaves-2026-12-07), so an exit no move reaches in its iteration is
   reached by none. The word dies there and is released just before that `break`.

## Built

- **A key moved into its map** (`cellOf`): `str.address(k)` whose one use is a `set` of it as an element is a move of k into
  that table. Its other uses stay escapes.
- **A key read out is a borrow** (`cellRead`, `borrowOf`): the String at `str.at(llvm.pointer(t[x]))` is t's.
- **A table of borrows** (`stored`, `extendBorrows`): a borrow stored into a table makes that table's class a borrower, the
  store itself a borrow. Every use of the borrower's storage is a use of the owner, so `keys(m)`'s table holds the map alive.
- **The drop glue** (`drops`, `release-keys`): a table whose class has a slot span recorded, and into which only owned
  Strings were moved, is released by `lang.maps_drop(t, s)` and then its own release. `maps_drop` is written in the language
  beside `maps_claim`: a fold over the used slots releasing each key's bytes. The span is recorded when RealizeMaps erases
  the map's type (`Func.keyStride`, renumbered by `Canonicalize`, copied by `Func.Copy`); lost, the release is shallow, a
  leak. `release-keys` is an IR storage operation like `release`, realized by `realize release_keys = lang.maps_drop`.
- **A release at a loop's exits that move nothing** (`place`).
- **W11 re-derives the drop glue:** `release-keys(t, s)` stands right before t's own release, and t's class, by W11's own
  ownership, has span s and owns every key moved into it.

## Planted faults (`TestAMapsKeysAreReleasedWithIt`, `TestW11ReadsAnEscape`)

Leaks, each counted as fewer frees:
- `PlantKeyNotMoved`: the address an escape, as before;
- `PlantLoopExitUnreleased`: no release at the probe's other exits;
- `PlantKeyStrideLost`: no drop glue;
- `PlantPiLate`: the π registered late.

Would free a live key, each refused by W11:
- `PlantDropAnyMap`: a drop glue over a literal key, static data;
- `PlantKeyReadUnborrowed`: the key read out as no one's, the map released before `keys(m)`'s last use;
- `PlantLoopExitAnyRelease`: a release at the exit that moved the word.

`TestW11ReadsAnEscape` now uses an address that escapes without being stored. Where it is stored, W11 refuses by the move
before the escape rule is reached.

## Measured

G4 on windows, the benchmark's text, the harness's own peak working set, the pair over 16 rounds:

| | ns/op | pair against C | peak working set |
|---|---|---|---|
| hand-written C | 1.39 ms | | 63 MB over 160 calls (the inputs) |
| before leaves-2026-12-07 | 14.0 ms | 12.9× | 1.2 GB over 20 calls |
| after it | 17.4 ms alone | 12.5× (11.9–12.8) | 196 MB over 20 calls |
| now | 18.5 ms alone | **13.8× (13.5–14.1)** | **57 MB over 20 calls, flat** |

All 24 cases agree with Go's answers. **G4 is 1.10× slower**: each of the 65,036 words a call that the map already holds is
now freed, about 20 ns each. The check's rule keeps an emission change only when it is no slower. This one is kept and set aside
for hamza's review (set-aside-2026-12-07, item 5): the leak is the defect ADR 0096 decided against ("keep the persistent
permission and free at exit … is the leak"), and at 60 MB a call it exhausts memory on a long input. The cure for the time is
g4win's cause 2: the word a view of the text, copied only where the map claims a slot, which removes the copies and their
frees together.

## Paid and bought

- **Compile time**: the emission sweep 1.05× its baseline, noted and not judged.
- **Run time**: G4 1.10× slower (above). The emission of 14 windows programs changed, accepted: `wordcount-win` and `words`
  gain the drop glue; twelve that read a file (`crc32`, `fnv`, `cmp`, `count`, `freq`, `jsonfmt`, `roundtrip`, `wc`,
  `ledger`, `pe`, `words` and `wordcount-win`) release tables in `os.ReadFile` that escaped through a π. That is the π fix's
  gain, and `lang.release`'s instance widens with it. Each program run on windows against Go: the same output.
- **Proofs**: loops 2,402 of 2,725 → 2,404 of 2,727, the drop glue's loop in the two map programs, proven. Operations
  unchanged, 15,569 of 15,571.
- **Code size**: `gen_wordcount.ll` gains the drop glue's loop and two release sites.
- **Memory**: G4 flat.
- **Compiler lines**: `ir/release.go` +250, `ir/maps.go` +15, `lang.oro` +17 (the drop glue in the language). Tests +110.
- **Rules made less general**: none. W11 reads the drop glue, the borrows and the moves into cells as derived; every new
  plant is the pass's alone.

## Not built

- The word as a view (g4win's cause 2), the cure for the 1.10×.
- A map's storage sized by its contents (cause 1).
- A key moved into a map's table rehashed into a larger one: no realization grows a table yet (containment-research §6).
