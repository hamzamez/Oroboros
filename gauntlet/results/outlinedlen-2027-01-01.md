# A length read of a table given back, and four witnesses, 2027-01-01

The night check on `ad074cd04` ran every planted fault and five tests failed. None was a wrong answer, and mending one of them found one.

## The wrong answer

```oro
m = len(os.Args())
a = array { if m < 9 { t[i] } else { 0 } : i ∈ 0..9 }
loop n = 0 { n >= 3 -> (); else -> { row(a, n * 2000000000000000000 + n, 8 + n); again(n + 1) } }
```

On Windows the second row printed nine zeros. On Go it was right. The arguments' table is given back once `m` is known, which is right, for nothing reads it after. `row`'s loop asks `m < 9`, and is made a function of its own (ir/outline.go). That function was given the table and not `m`, and asked its length of memory given back: the allocator's own number by then.

**Why.** A comparison is made again inside a block's function, and the length it compares with it, since the facts of its arms must be read off it (W6). On LLVM `len t` reads t's storage, so since 2026-12-04 a length is made again only where its table is alive at the block, "free in it as written". An arm that knows `len(t) < 9` names t, by a π. So t was free in the block and passed for alive.
A π is a fact about a value. It reads nothing, and the pass that gives tables back rightly does not count it.

**Now** a table is alive at a block where a statement of the block reads it, through a π or not. What only the arms' facts name is handed to nobody, and those facts go.

**And it is asked.** W11, that nothing reads a table after its release, is checked where the releases are placed, before the outliner runs, and both faults of this kind were made by the outliner. Its last clause is asked again after. The first try asked the whole of W11 and could not fail: by then a release is a call of the target's term, `term.lang.release`, and W11 looks for
`release`. The fault, left on, is what showed it. `storageOp` says which operation a term is, and with it the clause refuses the program.

`oro build` still gave a right program with the fault on and the clause asked: where the first way of compiling is refused it takes the second. The test asks the first way alone.

Over the 489 examples on Windows one text changes, `map/words`, where a function is given a length and not the table it is of. The table was alive there. So none of our programs read freed memory.

## The five witnesses

| test | why it failed | now |
|---|---|---|
| `TestAProductGrowsWithItsFactor` | the rule it holds follows from a newer one ([remainder](remainder-2026-12-31.md)) | the rule is deleted |
| `TestTheRowIsTwoCarryChains` | its table was written out in the program; the compiler folds such a table into the loop, which is no row of a table from outside then, so two faults changed nothing | the table hangs on the program's arguments and is stored. Written the first time without being stored, it showed the wrong answer above |
| `TestTheServerIsAskedForWhatTheAddressSays` | its draw had 9 right addresses, and it asks for 10 | 12 are always there |
| `TestAListIsWhatWasPutBeforeIt` | a fault lost the first eight pairs of a pool as it grows, and the draw read none of them | it loses every pair |
| `TestMetronomeInABrowser` | two of six beats before the page's wait was over, with every processor at work; right alone, four times | as it was |

Two of the five rested on a draw, which the rule for a planted fault forbids, and passed for a month.

## Paid and bought

| | |
|---|---|
| bought | a wrong answer closed, in main since 2026-12-04, on Windows; W11's last clause asked where it was broken twice; a rule of the prover less |
| compile time | 489 examples on Windows, two compilers at one moment: 0.995 of what it was |
| run time | not measured; a length handed over and not read again |
| refusals changed | none of the corpus |
| emitted text | one example on Windows |
| lines | the compiler 80 more and 34 fewer |
| rule made less general | none |
