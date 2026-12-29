# A text in a claim is no number

2026-12-29. A wrong proof in main, on every target, found while functions of the logic over texts were being designed.

```oro
fn one(n ∈ Nat) () ensure "a" < "b" { }
fn two(n ∈ Nat) () ensure "b" < "a" { }
export fn main() () {
    n = if time.unix() < 0 { 1 } else { 70 }
    u = array { 5, 6 }
    assert one(1)
    assert two(1)
    io.print_int(u[n])
}
```

It compiled: place 70 of a table of two. In a computation `"a" < "b"` was always refused ("Int is required here"); in a claim nothing asked.

**The cause.** To the prover a text is a number ι(s), another for another text and otherwise any ([textno](textno-2026-12-29.md)): sound where all that is asked is whether two texts are one. Each proof chooses its ι as it meets the texts. An order, a sum, or a number beside a text says something of ι and nothing of the text, so one proof gave `ι("a") < ι("b")` and another the reverse; `s == 1` held for whichever text came first.

**The rule.** A term of a claim has the sort of what it stands for, as a program's has: an operand's type, a table's element's, a host function's result, a quantified variable's set. `+`, `<`, `&` and the rest take numbers, a text is not compared with a number nor asked whether it lies in a range, and a host's function is given in a claim what its header says (`eval/claimsort.go`). Go's string of bytes is a text here too.

## An integer among anything is one

The same day, and never in main: `fmt.Println(n, x)`, x a double, printed n as `5.430005e+12`. The inclusion of an integer into a table of doubles ([f32ints](f32ints-2026-12-29.md)) read the type of the table `Println` is given, and that table is one of anything. A table given where the host's empty interface stands has entries of no set, and each is left as it is. The acceptance program of `time` told; no program of the corpus prints an integer beside a double by Go's own `Println`.

## Paid and bought

| | |
|---|---|
| compiler | about 130 lines |
| language | an ill-sorted claim is refused, which was accepted or left undecided |
| emitted text, counts | the corpus's by the check |
| witnesses | `TestATextInAClaimIsNoNumber`, its fault the program above; `TestAnIntegerAmongAnythingIsOne` |
| compile time | a term's type read at each comparison: owed |
