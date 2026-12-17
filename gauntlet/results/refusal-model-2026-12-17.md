# A refusal says where its claim is false (2026-12-17)

The plan's fifth item. A refusal says what was required, and on its `known:` line what the facts at that point give (the book's
finding 312). It did not say values. The quick decision has had a model in hand since quicksat-2026-12-15: the values its search
ends on, integers, satisfying every formula it read whole.

## The algebra

A refusal's last attempt asks whether the facts F, with the goal negated, ¬g, have a model. When the quick decision finds one,
its values satisfy every fact of F and falsify g, so they are **a counterexample to the argument**. The `known:` line says F's
facts in the program's names; the values are said after it, in the same names.

F over-approximates the program: a loop is its summary, a product its envelope, a table's elements their hull. So a model of F
is not always an execution. The values are false *for what is known*, which is what the line's place says. Checking them
against the program, by running it there (CEGAR's feasibility), is a production interpreter the compiler does not have: the
IR's interpreter is the tests'. It is not built here.

## What was built

- **`presburger.Context.Model`**: the quick decision with its values kept, within so many choices, answered only where it
  decides Sat (integers, every formula read whole), and each formula asked of the values again before they are answered.
- **`falseAt`** (`ir/known.go`): a model of the last attempt's hypotheses, the negated goal first, its named variables in the
  program's names, the goal's own first, at most eight. `Claim.Instance` beside `Claim.Known`.
- **The refusal** says it as a third line, `false at: n = 10`.

## What failed first

The first form said `false at: i = 0, len(t) = 1` for `t[i]`'s `i < len(t)`, which is no counterexample. Composing a refusal
asks the prover again: does the conjunct follow alone, does its negation? Each attempt writes the claim's `Known` and its model.
The known line was protected, taken (`whole`) before those questions, and the model was not, so it was the last question's model
of the goal itself. Now the values go with the line they belong to (`knownSaid(msg, k, at)`), taken where it is.

A second rule was written and taken out: a name said by the goal's own variable, for a binder and its π-renaming of one name.
No program found it doing anything (the facts equate a π-name with its source, so a model gives both one value), and a rule
nothing witnesses is not kept as one. The goal's variables are still said first, as presentation.

## Examples

```
gen-f: g requires n < 10, which does not follow here
  known: 0 <= n, n <= 20
  false at: n = 10

gen-f: t[i + j - 100] is an indexing, and i + j - 100 < len(t) does not follow
  known: 0 <= i, i <= 100, 0 <= j, j <= 100, 149 < i + j, i + j <= 200
  false at: i = 100, j = 50, len(t) = 50

gen-share: `/` requires people != 0, which does not follow here
  known: 0 <= people, people <= 10
  false at: people = 0
```

## Witness

`TestARefusalSaysWhereItIsFalse`: three refusals. Each line is read back and its values put into the claim, which must be false
there. `PlantInstanceWithoutGoal` models the facts alone, and says `n = 0`, where `n < 10` holds. `PlantInstanceUnsaid` says
nothing.

## Paid and bought

- **Refusal texts:** every refusal whose last attempt the quick decision models gains its third line. The check counts the
  changes and the book's quoted refusals still hold, since the book compares the lines it quotes. Chapter 2's "A refusal like
  this one has two lines" is now three (the exchange's L123).
- **Compile time:** one quick decision more for each refused claim, on the hypotheses already asked; refused programs alone pay.
  Unbounded, it took `TestTheSieveIsProven`, whose planted faults refuse many claims, from 40 s to 213 s (the check's review:
  508 s under load against 107 recorded). It is bounded as the prover bounds its own large questions: at most `QuickChoices`
  choices, and no model asked of more than 300 hypotheses. The test is 40 s again, and a refusal past the bound says no values.
- **Compiler lines:** +30 in `presburger/lazy.go`, +60 in `ir/known.go`, +10 in `ir/prove.go`. Test +85.
- **Not built:** the values checked by running the program there (an interpreter for the compiler), and values where the
  quick decision finds no whole model (a ∀ it takes as true, a bound past its limit).
