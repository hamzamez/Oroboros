# A named slice type is a table, 2026-12-10

**What it was.** The debt crypto/ed25519 left (golibed25519-2026-12-10): Go's `type PrivateKey []uint8` declared as a set of
its own, with conversions to reach its bytes, because the hand check knew no other way.

**The algebra.**
- **A named slice is a table, as values.** Go's assignability says a value of `[]uint8` is assignable to `PrivateKey` and back,
  because their underlying types are identical and one of them is unnamed. So the name adds no values and takes none away, and
  `PrivateKey` is Array(0..255).
- **A method needs the name.** A method is found only on the named type, so a receiver taken as a table is converted in the
  template, `ed25519.PrivateKey(%s).Seed()`. This is the rule a named integer type already had at its receiver,
  `time.Duration(%s).Hours()`.
- **A set that names a host type is a claim.** `set PublicKey = Array(0..255)` in `go/crypto/ed25519` says what Go's type is,
  so it is owed a check, as a function's header is.

## Built

Everything is in the hand check (gauntlet/stdlib/tooling_test.go); nothing changed in the compiler.

- **`namedTable`.** The manifest's `pkg P, type NAME []ELEM` is read. A hand argument or result that is a table of a range
  inside ELEM's agrees with the host's NAME.
- **The receiver rule.** A receiver that is a named slice, taken as its table, must be converted in the template.
- **`aliasesAgree`.** Each `set N = …` of a checked module whose N is a type of the manifest is judged: a named slice must be a
  table of a range inside its element's, and anything else is reported, since no alias of it is justified. It found nothing
  to report in any hand file but ed25519's.
- **ed25519 uses all three.** NewKeyFromSeed, Sign and Verify take and answer tables, each length a `where` or an `ensure`;
  `PrivateKey.Seed` has a table receiver; `PublicKey` and `PrivateKey` are `Array(0..255)`. `PublicKeyOf` and
  `PrivateKey.Bytes`, the conversions that stood in, are gone with their exemptions.

## Witnessed

`TestANamedSliceTypeIsATable`:
- ed25519 as declared passes, functions and sets.
- Sign taking a table of 0..65535 is caught.
- `PublicKey = Array(0..65535)` is caught.
- Under `PlantNamedTableUnread`, the declaration as written is refused, both its functions and its sets.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none changed: the acceptance program prints the same two lines |
| compiler, language lines | none; the hand check about 90 lines with the test |
| declarations | ed25519's 2 conversions gone and 2 exemptions with them; its sets now checked |
| coverage | 1,831 of 2,477, unchanged (the types and Seed declared as before, now as tables) |
| rules made less general | none: the check accepts a pair it refused, justified by Go's assignability |

## Not built

- A named slice whose element is no integer (`color.Palette`, a `[]Color`), still declared with its conversion `PaletteOf`. It
  waits for a table of a host type at a parameter that a program asks for.
