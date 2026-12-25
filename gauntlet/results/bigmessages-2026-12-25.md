# A message holds a number past the word (2026-12-25)

A process could be sent a number of any size only where no number of its messages passed the machine's word. `set M = 'num(0..2^200) ∪ 'stop` was refused on every target, about "a rung above the host's word", a sentence that names nothing the program wrote. It is built on Go, in the browser and on windows.

```oro
use io
use int

set M = 'say ∪ 'stop

fn p(to ∈ Address(0..2^100)) () receive M {
    loop i = 0 { receive { 'say -> { send(to, 2^99 + i); again((i + 1) % 9) }; 'stop -> () } }
}

export fn main() () receive 0..2^100 {
    e = start(p(self))
    send(e, 'say)
    send(e, 'say)
    a = receive { x -> x }
    b = receive { x -> x }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(a + b)))  // 1267650600228229401496703205377
}
```

## The rule

Two processes are compiled each by itself, so what travels between them cannot be held as either of them would choose alone. **The message's declared set chooses the representation**, as an entry point's header does (ADR 0079): inside a process a number is held as its proven fact allows, and where it is sent or received it is held as its set says.

| target | a set past the signed word | a set in the unsigned word |
|---|---|---|
| Go | `*big.Int` | `uint64` |
| browser | `BigInt` | `BigInt`: its unsigned word is a pair of digits, no value of the host's |
| windows | a numeral of any length, K(ℕ\*)'s | the same |

On windows a function alone would take limbs of a fixed width, chosen by its own largest number. Two processes choose two widths. So a process whose messages hold such a number, or that is begun with one, is on numerals of any length whole.

What such a message holds is given back as a table is: a numeral is a table of digits, counted where it goes to two.

## What failed first

- **A wrong answer, in the draft only.** A process begun with 2^150 + 9 whose messages held no such number still chose limbs of its own width, base 2²⁴, and read digits `main` had written in base 2⁶⁴: it answered 585609 for 746633. The rule had been asked of the messages and not of what a process is begun with.
- **A second wrong answer, in the draft only, and no test of mine saw it.** The digits of a number received were typed as integers, with no set, and such an entry is taken to be a signed word. A digit is as large as 2⁶⁴ − 1. `2^150 - 1` was read as another number; every number I had tried had small digits. It showed as a refusal of a program that should have compiled, whose facts were compared with those of one that did.
- **A number sent to two processes, and put in a table by each, was freed twice.** What a table of such numbers holds is that table's alone, and is freed with it without asking who else has it. So a number another process may have is copied where it is put in a table; an entry of a table that is sent was copied already.
- **What a crash gives back was not always made.** An `abandon` inside a loop that builds a table gave back that loop's own result, which nothing had made. The verifier refused it (W2). The rule of [shares](shares-2026-12-25.md) asked whether the crash may come after the value; it asks now that the value is made before it.
- **A constant's digits were written again at each place that reads them**, as a small number is. A guard then asked the length of one table and its arm read another, and the function did not verify (W6). They are one table to each stretch of a process.
- **A loop begun with what the process is begun with** was typed as a table, and `%` of it refused.
- **`int.decimal` of such a number in a process was refused**: the numerals' own text function is not proven to end by the prover. That it ends is the target's to answer for, not each program's.

## Tests

`TestAMessageHoldsANumberPastTheWord`: ten programs on three targets, and eight planted faults, one for each rule above. `TestWhatAMessageHoldsIsGivenBack` has five more ways a number of this kind goes from one process to another, each asked of the heap.

## Paid and bought

| | |
|---|---|
| bought | a process may be sent, and begun with, a number of any size, on every target |
| compile time | owed: the machine ran the full check |
| run time | owed. A program none of whose messages passes the word is emitted as before |
| memory | a thousand rounds of each of the five ways leave nothing in the heap; they had left 64 bytes a message |
| refusals | the sentence about the host's word is gone for these sets |
| language | none |
| rule made less general | none |

## Not built

- A message whose set is `Int`, sent a number past the word, is refused still, in the old words: `Int` in a message is held in the word. By ADR 0147 `Int` is ℤ at an entry point; whether a message's is asks a decision, since every such message would then be held exactly.
- A table of such numbers, or of texts, in a message is held for good.

## The text's copy is gone

A text given and kept had two rules: a copy, `c ++ ""` (law-2026-12-14), and since [shares](shares-2026-12-25.md) a share. The share runs first and leaves the copy nothing to do. The copy is deleted, with its planted fault: the faults that watched it now ask with no share. 136 programs of the corpus compile for windows to the same text without it, and 200 random programs of texts, 800 runs, allocate and lose what they did with it: seven of them lose a cell or more, the same seven, the same cells. Those leaks are open, and are not this rule's.
