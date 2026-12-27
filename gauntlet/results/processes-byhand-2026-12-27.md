# Processes against the same programs by hand

2026-12-27. **A draft: the programs, the method and what was found on the way are here, and the times wait for a quiet machine.** What [processes.md](../../docs/spec/processes.md) and [processes-2026-12-24](processes-2026-12-24.md) say is owed. The programs are in [gauntlet/processes](../processes/README.md).

```bash
go run gauntlet/processes/bench.go
```

## The method

- **Five programs, one algorithm each, in every language.** The numbers they pass are made by a generator modulo 2³¹ − 1, so no compiler can foresee an answer, and every form prints the same one.
- **Every run's answer is asked**, the timed ones too, against a plain loop in `bench.go`. A wrong one ends the whole and writes nothing. `-plant` shows it: `bench: WRONG ANSWER: ping Windows queue pinned at 12345 says 837734121, and it is 837734120`, status 1.
- **What is timed is a whole process**, from its start to its end. The same process with nothing to do is timed beside it in each round, and taken off. What is told is the time of one step.
- **Sizes differ where a step costs far more in one form than in another**, so that a run is long enough to time and under the three seconds after which this machine slows a process down. A step of ping, begin, pool and table costs the same at any size. `store`'s does not, since its map fills, so all forms of a host have one size, but for finding 1.
- **Rounds are interleaved**: 15, each running every form once, each beginning at another place of the list. The least and the median are told, and the ratio of each. What is under 15% is no difference, and a form that ran less than 20 ms over its floor is marked *short* and has no ratio.
- **A form of one thread is pinned to one P-core**, the one `cmd/check` pins to, before its first instruction. Go and Node have threads of their own beside the program's, for memory and for compiling, so theirs and ours are timed free too. The forms with many threads are timed free, Go's also pinned. "Processors" is the time of all of them over the time that passed.
- **The machine is written down**: how busy it was, the check's calibration loop against its time on a quiet machine, the free memory, the mains. Where it was not quiet the tables say that they are no result.

**What a form without messages shows.** `lock` and `calls` are not the program's shape. They are what one writes who sees that nothing here has to wait, so their ratio is what a process costs over none. `channels`, `mailbox` and `queue` are the same algorithm as ours, and theirs is the ratio to be judged.

## The numbers

"Ours to it" is our time over that form's: under 1, ours is faster.

<!-- numbers: written by gauntlet/processes/bench.go -->

*Not taken yet.*

<!-- end of numbers -->

## What they say

*To be written: each gap over 15% against a form of the same algorithm, profiled, and named as one of three: the memory model; not built; compiler work.*

## Found while preparing

Seen on a busy machine, by day. The ratios are large, and are the size of it and no more.

**1. A process that keeps a map lists all its keys at each `len`, in the browser. Compiler work.** `store` was to answer 100,000 questions in the browser and was stopped after more than a minute. A map made and used in one function has its count beside it ([maps.md](../../docs/spec/maps.md) §8.2); one a process holds comes out of its record at each message, and its count does not come with it, so the text says `Object.keys(m).length`. The keys
of this program are all different, up to 20,000, and the times are of whole processes, once each:

| keys | the map in a process | the same loop in `main` |
|---:|---:|---:|
| 5,000 | 1,266 ms | 159 ms |
| 10,000 | 5,601 ms | 159 ms |
| 20,000 | 27,919 ms | 167 ms |

```oro
use int
use io

set ToCount = 'key(0..2^31-2) ∪ 'end(Address(Nat))

fn counts() () receive ToCount {
    var m := map(65536)
    loop {
        receive {
            'key(k) -> { if len(m) < 65536 { m[k] := 1 } else { () }; again() }
            'end(to) -> send(to, len(m))
        }
    }
}

export fn main() () receive Nat {
    c = start(counts())
    loop i = 0 { i >= 20000 -> (); else -> { send(c, 'key(i * 40009)); again(i + 1) } }
    send(c, 'end(self))
    receive { k -> io.print_line(int.decimal(k)) }
}
```

A map with a capacity owes `len(m) < c` at each store, so every process that fills one meets this, `examples/processes/room.oro` and `front.oro` among them. `store` is timed at 3,000 questions in the browser until it is mended, and has no ratio there.

**2. A message costs the browser three times what it need be. Compiler work, two causes**, each tried by changing the emitted text by hand and running `ping` at 3,000,000, three times each: 1,136 to 1,180 ms as emitted.
- `cut(v, 0)` at each turn's end is `v.length = 0` (`targets/js/proc.oro`), and V8 gives the storage up and takes new at the next `push`. Go's and Windows' keep theirs. Emptied by `pop`, with the next change too: 379 to 399 ms.
- A process's place is its name `% 67108864`, a residue of a double, since a name may pass 2³¹. For a number that is not negative `& 67108863` is the same, by ECMAScript's ToInt32, which keeps what is modulo 2³². That alone: 814 to 961 ms. `begin` went from about 900 ms to 600 by this one, and to 530 by both.

The mailbox by hand took 803 and 832 ms there, so today ours is slower than an async function's and need not be.

**3. A set told by a formula is no set of a message. Not built.** `Few` may be a parameter's set and may be a constructor's in a variant given to a function, and `receive` refuses it. The adder of `table` asks `len(t) <= 1000` itself for this reason. As a case of `gauntlet/notbuilt.txt`:

```
## separation-in-a-message go
A separation as a set of messages, or among what one carries (ADR 0061, 0272).
refused: "what its process takes is a set"
use io
use int
set Few = set { t ∈ Array(0..9) : len(t) <= 3 }
fn p(to ∈ Address(Int)) () receive Few { receive { t -> send(to, len(t)) } }
export fn main() () receive Int { a = start(p(self)); send(a, array { 1, 2 }); receive { n -> io.print_line(int.decimal(n)) } }
```

The refusal says `#sep(t, …) is none`, which is a word of the compiler's and none of the program's.

**4. Known already**: a store under a key that is there owes room all the same (maps.md §3.4, "presence is not yet a fact"), so `store`'s map is given 65,536 places for its 50,000 keys. And a folder named `go` beside a program is read as a layer of the target Go, so what is by hand is in `hand/`.

## Paid and bought

- **Paid**: five programs of 20 to 43 lines, fifteen by hand, and one that times them. No compiler line, no emitted text, no rule.
- **Bought**: the numbers, once taken; findings 1 and 2, which no test of a construct saw.
- **Not measured**: memory; a page in a browser, since Node runs its engine and no page; the times of ours on Go over several processors, since a program's processes take turns on one.
