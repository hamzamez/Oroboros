# 0288 — A key is removed by a function that is lent the map: `remove(m, k)`

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24: "agree to remove as a function"), built. Replaces items 1 and 5 of [0279](0279-a-key-is-removed-by-writing-that-it-is-absent.md); the meaning, its items 2 to 4, stands.

## Context

0279 made `remove m[k]` a statement, with a word of the grammar for it. Every other statement of a block does what no function can: it names a value, makes a `var`, writes one, defines a function, takes the good answer or crashes, or claims. An operation on a map is none of those, and the language has since [0070](0070-a-host-header-is-the-callers-view-of-a-borrow.md) a way for a function to change what it is given. 0279 did not weigh it (hamza asked).

## Decision

1. **`remove` is a function of the language**, of the header

   ```oro
   fn remove(m ∈ Map(K, V) inout, k ∈ K) ()
   ```

   m is lent, and is m[k ↦ ⊥] after; where k was absent it is as it was.
2. **m is written by its name**, a `var` or an `inout` parameter that holds a map. A component of a record is not lent to it yet, as it was not to the statement.
3. **It is a name as `send` is**: where a program, a module or a binder has its own `remove`, that is the one meant.
4. The grammar has no word for it. An arm that only removes needs no braces, `'left(who) -> remove(members, who)`.

## Why not

- **`remove(m[k])`**: `m[k]` as an argument is a read, `'some(v)` or `'none`, everywhere else. Here alone it would be a place.
- **`remove m[k]` kept**: it looks like the other half of `m[k] := v`. That is its one reason, and a word of the grammar for one operation is its price.
- **Both**: two ways to write one thing.

## Consequences

- `remove` is given to nobody as a value: `f = remove` is refused where f is called.
