# A message from outside every process, refused until the outside is built (2026-12-24)

Found by asking, for [outside-research](../../docs/outside-research.md), whether a library could have the clock from a target's own timer. It could be written, and was wrong.

## What was wrong

The scheduler ([processes](processes-2026-12-24.md)) is one thread with a queue only it touches, and an empty queue is "nothing can happen". A function the host keeps, or calls on another thread, was allowed to `send`, and its text puts the message in that queue.

| program, on main at 62c02efe | |
|---|---|
| `time.AfterFunc(300000000, fn() { send(me, 'tick) })`, then `receive` | stops: "nothing can happen", the timer still due |
| 20,000 of a microsecond, half a second of sleep, then the messages counted | 897 taken, one run |
| the same on the page, `window.setTimeout` | by the emitted text the loop throws before the page may call; not run |

## What is done

`send`, `start` and `watch` are refused in such a function, in it or in a function of the program it calls (`ir.fromOutside`), with the line and the host's function. One the host calls during the call, one after another (`ordered`), is on the process's own thread and stands: `sync.Map.Range`.

Test: `TestWhatIsDoneOutsideAProcess`, fault `PlantOutsideSends`. *Later the same day* `send` is let in there again, by a queue of its own ([outside](outside-2026-12-24.md)).

## Not built

The outside itself: a queue of its own, and a program that waits for it where its own is empty. It waits for hamza's decision on [outside-research](../../docs/outside-research.md) §6.

## Paid and bought

| | |
|---|---|
| wrong answers | one, messages lost and a program stopped, on Go; on the browser by its text |
| refusals | a process's operation in a function the host runs later or at once with others |
| compiler | about 60 lines |
| programs of the corpus, emitted text | to be compared by the emission step |
| compile time | one more walk of the functions given to hosts. Not measured |
