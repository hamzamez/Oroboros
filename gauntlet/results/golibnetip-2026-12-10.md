# net/netip's IPv4 half: addresses are integers, prefixes aligned intervals, nested or disjoint, 2026-12-10

**What it was.** A package new to the coverage list, chosen by its algebra; its IPv4 half, by golib's method (the names the
program uses).

**The algebra** (netip.oro's header).
- **An address is an integer.** An IPv4 address is an element of [0, 2³²), its four bytes the base-256 digits of b₀·2²⁴ +
  b₁·2¹⁶ + b₂·2⁸ + b₃. AddrFrom4 and As4 are the bijection between Array₄(0..255) and the addresses (fixedtable's Arrayₙ at
  both ends: `[4]uint8(b)` where `len(b) == 4`, and `ensure len(r) == 4`).
- **Next is the successor.** It carries through the bytes, Prev is the predecessor, and Compare and Less are the integers'
  order.
- **A prefix is an aligned interval.** A prefix of length l is the 2³²⁻ˡ addresses sharing the top l bits; Masked is its
  canonical form and Contains its characteristic function.
- **Prefixes form a tree.** Aligned intervals are nested or disjoint, so two prefixes overlap iff one contains the other.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/netip.oro`, and `netipReference` in golib_test.go.

| law | printed |
|---|---|
| As4 ∘ AddrFrom4 = id on 256 byte tables | 256 |
| Next adds 1 to the integer, Prev ∘ Next = id, a < Next(a), on 512 integers spread over [0, 2³² − 1); the carry, 10.0.0.255 → | 512 10.0.1.0 |
| of the 368 addresses from 56 below a /24 to 56 past it, the /24 contains 256; its canonical form and length | 256 10.1.2.0/24 24 |
| the /16 contains the /24's address, the two overlap both ways, two sibling /24s do not, the /16 contains the sibling | true true true false true |

The program's 26 operations and 3 loops are all proven, the integer view's claim `(0..2^32-1)` among them. Nothing failed
first. The host check reads the file, a planted wrong result refused.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | net/netip: `Addr`, `Prefix`, AddrFrom4, ParseAddr, PrefixFrom, Addr's As4, Next, Prev, Compare, Less, IsValid, String, Prefix's Masked, Contains, Overlaps, Bits, Addr, String |
| coverage | 1,794 of 2,336 → 1,812 of 2,416 (net/netip joins, 18 of 80) |

## Not built

- IPv6's half (As16, AddrFrom16), zones, AddrPort, the text and binary encodings, until a program needs them.
