# net/mail: String a section of ParseAddress, its normalization a retraction, 2026-12-10

**What it was.** A package new to the coverage list, chosen by its algebra.

**The algebra** (mail.oro's header).
- **An address is a pair** (name, addr-spec).
- **String is a section of ParseAddress:** Parse ∘ String = id on addresses. String quotes a name where it must and RFC 2047-encodes
  it where it is not ASCII.
- **So String ∘ Parse is an idempotent normalization** of address text, a retraction onto the texts String writes: two texts of one
  address are written alike.
- **A message is a header and a body.** The header is a map from canonical keys, read whatever the key's case.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/mail.oro`, and `mailReference` in golib_test.go.

| law | printed |
|---|---|
| Parse ∘ String = id: "José Ñandú" written by RFC 2047, read back name and address, written alike | =?utf-8?q?Jos=C3=A9_=C3=91and=C3=BA?= <jose@example.com> true true true |
| String ∘ Parse idempotent: a spaced, unquoted text normalized once | "Bob Smith" <bob@example.com> true |
| a text with no addr-spec | refused |
| a key in any case; a missing key ""; the body after the header; a missing Date ErrHeaderNotPresent | Hello a@b.example true the body not present |
| RFC 5322's date read to its instant | 1136239445 |

## What failed first

- **A relevant error bound and not used.** io.ReadAll's error is a value of a relevant type, so the program discards it with
  `ignore`.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | net/mail: Address, Message, Header, ErrHeaderNotPresent, AddressOf, ParseAddress, ParseDate, ReadMessage, Address's String and fields, Message's fields, Header's Get and Date |
| coverage | 1,913 of 2,695 → 1,923 of 2,710 (net/mail joins, 10 of 15) |

## Not built

- ParseAddressList and AddressList: a Go table of `*Address`, not built at a host boundary for host pointers (gif's EncodeAll's
  wall too).
- AddressParser, with mime's WordDecoder.
