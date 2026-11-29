# 0192 — A visitor's calls are its answer

Date: 2026-11-29
Status: Accepted (hamza, 2026-11-29: "agree to B, keep ordered"). Amends
[0143](0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md) item 4. Built 2026-11-29
([ordered](../../gauntlet/results/ordered-2026-11-29.md)): `EnumWindows`, the one enumerator declared, and a written
cell's reads in ℕ where every write is.

## Context

A λ given to a host may write a cell only where the host is `ordered`, a promise that the documents *fix* the sequence
of its calls. Win32's enumerators promise each element in turn and no order (win32evidence-2026-11-20), so counting the
windows is refused, and the missing strength, "each once, in no order", waited for a word.

## Decision

1. **The sequence of a host's calls is one of two things**: an accident of how its answer is computed (`strings.Map`,
   `sort.Search`), where the λ must be pure (Theorem D); or **the answer itself**, the list the host gives one element at
   a time: EnumWindows(λh. b) ≅ for h in windows() { b }. A host list in an order nobody promised is already accepted
   (`os.ReadDir`), so its elements one at a time are.
2. **`ordered` on a declaration promises one call after another, on the caller's thread, during the call, the sequence
   the host's answer.** Any effect is then threaded in it, an early stop included. Each still carries its host's
   sentence: *in turn*, *sequentially*.
3. A documented sequence (`elems(a)`, lexical order) adds facts and is stated as now.

## Why not

- **A word for "each once, in no order"**: it needs a proof that the writes commute, and it refuses collecting the
  elements and stopping early. The bag is not the host's answer; the sequence is.
- **Any effect under any impure host**: `sort.Slice` is impure, it writes its table, and its comparisons are an accident.
  The test is whether the call reads or writes past its arguments, which the formulas of ADR 0191 will say; until then a
  marker is written with its sentence.
- **`in_turn` for `ordered`**: proposed, the name being too strong for item 2; kept (hamza).

## Consequences

- An answer may differ from run to run, as a clock's does. The language's own `Map` is untouched: its keys ascend.
- EnumWindows declared so in a scratch layer counted 293 windows on both triples, C's count, and stopped after 5.
