# Short tests are asked first: 2026-12-26

hamza: "didn't we gain anything in full check time?" A full check that ran all day beside other work had not ended after 2 h 13 min, where one with the machine to itself passed its compiler step in 48.

## Where the time went

- **Memory.** It began with 5.1 GB for its tests, where the one of 48 minutes had 12.5. Two groups were stopped for want of it and began again. The memory was in other hands: a library's worker, and comparisons of every program made beside it.
- **Failures said late.** Seven tests failed over the two hours, each a test behind the change. One counts the fields of a struct and takes no time at all; it was in a group with long ones, and the longest group is asked first (Graham's LPT).
- **The size of the batch**: nearly every test read something it changed.

## What is changed

Of 2,665 tests, 1,777 take three seconds or less, 19 minutes of one processor among 258. They are groups of their own now, asked before the others; each half is longest first (`inOrder`, `shortTest`). A list schedule ends within total/m + the longest test in whatever order (Graham 1966), so the order costs at most the last processors' idling.

And a rule of work: nothing heavy runs beside a full check.

## Paid and bought

- **Bought**: two of the seven failures would have been said in the first minutes. The other five take 30 to 80 s each, and are among the long.
- **Paid**: up to four more test processes a package; some 30 lines of `cmd/check`. No test left out: the plan is asked to hold each once (`TestShortTestsAreAskedFirst`, `PlantLongestFirst`).
- **Not measured**: a whole check with it, on a free machine.
