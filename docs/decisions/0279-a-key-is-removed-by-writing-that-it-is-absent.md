# 0279 — A key is removed by writing that it is absent: `remove m[k]`

Date: 2026-12-24
Status: Its form, items 1 and 5, replaced by [0288](0288-a-key-is-removed-by-a-function-that-is-lent-the-map.md): `remove(m, k)`, a function. Its meaning stands. Accepted (hamza, 2026-12-24: a missing key does nothing), built ([remove](../../gauntlet/results/remove-2026-12-24.md)). Replaces maps.md §3.4's deferral.

## Context

A map m ∈ Map(K, V) is a partial function K ⇀ V, that is a total one K → V + 1, almost everywhere the point of 1. An insert is its update at a place by a value of V, m[k ↦ v]. Nothing wrote the other summand, so what was put in stayed: a table of who is connected, a
cache, a set of what is still to do could only grow, or hold a mark of its own for "gone".

## Decision

1. **`remove m[k]`** is a statement, m := m[k ↦ ⊥]: k is in the map's domain no more, and every other key is as it was. It is written where a store is, into a map a `var` holds.
2. **It is total.** Where k was absent, m[k ↦ ⊥] = m, so nothing is owed and nothing is told. A program that must know asks first: `case m[k] { … }`.
3. **What is known after it**: |dom m| − 1 ≤ |dom m′| ≤ |dom m|, and each entry of m′ is one of m. That it is one fewer where k was there is not said (presence is no fact yet, maps.md §6).
4. **In the IR it is the insert with no value**, `insert m k`: the same operation of the same map, one summand or the other, so every rule of a map's versions, places and owners holds of it as it is.
5. **`remove` is a word only before a name.** Two names side by side are no expression, so a program's or a host's own `remove(x)` stays its own.

## Why not

- **`m[k] := 'none`**: the algebra's own spelling, since a read answers `'some(v)` or `'none`. But then `m[k] := 'some(v)` should be a store too, and `m[k] := v` is one already: two ways to write each store, or a store that takes one constructor and refuses the other. And a map
  whose values are themselves options would say two things with one text.
- **`delete`**: Go's and JavaScript's word. hamza's choice between the two; nothing in the meaning decides it.
- **A refusal, or a claim, that k is there**: it would ask of every program what few need, and what is proven of presence is nothing yet.
- **Answering what was there**: a statement that answers is two things. The read before it is one probe more on windows, and one that a pass may take back, as it does for a read before an insert.
- **An operation of its own in the IR**: thirty places follow an insert's map from version to version, and each would have had to hear of it. Five read the value, and those are asked.

## Consequences

- On windows a slot taken out is closed by those after it (Knuth, *The Art of Computer Programming* 3, §6.4, Algorithm R), so a probe still ends at the first empty slot and no mark for "gone" fills the table.
- A map of integers past the word is there a map of places into a table, each place once, so the last place's key takes the one left: that asks every slot, so such a removal costs the table's size.
- A key that is a text is not given back on windows until its map is: its bytes stay. JavaScript's object is about three times as slow as its `Map` where keys are removed as often as they are put in. Both are in not-built.md.
