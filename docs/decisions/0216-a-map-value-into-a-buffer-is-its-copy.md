# 0216 — A map value into a buffer is its copy, the host's clone

Date: 2026-12-07
Status: Accepted (hamza, 2026-12-07, on set-aside-2026-12-07 item 7: "shouldn't be like arrays, if passed linear you can
modify it, if not you can't and it will be copied"). Built 2026-12-07, [mapvalue](../../gauntlet/results/mapvalue-2026-12-07.md).
Builds what [maps.md](../spec/maps.md)'s first section owes: "a map is a value or a buffer on exactly the same terms as an
array".

## Context

A map passed plain to a definition is read, and one passed `linear` is written: both were built. A map *value* put into a
`var` was refused, "a map is copied into a buffer: not built", and with it a loop carrying a map (G3's tally on windows is a
state binder for that reason, g3tally-2026-12-07). For a table, `var b := t` of a frozen t is its copy, a fresh table
filled from it, or t's own storage where t was just made and nothing else holds it (`adopt`).

## Decision

1. **A map value into a buffer is its copy**: a fresh map buffer holding the value's pairs, the identity on the
   abstraction d (a finite function K ⇀ V), the source read and not consumed, at its source's capacity. A live map is the
   buffer already, as a live table is. An IR operation, `(copy-map %m)`, a fresh live buffer to W7, its facts, type and
   length its source's.
2. **A write into a cell holding a map value writes its copy**: an insert into a map that is no live buffer inserts into
   its copy, so `var after := before` lent to a definition that inserts leaves `before` as it was. A value never changes;
   copy-on-write is where the copy is paid, the first write.
3. **Each host's own clone** (the parasite, ADR 0001: never lower further than the target requires): Go `maps.Clone`, the JVM
   `new HashMap<>(m)`, JavaScript `new Map(m)` for a map keyed by strings and `Object.assign({}, m)` for one keyed by
   integers, as each is made. On the LLVM layer, a term in the language (`targets/llvm/lang.oro`): the table of cells
   copied, and for a map keyed by strings each key's String copied too (`cat(k, "")`) and its address stored, since a map
   owns its keys (containment-research §3) and two owners would release one String twice. The copy's table is its term's
   answer taken as it is, its freeze dropped, as `adopt` takes a fresh table's storage.
4. **A live map's table is typed a buffer** on the LLVM layer, `(buffer int)`, as a table buffer is: a function the
   outliner makes of a block that grows and stores into a map it is given takes it live.

## Why not

- **The copy as a fold of `insert` over `keys(m)`.** Every target has the three operations, so nothing new per host; but it
  sorts the keys on the LLVM layer and is O(n log n) where a clone is O(n), and it lowers further than Go, the JVM and
  JavaScript require.
- **A copy shared until written, by a count of holders.** A reference count is hidden allocation and a run-time branch per
  write (CLAUDE.md: never introduce boxing or hidden allocation); copy-on-write at staging costs nothing where no write is.
- **Refusing a map value in a `var` and asking for a `linear` parameter.** hamza's rule is the array's, and a loop that
  carries a map needs the value form.
- **The copy's keys borrowed from the source.** The copy may outlive the source; the containment forest has one owner.

## Consequences

- A loop may carry a map, each round's version a copy where the program writes it.
- The copy's cost is the host's clone, O(n), paid where a write follows; a later step may elide it where the source dies at
  the copy (a move, as a fresh table's `adopt`).
