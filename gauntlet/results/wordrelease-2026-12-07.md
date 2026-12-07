# A word is released at its death (containment-research §5, step 1)

Date: 2026-12-07. No String made at run time was ever released on windows. `ascii(b, lo, n)` is ι, one copy on every target
(ADR 0095), so each word a program cuts from a text is a fresh table. Its String was an escape of that table
(strings-2026-11-16), and the release pass follows no String. This step makes a String the table it is.

## What failed first

`ascii` is still a call when the release pass runs, by design: its realization, `str.text_ascii(alloc(…))`, is substituted
afterwards (ir/pipeline.go). So no birth was visible. The birth is the language's meaning of `ascii`, not its realization's: a
copy, on every target.

## Built

- **A String is a table to the pass** (`relCtx.table`). A coercion between a table and its String (`text`, `text_ascii`,
  `utf8`, each the identity `getelementptr`) is a renaming, as a π is, so both names are one storage. A coercion of anything
  else (a literal, a host's string, an address read back) escapes, as before.
- **`ascii`'s String is a birth** (`stringBirth`). A kept definition's String is no birth: it may be a literal in static data.
  No program reaches that rule today (ADR 0214 keeps only definitions whose values are words, and outlining comes after the
  pass), so it is the conservative side, a leak and never a release of static data. A path nothing runs is a path nothing
  checks, so it has no witness.
- **A String is released through its bytes**: `b = str.utf8(s)` then `release(storage(b), len(b), 1)`. The width is one byte,
  as `ascii`'s allocation's, so the size class `release` reads (VirtualFree at 64 KiB or more, HeapFree below) is the one the
  allocation chose.
- **An address outlives its call**: `ptrtoint`'s argument (`str.address`, a map's key cell) escapes. Read as the borrow every
  other call's argument is, a key would be released while the map still holds its address.
- **A call answering a String copies** (`ascii`, `utf8_decode`'s `text_v`, `++`), so its table arguments stay borrowed, as
  the pass read them before strings were tables. Only an identity coercion is a renaming. The first full check caught this:
  with a String counted as a table, every call answering one made its arguments escape, and 13 windows programs lost
  releases. `os/host.text_of` stopped releasing the bytes it had decoded and the repair's table. Restored, the emission is
  byte-identical to the baseline.
- **W11 gained a rule it lacked: an escape is no owner's.** Its ownership test asked about escapes only for a join's sources,
  so a born table that escaped was accepted released. The pass never placed one, but the check is what has to say so.
- **W11's context is its own from construction** (`newRelCtxOf(…, true)`): the use-recording plants are the pass's alone.
  leaves-2026-12-07 set the flag after the uses were recorded, which kept `leaves`' plants out of W11 but not these.

## Planted faults

- `PlantStringEscapes`: a String no table, as before; nothing is released (`TestAWordIsReleasedAtItsDeath`).
- `PlantAddressBorrows`: a map's key released under the map; W11 refuses it.
- `PlantW11EscapeUnread`: W11 as it was. With it, the key's release under `PlantAddressBorrows` is accepted
  (`TestW11ReadsAnEscape`).
- `PlantCoercionBorrows`, restated: it fell through to a call answering a table, whose argument escapes, so it stopped
  planting. It now borrows explicitly, in the pass only, and W11 refuses the release it causes
  (`TestAnIdentityCoercionMovesItsTable`, which counted one free more before).

## Measured

A program that cuts every word of a 4 MiB text and compares it with `"the"`, 40 times (`print.print_int` of each count):

| | peak working set | time |
|---|---|---|
| before | 3,206 MB | 2.09 s |
| now | 8 MB | 1.42 s |

Both print 524288 forty times. G4 is unchanged: its words reach the map's cells by address, which escape. That is step 2.
No program of the corpus changes: the emission is byte-identical. Every word the corpus makes is handed on (into a map, a
table, an output), and none is dropped.

## Paid and bought

- **Compile time**: the emission sweep 1.06–1.16× its baseline, noted on a machine running the timings beside it; no
  compile's text changed, so the pass's extra work is the String's uses, one table more per word.
- **Run time and memory**: above; the corpus's emission byte-identical.
- **Compiler lines**: `ir/release.go` +60. Tests +90.
- **Rules made less general**: none. W11 is stricter (an escape), and its plants are separated from the pass's.

## Not built

- Step 2: a map's keys owned by its table, released by its drop glue, a borrow read out of it extending its life.
- A String from `++`, `string_of` or `decimal` as a birth: each a copy too. They are released when their realization's birth
  is read, not yet.
