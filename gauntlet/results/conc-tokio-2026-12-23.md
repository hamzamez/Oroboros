# The ring on Tokio

2026-12-23, [conc-ring](conc-ring-2026-10-04.md)'s ring on Tokio 1.52.3 (rustc 1.100.1, `-O3`, one codegen unit, `lto`), `experiments/concurrency/tokio/`: a task is an async block over a bounded `mpsc` channel of 16, as the goroutine is over a channel of 16. Two passes, each case its own process, medians of 7, ns a hop. A check ran beside them, so read the
ratios; Go's figures were 275, 9.3, 5.7 and 2.0 on a quiet machine in October, and agree.

| | T = 1 | T = 100 |
|---|---:|---:|
| Tokio, 16 threads | 187 to 188 | 15.5 to 16.0 |
| Tokio, one thread | 124 to 127 | 68 to 69 |
| goroutines, 16 threads | 257 to 258 | 9.3 to 9.7 |
| step functions, one thread, in Rust | **3.7 to 3.8** | **1.7** |
| step functions, one thread, in Go | **5.9** | **2.0 to 2.2** |

An idle task waiting on a channel of its own is **1,066 bytes** in the allocator, the channel most of it: Tokio's documents give a task 64. A step function's record was 76 to 152.

**What it says.** A Tokio task is a state machine as ours would be, and its hop is still 30 times ours on one thread. That is not the machine but what is around it: a channel any thread may use, its atomics, its waker and its semaphore, on one thread too. The step functions here pay for none of it, **and could not be used from two threads**; what that costs is not measured, and is the question. The
steps do no work, so this measures the scheduling and no server.

**Paid and bought.** No compiler or language line, no emitted text. Bought: the reference that is itself stackless, and Rust's own form of ours, 3.7 against Go's 5.9.
