# A folded value's effect is kept on the JVM (2026-12-08)

**A wrong answer**, found measuring a static loop run by staging ([staticloop-research](../../docs/staticloop-research.md)) and
then reproduced on the shipping compiler:

    use java/System as sys
    export fn main() {
        sys.out_println(461012207434663396)
        sys.out_println(15165116331320844334)    // printed nothing
    }

## The cause

The printers' law, a closed value is its literal (`ir/plan/laws.go`'s `Fold`), writes a folded value where it is read and
skips the statement that made it. The JVM printer looked the statement's result up through its alias (`p.pl.Res`), and
`System.out.println` answers its argument, so its value is aliased to the argument; where the argument was closed, a constant of
the unsigned word past the signed one (U's literal built from its decimal pieces, `u64* u64+`), the call was taken for a closed
value and not written, and the program's last value, read from the call, was the constant. Go's and JavaScript's printers look
the statement's own result up, which no call's is, and print the call. A statement that does something besides its value is
not a closed value whatever its value is: the JVM printer now skips it only where the call has no effect (`CallEffect`).

How long: since the printers' laws were shared (ir/plan/laws.go, 2026-12-03); the corpus has no program printing a closed
value past S on the JVM, so nothing showed it.

## Witness and planted fault

`cmd/build/foldeffect_test.go`, **TestAFoldedValuesEffectIsKept**: the program above prints both numbers on the JVM; under
**`java.PlantFoldedEffectDropped`** the second is gone.

## Paid and bought

- **Emitted text**: none in the corpus (byte-identical); the program above prints its second line through BigInteger's
  unsigned reading, as a value of U is printed.
- **Proofs, refusals, compile time**: none changed.
- **Lines**: 8 in `ir/java/java.go`; the test 45.
