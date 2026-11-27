# golib-codecs: utf16, base64, base32, ascii85, and a host's product lost

2026-11-28. The Go library's second batch (hamza, 2026-11-27: "support it 100%"), by the method
of [golib](golib-2026-11-28.md). Time limit: the batch, met.

## What was declared

| package | names | declared | its algebra |
|---|---:|---:|---|
| `unicode/utf16` | 7 | 7 | the homomorphism e : Σ* → W* of a prefix code, so Decode ∘ Encode = id; \|s\| ≤ 2·\|Decode s\| ≤ 2\|s\| |
| `encoding/base64` | 22 | 21 | 6-bit digits, E injective and D its partial left inverse; Strict's image is the canonical encodings |
| `encoding/base32` | 19 | 18 | the same over 5-bit digits |
| `encoding/ascii85` | 7 | 7 | base 85 of 32-bit words, 85⁵ > 2³² > 85⁴, 'z' for a zero group |

**Each length is a theorem.** For every encoding, 4⌊n/3⌋ ≤ EncodedLen(n) ≤ 4⌊(n+2)/3⌋ and
3⌊m/4⌋ ≤ DecodedLen(m) ≤ 3⌊m/4⌋ + 2; base32's are 8⌊n/5⌋, 8⌊(n+4)/5⌋ and 5⌊m/8⌋ + 4. Each
domain is the preimage of the word, n ≤ 6917529027641081853 for base64. Encode and Decode index
`dst` unchecked, so each `where` is the bound over every encoding.

Not declared:
- **NewEncoding.** Its precondition, an alphabet of distinct bytes with no newline, is a property of
  a table's elements that the language cannot state at a host's parameter, so a call could panic.
  It is set aside for that reason.
- **WithPadding is declared at NoPadding alone.** −1 is no byte, so it cannot collide with the
  alphabet: a narrowing, as strconv's FormatFloat's.

## A wrong answer, fixed

`fmt.Println(1, utf16.EncodeRune(128578))` printed `1 55357`, one unit of the pair, where Go prints
both. The lowering of a call in a value position returned the call's first result whatever the
host returned: `v2h, _ := utf16.EncodeRune(…)`. The program's own tuple in the same position was
already refused ("is 2 values where one is wanted"). A host's product is several values (ADR
0090), so the call now yields all of them, and `single` refuses them as it refuses a tuple.

- **The emission step was byte-identical** on all 924 runs, so no program relied on the loss.
- **`TestAHostsProductIsSeveralValues`**: the pair taken apart prints `55357 56898`, and in a
  one-value position it is refused. Its planted fault, `PlantHostProductFirst`, builds the program
  and prints the wrong answer.

## What failed first

- **The interface rule, then the receiver rule, of the hand check.** Strict and WithPadding are
  methods of the value `base64.Encoding`, which a program reaches through the pointer the package
  hands it. Go's method set of `*T` holds `T`'s (the specification's "Method sets"). So the check
  now accepts a receiver `*T` where the host declares `T` (`pointerReceiver`), and its planted fault
  `PlantPointerReceiverAnyType` makes base64's receiver mistake pass
  (`TestThePointerReceiverRuleCanFail`).
- **A table result's element range narrowed** (utf16.Decode's scalars) is not one the check
  compares. It is declared as the host's int32, the claim stated in the header.
- **`where padding == -1`** went to the refinement layer, which does not read a host constant's
  value (`b64.NoPadding`). Written `-1 <= padding && padding <= -1`, it is a range obligation
  decided by the IR's intervals.
- **The first sample, 27 bytes of text, tested neither padding nor the URL alphabet.** It is now
  7 bytes, 0xFB 0xFF 0xBF among them: `TWFu+/+/Pg==` and `TWFu-_-_Pg`.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none measured; the emission step byte-identical |
| proofs | unchanged in the corpus |
| refusals changed | a host's product in a one-value position refused, where it was projected (none in the corpus) |
| compiler lines | `ir/lower.go` +12; the test 33 |
| language lines | targets/go: `unicode/utf16.oro` 45, `encoding/base64.oro` 111, `base32.oro` 96, `ascii85.oro` 47 |
| programs | `acceptance/encoding.oro`; its reference and base64's mistakes in `golib_test.go` |
| check lines | `tooling_test.go`: the pointer receiver and its fault, four entries |
| emitted text changed | none |
| rules made less general | none |
| coverage | the tool's packages 714 names, 431 declared, 60.4% |
| owed | NewEncoding's precondition; a host constant's value for the refinement layer |
