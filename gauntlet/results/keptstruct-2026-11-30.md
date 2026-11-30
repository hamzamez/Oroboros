# A struct the host keeps: 2026-11-30

The plan's item 5, its first half (assessment-2026-11-29 §5): `kept` on Windows, FINDREPLACEA. Decided 2026-11-19 (views-finish-research
§4, hamza's word `kept`), the wall of TinyRetroPad's find and replace since 6d. Its program, `examples/native/find-win.oro`, opens the
Find dialog, types into it, presses Find Next and Cancel, and reads in its window procedure what Windows wrote, on both triples.

## 1. The algebra

`fr ∈ T inout kept` is the triple **{fr ↦ _} F {emp}**: the view is taken and not given back (ADR 0191 item 1), where `inout` alone is
{fr ↦ _} F {fr′ ↦ _}. So the memory must outlive every message.

**It is the entry point's own.** A cell is a binder of a block, so the cells that live as long as the run are the block's that nothing
encloses in time (kept-2026-11-30, Theorem 1), and there is one of each. A definition that hands its `inout` parameter on keeps it: the
least fixpoint. So the cell is ADR 0133's slot.

**The slot is held as the host holds it.** ADR 0133's slot is a global a leaf, in our representation, which no host reads. Here the host
does, so its representation is the host's: T's layout (Theorem L), each determined field the layout's, each table field's buffer static.
The slot's operations are then a load and a store at an offset, composed with the sections and retractions the layout already had
(a niche's, ADR 0164). Nothing was added to the IR: each is a primitive of the target, registered from the slot's name, which
carries the C type and the buffers' lengths, so a program reprints from its text.

**No epoch is owed.** The note feared one (D2, an epoch; D3, a process). The host runs only inside a call the program makes
(window-2026-11-29, Theorem L), so every write of its is inside one, a slot's read is an effect in program order, and a read finds
what the last call left. A table read is a **copy**: a table is a value, and the host writes the buffer again. Read as the buffer, it is a
window (ADR 0191 item 2), and the window's own check refuses its use after the next write: the fault's refusal, found already there.

## 2. What failed first

- **A λ over two cells was marked once for each**, and refused as no λ. The first window procedure with two pieces of state.
- **A field's write rewrote the struct.** `fr.hwndOwner := 'some(h)` is the reader's override, a whole record; the buffers were
  copied out and back, and an Option read in value position did not lower. The override is read as the stores it is.
- **The store of a table was a host's that may write it** (ADR 0191's default, the weakest claim): the primitive says it does not.

## 3. Faults

`emit.PlantKeptStructUninit` (Windows answers CDERR_STRUCTSIZE), `core.PlantKeptTableShared` (the window's refusal),
`core.PlantCbFnMarkedTwice`; a cell of a definition's block, a value, a buffer of another length and one whose length is data, each
refused by its reason (`cmd/build/keptstruct_test.go`). FINDREPLACEA's layout is checked against clang's on both triples and each
declaration against its prototype, as every struct and function of Win32 is.

## 4. Not built

- A kept struct with a string, an inline array or a nested struct's address: no program.
- `fr.l` read several times is several loads, and a table's read several copies; a scope's program names what it reads.
- The view given back at FR_DIALOGTERM: the program may not open a second dialog on `fr` while the first is open, which Windows
  allows for two structs and not for one, and which nothing here checks.

## Paid and bought

| | |
|---|---|
| bought | a host that keeps a struct: the Find and Replace dialogs; a window procedure over several cells |
| refusals | fewer: the wall; each misuse by its reason |
| emitted text | none of the corpus's; one program new |
| language | no word (`kept` was); 2 declarations and a struct in `commdlg`, 1 in `winuser` |
| run time | a load or a store a field; a table's read its copy, 128 bytes in words |
| compiler | 480 lines |
