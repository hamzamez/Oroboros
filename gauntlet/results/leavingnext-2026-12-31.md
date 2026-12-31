# What stands between the library and its names outside `next`

2026-12-31. The document is [leaving-next-research](../../docs/leaving-next-research.md): 46 modules, what each says and who asks it, its programs, targets and times, its names, the order they can leave in, and seven questions for hamza. This is
what was done to write it, and the small things that stood in the way and asked for no decision. Nothing is renamed or moved.

**Three wrong answers in `next/json` were found and mended**, by asking the sentences the library says of itself.

## 1. What was done

| | |
|---|---|
| `next/keyed` has its bench | `gauntlet/library/oro/keyed.oro`, by hand in Go and in C: Dijkstra's over n places and four roads from each, begun at another place each round. The four forms answer alike at 50, 1,000 and 10,000 places, and a fault planted is seen. **Not timed** |
| three benches have another size | `fenwick` 10,000 → 100,000, `heap` 1,000 → 10,000, `texts` 1,000 → 10,000 (§2) |
| laws that nothing asked | nine tests, `cmd/build/librarysays_test.go` (eight) and `ir/staged/poolorder_test.go` (one), §3 |
| `examples/text/expenses.oro` by `csv.records` | tried and **not done** (§4) |
| the move out of `next` | tried on a copy: all 43 examples that use it are accepted (§5) |

## 2. A round whose branches are learned

A bench whose input is the same each round teaches the processor its branches, where they are few enough to be kept, and the time is then of what it remembers. The main session measured it of `fenwick`: at 3,000 elements 16 or 34 µs a round for the
same instructions, by where the code landed, and no difference at 100,000.

So each bench by hand in C was run twice: its input as it is, and drawn anew for each round, the drawing taken off by a form that only draws. Cycles, pinned to one P-core, the least of five; twice in all, the machine shared. New over same:

| | size | new input over the same | |
|---|---|---|---|
| `fenwick` | 3,000 | 1.87, 1.94 | learned |
| | 10,000 | .87, 1.07 | |
| | **100,000** | .99, 1.02 | |
| `heap` | 1,000 | 1.43, 1.37 | learned |
| | **10,000** | 1.14, 1.08 | |
| | 100,000 | 1.13, 1.17 | so what is left at 10,000 is not learning |
| `texts` | 1,000 | .84, **.45** | as `fenwick`: one of two times, by chance |
| | **10,000** | 1.01, 1.04 | |
| `sorting` | 10,000 / 100,000 | .93, 1.04 / .98, .98 | no change |
| `relation` | 10,000 / 100,000 | 1.01 / .99 | once |
| `chars`, `union`, `fold`, `csv` | as they are | .97, 1.14 / 1.00 / .93 / .97 | `chars` twice, the others once |

`ring`, `sequence`, `format`, `gcd`, `random` and `keyed` draw or begin anew each round. `hex` and `matrix` have no branch on what they read. `reach` begins at another place. `parsing` repeats its input and was not measured: its text is of one row written over, which no size mends.

The times of [library-byhand](library-byhand-2026-12-27.md) for `heap` and `texts` are of the old sizes, and `texts`' 4.21 on Windows is one of those that depended on chance. They are owed again.

## 3. What the library said

| test | what is asked | the faults seen |
|---|---|---|
| `TestAnyValueIsReadFromItsJson` | 60 random values of a set with every part, their texts with every byte below 32: read back the same, and JSON to Go | a control character as it stands; one of the short letters another's |
| `TestALetterOfTwoHalvesIsRead` | `\ud83d\ude00` is one letter, half of it � | the second half asked as the first |
| `TestAnOptionOfAnOptionIsNoJson` | refused, written and read, for its reason; one in a table in one is not | the library before |
| `TestAnyValuesTextIsTheValueInAProgram` | what `show` writes of eight random values stands in a second program, equal to them | a backslash as it stands |
| `TestRowsAreReadFromTheirSheet` | 20 sheets of random rows, but that `'some("")` is read `'none` | a truth value the other way |
| `TestASeedIsOfOneNumber` | the number is found again from the state, by each step's inverse, of 205 numbers with the ends | the upper half cut, a factor that is even |
| `TestAnErrorIsLedOnAsFunctionsAre` | `err_map`'s two laws, of 50 | the function applied twice |
| `TestANameTheRulesHaveNotIsRefused` | a misspelt name given to `told`, `rows`, `name_word` | the library before, of the last |
| `TestAPoolBeginsWhatCameFirst` | one worker that dies at some of its work, eight programs in 40 orders each | the last that came is first |

Each runs on Go; those of random values on Windows and in the browser's engine too, `show`'s second program and the pool's world excepted.

**Wrong answers, all in the library:**

1. `json.text` wrote 27 of the 32 control characters as they stand. That is no JSON, and `json.read` refused it, so a value was lost.
2. `json.read` read a letter past U+FFFF, written as two halves, as two �, and said nothing.
3. `json` took an Option of an Option: `'some('none)` was written `null` and read as `'none`.

Beside them, `prolog.name_word` made a word of the number −1 of a name that is not there; and `csv.records` was **refused** in a program larger than the test's: its table is of `rows - 1`, and that there is a row was not said.

## 4. `expenses` by its rows' record

18 lines shorter, 153 → 135, and left as it is, for two reasons:

- **It would mean less.** An amount written `"-1,250.5"` is refused by a `D(2, …)`, and the program reads it now. A row that ends before its category is counted under no name where it is now refused with its line.
- It is compiled in more than twice the time on Windows with the store warm. One run each, seconds, nothing in the store and then warm: Go 11.6 → 22.1, 2.5 → 3.7; Windows 28.8 → 41.4, 8.4 → **19.7**. The browser and java refuse both forms, java after 139 and 191.

## 5. The move, tried

The library copied with `next/` struck out everywhere, the modules one folder up. 43 of 43 examples accepted. Five compared by their Go text: four the same, `num/period` with other names of functions, in another order. A `ring.oro` of one's own beside a program that says
`use ring` is read in the library's place, and the refusal does not say so: question 1.

## 6. What failed first

- `show`'s second program was refused: `t == array { }` where t is of pairs and of a length known only when the program runs, *`==` between (a value, Bool) and a value*. Of numbers it is taken. **The compiler's, not mended**; the smallest is in §7.
- The mended `json` compiled `json/fleet` in twice the time on Go, 10.0 → 20.2 s: the two halves were read in the loop, in four places. In one function it was 5.0 → 6.5, and
  javac refused `TestAVariantIsReadFromJson`, a method past the JVM's 64 KB; with the four digits read by a loop and not written out it is taken, and the time is as it was.
- A helper of `json` had a body `csv` has, and `TestTheLibrarySaysAThingOnce` said so. One of `prolog`, named `named`, was hidden by a `named` of a function around it, and was seen by the emitted text alone.
- A test that asks `planted.Due` said `t.Parallel()`, which `./planted` refuses.

## 7. Not built

- **`t == array { }` of a table of pairs**, refused:

  ```oro
  use io
  use os
  set T = Array(0..9 × Bool)
  fn same(t ∈ T) (Bool) { t == array { } }
  export fn main() () { n = len(os.Args()); io.print_int(if same(array { (k, true) : k ∈ 0..n % 9 }) { 1 } else { 0 }) }
  ```
- `show.text` of a record that holds a function is refused with a hole where the set's name should be: *whether  ⊆ Int is not known*.
- The times `next/` owes: `keyed`, `stat`, `compare`, `ways`, `rules`, `split`, `utf16`, `json`, `calendar`; and `heap` and `texts` again.
- The logic does not open `result.err_map` of a function given, so its laws are run and not proven.

## Paid and bought

| | |
|---|---|
| bought | three wrong answers mended; one refusal lifted, two made; nine laws asked; a bench; three benches that time their code and not its place |
| compile time | `json/fleet`, warm, in turn, tests running beside it: Go 6.1 → 6.5 s, the least of three; Windows 11.8 → 11.0, of two. No difference is claimed |
| code size | `json/fleet` 1,635 → 1,668 lines of Go, 17,126 → 16,738 of LLVM |
| emitted text | `json/fleet` on Go and Windows. `types/infer` on Windows in the names of two functions alone, and on Go not at all. **The baseline is to be accepted with these** |
| run time | not measured; `json.text` asks the same one question a byte |
| test time | nine tests, some 5 minutes with their faults, 74 to 124 s of it `TestRowsAreReadFromTheirSheet` and 49 `TestAnyValueIsReadFromItsJson` |
| compiler, language | nothing |
| rules made less general | none |
