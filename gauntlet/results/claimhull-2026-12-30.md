# A variable is in the hull of what it is given, 2026-12-30

Roundelay, a game written on raylib, did not compile in 400 seconds with its functions compiled apart, and took 28 with every call written out. It takes 22 now.

## The cause

```oro
loop won = 0, … {
    …
    level == same -> again(won, …)                                     // handed on as it is
    else -> { w ∈ 0..600 = if won + 1 > 600 { 600 } else { won + 1 }   // raised, and said to be in a set
              again(w, …) }
}
```

`won` is in 0..600: it starts there, one jump hands it on and the other gives what is said to be in 0..600. The analysis did not find it. It climbs, a round at a time, and stops only at a constant the loop knows. The loop of a whole game knows 396 of them, or 788 with its functions apart, and a count raised by one stops at each on its
way. After thirty-five rounds the end was let go, to ∞. No later round takes that back, since the jump that hands `won` on unchanged gives ∞ again.

With every call written out the same ends were lost, and it did not matter. With the functions apart, three such counts were held as numerals of any length, 494 values with them, and the program went from 11,689 values to 75,156 in about a hundred analyses of up to 7 seconds. Then a claim failed, a function was asked for more, and it began again.

My first reading of this program, that nested loops were solved over again in each outer round, was wrong. The count of rounds showed it: 42 for the outer loop, and no power of the depth.

## The law

A variable of a loop is given one value where the loop starts and one at each jump. Each is followed back through what only hands a value on: a name for it, an arm of a choice, another variable of the loop or of one inside it. Where every road ends at a constant, at a value of outside, or at one said to be in a set, the variable is in the
hull of them, H = init ⊔ S₁ ⊔ … ⊔ Sₙ. No round is needed to know it: a value handed on is the value, and a variable handed to itself adds nothing.

It is used as one more place to stop (`ir/claimhull.go`): what a widening gives is met with H, where the round's own fact is inside H. The round that finds nothing new is asked as before, so H is believed of nobody, and no fact is wider for it. It is computed only where a widening passes the round's fact, once a variable.

## Tried and taken out

A program whose first decision finds an integer past every word opens the functions it calls, by the rule of the closing ([factor-research](../../docs/factor-research.md) §2). That question is asked when the program is complete, and there it is never true: choosing the representations answers a new decision, without the mark. Asked where it is known, it made
`examples/map/words.oro` better on windows, its one count in the word and all 55 loops proven where one of 65 was not, and it made three programs worse that hold such integers of their own: `text/expenses` compiled in 101 seconds for 35, both beside other compiles. So it needs to know which call hides the bound, and is in
[not-built.md](../../docs/decisions/not-built.md).

## Witnesses

`TestAVariableIsInTheHullOfWhatItIsGiven`: a loop that compares with forty constants, and a count raised under a claim or set back, started above, under two claims, and through a loop inside. Two of them are run, each value inside its fact. Planted, `PlantHullUnread`, the count has no end.

## Paid and bought

| | |
|---|---|
| compile time | Roundelay on windows, one run each: not done in 400 s, now 22 to 24; with every call written out 28 to 31 s before, 22 after. Of the corpus none: hills, touched and freight on Go and hills and pidigits on windows, each from an empty store, take the same within 6%, and the sum of the 488 examples on the browser and on the JVM is 1.00 of what it was (run beside each other, so rough) |
| emitted text | none: the 488 examples on each of the four targets, byte for byte. Of raylib's 88 programs three: Roundelay is compiled; Ouroboros holds no number of any length now, 18,747 lines of LLVM's text to 3,304 and 8 s to 2; Vitrail's functions are told narrower ranges |
| run time | nothing measured; nothing emitted changed |
| proofs | none lost |
| compiler lines | 150, half of them comment |
| owed | the times on a quiet machine |
