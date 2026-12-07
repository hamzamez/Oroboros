# Research: a string's death, and a value inside another (R1's last step)

Date: 2026-12-07. Status: steps 1 and 2 built ([wordrelease](../gauntlet/results/wordrelease-2026-12-07.md),
[keysrelease](../gauntlet/results/keysrelease-2026-12-07.md)); step 3 measured there (G4 flat, 1.10× slower). ADR 0096 decided the principle, "a value inside another, borrowed when
liveness proves the borrow and copied otherwise", and named this step last in R1's order ("strings and containment"). G4 on
windows is its trigger: after [leaves-2026-12-07](../gauntlet/results/leaves-2026-12-07.md) it still grows by 6.6 MB a call,
every byte of it strings (g4win-2026-12-07, causes 2 and 3).

## 1. What leaks, measured

`examples/native/wordcount-win.oro`, one call, 65,536 words over a vocabulary of 500:

| value | made | kept by the map | released today |
|---|---|---|---|
| each word, `ascii(src, i, e − i)` | 65,536 | 500, as keys | none |
| `keys(m)`'s table of strings | 1 | — | none |
| the map's table of cells | 1 | — | since leaves-2026-12-07 |

A word is `str.text_ascii(alloc(array { … }))`, `lang.oro`'s `ascii`. The table is a birth. `text_ascii` is an identity
coercion, so the table escapes into the String (`release.go`, strings-2026-11-16), and a String is no table the release pass
follows. So **no string made at run time is ever released**, on any windows program: ADR 0096's "a string from a helper",
still named there.

## 2. The algebra

**The ownership graph is a forest.** The heap's references form a DAG by creation time (integers-research Proposition 2). Its
edges come from three sources (§5.3): an SSA name, an element of another value, a host. Restrict to values no host retains, and
give each value at most one *owning* reference, the others borrows. Then ownership is a forest:
- a root is owned by an SSA name;
- an inner node is owned by its container.

Releasing a value releases its subtree. That is the drop glue of Rust and of Perceus (Reinking et al. 2021), a fold over the
container's owned elements, with no counts.

**A move into a container is an edge of the forest.** `insert(m, k, v)` with k a string: on the realization's arm that claims a
new slot, the key's address is stored into the cell, and k is never read again (a value is immutable, and the map's key
is k from then on). So k's ownership moves from its SSA name to the map's table. On the arm that finds an equal key, nothing
stores k, and k dies there as any table does. The two arms are a choice, so k is moved once on every path, the release pass's
`oneJoin` condition.

**A read out of a container is a borrow, or a copy.** `maps_key(t, x)` is the string at a cell's address, `str.at`. It is a
second reference to a node the container owns. Proposition 3's exactness needs the container to outlive it. That is a
comparison of liveness intervals: the container's death is placed after the borrow's last use. In the release pass this is
an alias, as a π's name is, so the borrow's uses are the container's uses. Where the comparison fails, the borrow is a copy
(ADR 0096). That is unobservable, since values are immutable and the language has no identity.

**A container of borrows owns only its own storage.** `keys(m)` is a table of strings each borrowed from m. The table is a
birth, owned and released, but its elements are not its own: it is released *shallow*, and m lives until the table's last use.

**The drop glue is the container's own homomorphism.** For the map, d(t) = {(key(t, s), val(t, s)) : t[(2 + w)s] = 1}. The
owned elements are the key cells of the used slots. So `maps_drop(t, w)` releases each used slot's key, then t. It is a term
of `lang.oro`, written beside `maps_claim`, and it is the map's: no other table holds addresses.

## 3. The design

1. **A String is a table to the release pass.** Its type `string` is followed as `array` is. `str.text`, `str.text_ascii`
   and `str.utf8` are renamings (aliases), as a π is, not escapes. So `ascii`'s table and its String are one storage, released
   once, at the later of the two names' deaths. A literal is static data (ADR 0209 for tables, strings-2026-11-16 for strings),
   never a birth. A host's String result is no birth, as a host's table is not.
2. **`str.address(k)` stored into a cell is a move of k into the table.** Its result's one use is the table's `set`. Any other
   use of the address is an escape, as today. The container is marked as owning its elements.
3. **`str.at(llvm.pointer(t[x]))` is a borrow of t.** The result is an alias whose uses extend t's life.
4. **A container owning its elements is released by its drop glue**, `maps_drop`, chosen by the table's mark. Every other
   table is released shallow, as today.
5. **W11 re-derives it**:
   - every address stored into a marked table is a move of a string that is owned and moved nowhere else;
   - nothing stored there is a borrow, which rules out a key read out of one map and stored into another;
   - a marked table's release is its drop glue;
   - a borrow's uses all come before its container's release.

## 4. Why not

- **An arena per map**: the key's bytes copied into a region the map owns, its cells holding offsets, and the map's release two
  regions with no loop. It is a size class for a container's contents (ADR 0096 item 6's "chosen by size class"), not
  ownership: the word's copy still dies at the claim and needs (1) to be released. It is an optimization behind (1)–(4), and
  the trigger is a measurement of the drop loop.
- **Reference counts** (L2): complete here by Proposition 2, but a word per string and an update per share, for what the forest
  decides statically (ADR 0096's "Why not").
- **The word as a view of the text** (g4win's cause 2): it removes the 65,536 copies, but the 500 the map keeps must still be
  copies, owned by the map (a view into `src` would make the map borrow `src`). So it needs (2)–(4) too, and comes after them.

## 5. Steps, each with its planted fault

1. **Strings released.** (1) alone: every run-time String a table, its coercions renamings, released at death. The faults: a
   coercion read as a borrow (the string freed under its table, `PlantCoercionBorrows`'s shape), and a host's String read as a
   birth. W11 refuses both. The witness is a program that makes and drops strings in a loop and releases each.
2. **The map's keys owned.** (2)–(5). The faults:
   - the drop glue released shallow (a leak; the witness counts the releases);
   - a key's release on the arm that stored it (W11 refuses);
   - a borrowed key outliving its map (W11 refuses).
3. **G4 measured again.** The expectation, to be measured: the working set flat across calls.

## 6. What it does not decide

A map's storage sized by its contents (g4win's cause 1) is the table of cells growing. Under (2)–(4) a rehash moves every key
from the old table to the new one, a container-to-container move. That is the forest's edge redirected, and the old table is
then released shallow. It is its own step, after these, with its own note if the algebra needs one.

## 7. A table of Strings (G3's tally, g3tally-2026-12-07)

The same forest has one more container. `fields` stores each word's String into a table `ws`, and the store escapes, so
G3's tally leaks its 65,536 words a call. What the algebra gives, derived from §2 and from what the tally showed:
- **A String moved into a table's element** is the table's, as a key moved into a cell is the map's. The store's value is
  an owned birth, moved once.
- **The drop glue must skip what the table was born holding.** `array { "" : _ ∈ 0..n }` fills every slot with the literal
  `""`, static data, and only the slots below the word count are overwritten. So the fold releases an element only where
  its address is not the initializer's, and only for a table born by a rule whose element is one literal. A table of any
  other birth (a host's `Array(String)`, a parameter) gets no drop glue.
- **An element read out is a borrow** (`ws[i]`, a String the table owns), its own class as §2's key is, whose uses are
  the table's. The tally stores that borrow's address as a map's key. So the map is a borrower of `ws`: `str.address` of a
  borrow, stored into a cell, extends the owner's life to the map's last use, and the map's drop glue leaves those keys
  alone (they are not owned: `drops` already refuses a class holding one).
- **An overwrite drops the old element**: a String stored over an owned one leaks it, as the map's value overwrite would.
  No program in the corpus overwrites a word, so that is noted and not built.

The cost, before measuring: the 65,536 releases a call are about 1.3 ms, against G3's 6.3 ms. The cure for that time is the
program's own: `fields` is a table of copies by its meaning, which the C reference never makes.
