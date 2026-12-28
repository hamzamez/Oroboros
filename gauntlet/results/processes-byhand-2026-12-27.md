# Processes against the same programs by hand

2026-12-27. **Timed on a quiet machine on 2026-12-28.** On Go a process takes 0.04 to 0.37 of the time of a goroutine and a channel, and 0.68 where a table is sent; in the browser it is as fast as an async function or up to 2.8 times faster; on Windows it is as fast as a queue by hand for two programs, and 1.2, 1.4 and 4.5 times slower for three. What [processes.md](../../docs/spec/processes.md) and [processes-2026-12-24](processes-2026-12-24.md) say is owed. The programs are in [gauntlet/processes](../processes/README.md).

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

The machine was quiet before and after. 15 rounds, 2026-12-28 00:59, commit 863cd56b9; go1.27.5 windows/amd64, node v26.12.1, clang version 23.1.4.

- before: 1% of the processors busy before ours, the calibration 703 ms against the 687 of a quiet machine, 21.9 of 31.6 GB free, on mains;
- after: 0% of the processors busy before ours, the calibration 718 ms against the 687 of a quiet machine, 22.0 of 31.6 GB free, on mains.

### ping: a question and its answer, 2 messages

| host | form | on | steps | run, ms | ns a step, least | median | ours to it, least | median | processors |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Go | Oroboros | one P-core | 10,000,000 | 126 | 12 | 11.9 |  |  | 1.0 |
| Go | Oroboros | all | 10,000,000 | 125 | 11.8 | 12.1 |  |  | 1.0 |
| Go | channels | one P-core | 1,000,000 | 285 | 279 | 281 | 0.04 | 0.04 | 1.0 |
| Go | channels | all | 1,000,000 | 435 | 429 | 443 | 0.03 | 0.03 | 1.5 |
| Go | lock | one P-core | 10,000,000 | 122 | 11.6 | 11.7 | 1.03 | 1.02 | 1.0 |
| browser | Oroboros | one P-core | 2,000,000 | 130 | 46.8 | 53.3 |  |  | 0.9 |
| browser | Oroboros | all | 2,000,000 | 121 | 40.8 | 42.6 |  |  | 1.0 |
| browser | mailbox | one P-core | 2,000,000 | 300 | 131 | 132 | 0.36 | 0.40 | 1.0 |
| browser | mailbox | all | 2,000,000 | 259 | 110 | 115 | 0.37 | 0.37 | 1.1 |
| browser | calls | one P-core | 20,000,000 | 322 | 14.1 | 14.2 | 3.32 | 3.74 | 0.9 |
| Windows | Oroboros | one P-core | 10,000,000 | 63 | 5.94 | 5.97 |  |  | 1.0 |
| Windows | queue | one P-core | 20,000,000 | 118 | 5.71 | 5.73 | 1.04 | 1.04 | 0.9 |
| Windows | calls | one P-core | 50,000,000 | 173 | 3.38 | 3.42 | 1.76 | 1.75 | 1.0 |
| Windows | threads | all | 100,000 | 36 | 311 | 484 | 0.02 | 0.01 | 1.8 |

### begin: a process begun, its one message, its end

| host | form | on | steps | run, ms | ns a step, least | median | ours to it, least | median | processors |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Go | Oroboros | one P-core | 10,000,000 | 140 | 13.4 | 14.4 |  |  | 0.9 |
| Go | Oroboros | all | 10,000,000 | 145 | 13.9 | 14.7 |  |  | 1.0 |
| Go | channels | one P-core | 1,000,000 | 338 | 332 | 371 | 0.04 | 0.04 | 1.0 |
| Go | channels | all | 1,000,000 | 296 | 289 | 295 | 0.05 | 0.05 | 3.0 |
| Go | slots | one P-core | 1,000,000 | 228 | 222 | 223 | 0.06 | 0.06 | 1.0 |
| Go | slots | all | 1,000,000 | 277 | 270 | 292 | 0.05 | 0.05 | 2.7 |
| browser | Oroboros | one P-core | 2,000,000 | 157 | 59.4 | 59.2 |  |  | 1.0 |
| browser | Oroboros | all | 2,000,000 | 135 | 49.2 | 49 |  |  | 1.1 |
| browser | mailbox | one P-core | 2,000,000 | 244 | 103 | 126 | 0.58 | 0.47 | 1.0 |
| browser | mailbox | all | 2,000,000 | 250 | 107 | 118 | 0.46 | 0.42 | 1.0 |
| browser | all | one P-core | 2,000,000 | 178 | 70.9 | 74.5 | 0.84 | 0.79 | 1.0 |
| Windows | Oroboros | one P-core | 10,000,000 | 99 | 9.53 | 10.7 |  |  | 1.0 |
| Windows | queue | one P-core | 20,000,000 | 158 | 7.68 | 7.8 | 1.24 | 1.37 | 1.0 |
| Windows | calls | one P-core | 50,000,000 | 152 | 2.94 | 2.96 | 3.24 | 3.61 | 1.0 |
| Windows | threads | all | 5,000 | 118 | 22,795 | 25,821 | 0.00 | 0.00 | 2.1 |

### pool: a piece of work, of 50 steps of a generator, and 2 messages

| host | form | on | steps | run, ms | ns a step, least | median | ours to it, least | median | processors |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Go | Oroboros | one P-core | 2,000,000 | 273 | 134 | 134 |  |  | 1.0 |
| Go | Oroboros | all | 2,000,000 | 274 | 134 | 134 |  |  | 1.0 |
| Go | channels | one P-core | 1,000,000 | 372 | 365 | 367 | 0.37 | 0.37 | 1.0 |
| Go | channels | all | 1,000,000 | 609 | 603 | 639 | 0.22 | 0.21 | 2.6 |
| Go | counter | one P-core | 2,000,000 | 310 | 152 | 153 | 0.88 | 0.88 | 0.9 |
| Go | counter | all | 2,000,000 | 76 | 35 | 37.4 | 3.83 | 3.60 | 6.5 |
| browser | Oroboros | one P-core | 1,000,000 | 707 | 668 | 674 |  |  | 1.0 |
| browser | Oroboros | all | 1,000,000 | 695 | 657 | 659 |  |  | 1.0 |
| browser | mailbox | one P-core | 1,000,000 | 706 | 669 | 763 | 1.00 | 0.88 | 1.0 |
| browser | mailbox | all | 1,000,000 | 659 | 620 | 625 | 1.06 | 1.05 | 1.1 |
| browser | calls | one P-core | 1,000,000 | 524 | 487 | 492 | 1.37 | 1.37 | 1.0 |
| Windows | Oroboros | one P-core | 2,000,000 | 244 | 120 | 120 |  |  | 1.0 |
| Windows | queue | one P-core | 2,000,000 | 267 | 131 | 133 | 0.91 | 0.91 | 1.0 |
| Windows | calls | one P-core | 2,000,000 | 261 | 128 | 129 | 0.94 | 0.93 | 1.0 |
| Windows | threads | all | 5,000,000 | 176 | 34.3 | 35.8 | 3.51 | 3.36 | 7.5 |

### table: a table of 1,000 numbers made, sent and added up, and the answer

| host | form | on | steps | run, ms | ns a step, least | median | ours to it, least | median | processors |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Go | Oroboros | one P-core | 200,000 | 139 | 665 | 674 |  |  | 1.0 |
| Go | Oroboros | all | 200,000 | 193 | 937 | 986 |  |  | 1.3 |
| Go | channels | one P-core | 200,000 | 203 | 986 | 1,004 | 0.68 | 0.67 | 1.0 |
| Go | channels | all | 200,000 | 357 | 1,753 | 1,809 | 0.53 | 0.54 | 1.5 |
| Go | lock | one P-core | 200,000 | 87 | 402 | 404 | 1.66 | 1.67 | 0.9 |
| browser | Oroboros | one P-core | 100,000 | 321 | 2,822 | 2,989 |  |  | 1.0 |
| browser | Oroboros | all | 100,000 | 256 | 2,190 | 2,237 |  |  | 1.2 |
| browser | mailbox | one P-core | 100,000 | 408 | 3,676 | 3,698 | 0.77 | 0.81 | 1.0 |
| browser | mailbox | all | 100,000 | 326 | 2,902 | 3,006 | 0.75 | 0.74 | 1.2 |
| browser | calls | one P-core | 100,000 | 153 | 1,143 | 1,231 | 2.47 | 2.43 | 0.9 |
| Windows | Oroboros | one P-core | 1,000,000 | 215 | 211 | 215 |  |  | 1.0 |
| Windows | queue | one P-core | 1,000,000 | 156 | 152 | 153 | 1.39 | 1.40 | 1.0 |
| Windows | calls | one P-core | 1,000,000 | 130 | 125 | 127 | 1.69 | 1.69 | 0.9 |

### store: a question of a map of 50,000 keys and its answer, from one of 100 clients

| host | form | on | steps | run, ms | ns a step, least | median | ours to it, least | median | processors |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Go | Oroboros | one P-core | 2,000,000 | 59 | 26.5 | 26.8 |  |  | 1.0 |
| Go | Oroboros | all | 2,000,000 | 60 | 27.3 | 27.4 |  |  | 1.0 |
| Go | channels | one P-core | 2,000,000 | 623 | 308 | 312 | 0.09 | 0.09 | 1.0 |
| Go | channels | all | 2,000,000 | 1005 | 499 | 543 | 0.05 | 0.05 | 2.9 |
| Go | lock | one P-core | 2,000,000 | 53 | 22.8 | 23.6 | 1.16 | 1.14 | 0.9 |
| Go | lock | all | 2,000,000 | 168 | 80.5 | 92 | 0.34 | 0.30 | 2.9 |
| browser | Oroboros | one P-core | 3,000 | 45 (short) | 2,695 | 2,601 |  |  | 1.0 |
| browser | mailbox | one P-core | 2,000,000 | 449 | 206 | 295 |  |  | 1.0 |
| browser | mailbox | all | 2,000,000 | 417 | 190 | 193 |  |  | 1.2 |
| browser | calls | one P-core | 2,000,000 | 147 | 54.5 | 69.3 |  |  | 1.0 |
| Windows | Oroboros | one P-core | 10,000,000 | 281 | 27.7 | 27.9 |  |  | 1.0 |
| Windows | queue | one P-core | 10,000,000 | 65 | 6.1 | 6.21 | 4.54 | 4.49 | 0.9 |
| Windows | calls | one P-core | 10,000,000 | 47 | 4.26 | 4.37 | 6.50 | 6.39 | 1.0 |

<!-- end of numbers -->

## What they say

Against the form of the same algorithm, on one P-core, the least times:

| program | Go, channels | the browser, a mailbox | Windows, a queue |
|---|---:|---:|---:|
| ping | 0.04 | 0.36 | 1.04 |
| begin | 0.04 | 0.58 | **1.24** |
| pool | 0.37 | 1.00 | 0.91 |
| table | 0.68 | 0.77 | **1.39** |
| store | 0.09 | none (finding 1) | **4.54** |

- **On Go and in the browser no process of ours is slower than what one writes there with the same shape.** Its processes take turns on one thread as calls, where a goroutine is put to sleep and woken at each message.
- **That is also what it lacks.** `pool` by a counter on every processor of Go takes 35 ns a piece of work where ours takes 134, and by threads on Windows 34 where ours takes 120: 3.8 and 3.5 times. Processes between threads are not built ([concurrency-research](../../docs/concurrency-research.md)).
- **Three gaps on Windows, profiled on 2026-12-28.** `store` (4.5) is **the compiler's**: an entry of our map is 24 bytes, its state, its key and its count a word each, 3 MB in all, where C has two numbers of four bytes in 1 MB; two fifths of the time is the one load that asks whether a place is taken, which misses the cache. The key's set and the count's say that four bytes do. `table` (1.4) is **the compiler's**: the numbers and their sum are held in words, two to a vector, though their sets keep the sum below 2³¹, 1,000 numbers of at most 2²¹; whether the compiler has that as a fact was not asked. `begin` (1.2) is spread over the scheduler, and no one cause was found.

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
