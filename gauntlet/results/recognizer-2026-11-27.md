# recognizer: χ_V and the decode, the host's kept by measurement

2026-11-27. The plan of [assessment-2026-11-26](../../docs/assessment-2026-11-26.md) §5, item 3's
second part, [templates-research.md](../../docs/templates-research.md) §4 step 5: `utf8_valid` on
JavaScript and the JVM, and Go's `text`, "the language's definition measured against the host's,
and the faster kept where the outputs agree" (ADR 0008). Time limit: an hour, met. **No code
changed.**

## The algebra

`utf8_valid` is χ_V, V ⊂ B* the valid UTF-8. The language defines it on windows as V's automaton
(ADR 0112, `targets/llvm/lang.oro`'s `v_accepts`): the state (k, lo, hi), the continuation bytes
still owed and the next one's range, a homomorphism of B* into the transition monoid, accepting
iff the bytes run from owing nothing back to owing nothing. The hosts realize it by a decoder that
fails on invalid input: χ_V(b) = [decode(b) is defined]. Both are χ_V, so the choice between them
is a measurement. The closure on the JVM is the `try` that turns the decode's partiality into a
Boolean; the language has no term for a host's exception.

## What was measured

Each realization on the same input, in one window, three runs after warming; both agree on every
input (including an invalid one, `… E6 97` at the end).

**JavaScript** (node 26; the template's `Uint8Array.from` copy included):

| bytes | host's fatal `TextDecoder` | the automaton |
|---|---|---|
| 64 ASCII | 354–362 ns | 80–83 ns |
| 64 mixed | 478–504 | 104–112 |
| 64 invalid | 6,128–6,227 | 79–80 |
| 256 ASCII / 266 mixed | 517 / 708 | 157 / 403 |
| 512 ASCII / 518 mixed | 555 / 873 | 533 / 758 |
| 1,024 ASCII / 1,036 mixed | 559 / 1,274 | 1,063 / 1,527 |
| 8,192 ASCII / 8,204 mixed | 2,074 / 7,094 | 8,839 / 12,000 |
| 64 Ki ASCII / mixed | 29,833–33,449 / 67,297–71,267 | 66,668–67,799 / 101,135–102,391 |

**The JVM** (the template's `CharsetDecoder` with REPORT):

| bytes | host | the automaton |
|---|---|---|
| 64 ASCII / 70 mixed | 54 / 70 ns | 33 / 69 ns |
| 64 invalid | 457 | 38 |
| 256 ASCII / 266 mixed | 45 / 218 | 126 / 272 |
| 1,024 ASCII / 1,036 mixed | 148 / 763 | 474 / 980 |
| 64 Ki ASCII / mixed | 11,957 / 54,121 | 29,638 / 63,418 |

## What was decided

- **The JVM keeps the host's decoder**: faster from 256 bytes up (2.5–2.8× on ASCII), the automaton
  winning only at 64 bytes and on invalid input, where the host pays for an exception.
- **JavaScript keeps the host's decoder**: the automaton wins below about 512 bytes (up to 4.5×,
  and 77× on invalid input), the host above (2.2× on 64 KiB of ASCII). The language's callers,
  `text_of` and `lang.cat`, take a file's or a joined string's bytes, which are large. A split by
  length, `len(b) < 512 ? v_accepts(b) : host(b)`, is sound with no new algebra, both sides being χ_V,
  and is not built until a program's measurement asks for it.
- **Go's `text`** is the identity on V behind `utf8.ValidString`, and the maximal-subpart loop runs
  only on invalid input. It is not measured against the language's definition (`lib/os/windows.oro`'s
  `repair`): owed.

## Paid and bought

| | |
|---|---|
| compile time | none |
| run time | none: nothing changed |
| code size | none |
| proofs | none |
| refusals changed | none |
| compiler lines | none |
| language lines | none |
| emitted text changed | none |
| rules made less general | none |
| owed | Go's `text` against the language's repair; JavaScript's split by length, on a program's demand |
