# net/netip's IPv6: an address is an integer below 2¹²⁸, 2026-12-13

By golib's method, after [golibnetip](golibnetip-2026-12-10.md)'s IPv4 half.

## The algebra

An address is one of [0, 2³²) ⊔ [0, 2¹²⁸). As16 and AddrFrom16 are the bijection with the base-256 digits, Next the successor and the zero `Addr`, no address, after the top; IPv4 embeds by
n ↦ ffff·2³² + n, and Unmap and As4 are its partial inverse. A prefix is an aligned interval, and **each class of IPv6 addresses is one of them**: multicast ff00::/8, private fc00::/7,
link-local fe80::/10, loopback ::1/128. String is a section of ParseAddr, and String ∘ ParseAddr a retraction onto RFC 5952's canonical texts.

## A panic the declaration had let by

`As4` **panics** on an IPv6 address and on the zero one. It was declared with no condition on 2026-12-10, beside a `ParseAddr` that reads both, so a correct-looking program of ours could stop
in Go's library; our own acceptance program called it on a successor, which past the top is no address.

Only the host knows which an address is, so its length in bits is a symbol of the logic, `spec bits(a ∈ Addr) (0..128)`, and whether it is an IPv4 one embedded another, `mapped(a)` (ADR 0200).
`As4` asks for `bits(self) == 32 || mapped(self)`; `AddrFrom4` gives the first, `Is4` and `Is4In6` decide them, `Next` keeps the length or answers none. The old program is refused as it
stood, saying so, and asks `Is4` now.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/netip6.oro` against `netip6Reference`.

| law | printed |
|---|---|
| As16 ∘ AddrFrom16 = id and Next is +1, at 200 integers over the whole range; 2⁶⁴ − 1 carries; nothing after the top | 200 0:0:0:1:: false 0 128 |
| **RFC 5952's text written in the language is the host's at each of the 256 patterns of zero groups**, and is read back | 256 |
| a text that is not canonical is normalized; `1::2::3` is none | 2001:db8::1:0:0:1 :: no address ::ffff:192.0.2.1 |
| the embedding and its inverse | true 0 1 false true |
| the four classes are their prefixes, at 256 addresses | 256 true true true true |
| a /61: its 2⁶⁷ addresses from first to last, not the ones beside | true true true false false false |
| a zone kept by the address, dropped by the prefix; /129 is none | fe80::1%eth0 eth0 fe80::1/64 false 1 |
| an address and a port; five bytes are no address | [::1]:8080 8080 0 false 16 |

## What it found in the compiler

**A correct program that did not build**: `c && bytes.Equal(ad.As4(a), …)`. Go's `[4]byte` is received in a variable and sliced, since Go slices no call's result (fixedtable-2026-12-09), and
as the second half of `&&` the call was written in place, an array where a slice is wanted. The expression printer has an answer for a call that cannot be an expression, and Go's had never
given it; such an arm is a block now (`PlantArrayInAnArm`, `cmd/gen/fixedarm_test.go`). No program of the corpus changes.

## Paid and bought

| | |
|---|---|
| compiler | three lines of Go's printer, and the fault |
| refusals changed | `As4` with nothing known of its address, refused; it was a panic |
| emitted text | none of the corpus's |
| declarations | net/netip 18 → 62 names of 80; five evidence rows |
| coverage | 2,051 → 2,095 of 2,936, 71.4% |

## Not built

- `MustParse*` (panics; `ParseAddr` and `expect` say it), the unmarshalers, the `Append*` forms.
- `Next`'s integer as a promise, `int(r) == int(self) + 1`: a symbol for the address's integer would carry it, when a program's proof needs it.
