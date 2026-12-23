# Research: a function the host keeps, and the first of concurrency

*2026-12-22. The plan's item, for hamza's decision (§8), with [concurrency-research](concurrency-research.md) §7's six questions. Built: §9's step 1 ([gokept](../gauntlet/results/gokept-2026-12-22.md)). It rests on
[ADR 0133](decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md) (a window procedure and its state), [ADR 0193](decisions/0193-the-browser-is-a-layer-over-js-declared-by-its-own-names.md) and [browser-research](browser-research.md) §2 (`kept`, built on JavaScript),
[ADR 0143](decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md) (a callback during the call) and [ADR 0081](decisions/0081-concurrency-is-typed-processes.md) (typed processes).*

**The answer in short.** There are two kinds of kept function, and only one is new. One is run inside a later call the program makes, on its own thread: that is the browser's `kept`, already specified, and Go lacked only the printing.
The other is run by the host on a thread of its own, while the program runs: a web server's handler. For that one the language already has the process it needs. **A cell in `main`, written only by definitions it is lent to, is a Mealy machine**, and
where all it does is answer calls, a lock around its step is its whole implementation. The first web server needs no new construct: two markers in a declaration, and rules that refuse.

## 1. The program

```
fn hit(n ∈ 0..2^62 inout) (0..2^62) { if n < 2^62 { n := n + 1 }; n }

export fn main() {
    var n := 0
    http.HandleFunc("/", fn(w, r) { k = hit(n); ignore(fmt.Fprintf(w, "%d\n", k)) })
    ignore(http.ListenAndServe("localhost:8080", http.DefaultServeMux()))
}
```

Tried today, it is refused at one place: `HandleFunc` is not declared, since what it does with the function cannot be said. The rest is today's language.

## 2. When the host runs it

A function f given to a host at time t₀ has activations a₁, a₂, …. What the program may assume of them is their order among the program's own events, Lamport's *happens before* (1978), which is the host's to promise.

| kind | the activations | Go's, of the 27 undeclared | state of it |
|---|---|---|---|
| **during** the call | between the call and its return | none left | built (ADR 0143) |
| **later**, `kept` | inside a later call the program makes, on its thread | `flag.Func` and its three kin, at `Parse`; `image.RegisterFormat`, at `Decode`; `color.ModelFunc`; json's four; `AddCertWithConstraint`; `testing`'s three `Cleanup`s: **14** | built on JavaScript and Go |
| **elsewhere** | on the host's thread, unordered with the program and with each other | `http.HandleFunc` and the mux's, `time.AfterFunc`, `context.AfterFunc`, `WaitGroup.Go`, `RegisterOnShutdown`, `AddCleanup`, `ClientConn.SetStateHook` (*"in a separate goroutine"*): **8** | not built; the wall |
| not one of these | | `T.Run`, elsewhere while its caller waits, so *during*, once; `sync`'s three `Once…`, which answer a function; `GetOption`, which never calls it: **5** | |

## 3. Later, on the program's own thread

Browser-research's Theorem 1 holds as it stands, since its premise is that the host keeps the code and nothing of the browser: a cell f captures must outlive its scope, so it is `main`'s, a static slot. Its §3 too: any host call may run f, so a slot's fact outlives none.
**On Go it is a variable of the package and a closure of Go's.** No decision is needed, and it takes 14 of the 27.

*On its thread* is the thread of whoever makes the later call. In a program with one, that is the program's; where §4's functions run too, `image.Decode` in a handler runs the registered decoder there, so in such a program a kept function's cells follow §5 as a handler's do.

## 4. Elsewhere: what the function may touch

Two activations, or one and `main`, now overlap. The rule that makes the program's reasoning survive is concurrent separation logic's (O'Hearn 2007; Brookes 2007): `{P₁} C₁ {Q₁}` and `{P₂} C₂ {Q₂}` give `{P₁ ∗ P₂} C₁ ‖ C₂ {Q₁ ∗ Q₂}`, **where neither writes what the other
touches**, and what they share is a resource with an invariant, held by one at a time. ADR 0261's calls are triples with a frame already, so this is a rule about frames and no new logic. Each thing f captures is one of these:

| captured | why it is sound | the rule |
|---|---|---|
| a number, a text, a table, a record of them | nothing writes one: `x ∗ x = x` | allowed, as it is at the call |
| a cell of `main`'s | a resource, its set the invariant | §5 |
| a buffer | written, and by whom is not said | refused, as `kept` refuses it now |
| a host's object | the host says: Go's own words are *safe for concurrent use by multiple goroutines* | allowed where its type is declared so, refused else (§8, C) |
| what the call gives f, `w` and `r` | the activation's own | allowed, and not kept past it |

An object may be shared for either of two reasons, that it never changes (`time.Location`) or that it locks itself (`http.Client`, `log.Logger`, `sql.DB`), and the program need not know which. It is Rust's `Sync`, and Pony's `val` and `tag` together. This is where
the type whose objects never change was left to ([persistent](../gauntlet/results/persistent-2026-12-22.md)), and the mark it needs is this one, weaker and in the host's own words.

## 5. The shared cell is a process

A `var s` of `main`'s with an invariant S, touched only by definitions it is lent to, `fn step(s ∈ S inout, i ∈ I) (O)`, is δ : S × I → O × S. That is ADR 0081's Mealy machine, with its state's set, its initial value and one step for each message; the definitions' names are the message type's
constructors, and `step(s, i)` is a **call**, a send with a reply used once.

**Theorem (a process that only answers is a lock).** Let a machine be reached only by calls, each step ending and calling no function that reaches the machine again. Then running each call's step on the caller's thread, one at a time, has the behaviours of a mailbox read by a thread of its own.
*Why.* In both, the calls are taken in some total order that respects each caller's own, and the state and replies are the fold of δ along it: each is linearizable (Herlihy and Wing 1990) to the same machine. The caller waits for its reply in both, so nothing it does can tell where the step ran. It is
Lauer and Needham's duality (1979) of message-passing and monitors, with Hoare's monitor (1974) on the one side. ∎

Measured on this laptop, Go, 300,000 calls, three runs that agree (the check ran beside them, so read the ratios):

| a step that adds one | one caller | 16 at once |
|---|---:|---:|
| `sync.Mutex` around it | **14 ns** | 125 to 175 ns |
| a goroutine with a mailbox, and a reply channel | 460 ns | 514 to 528 ns |

So on Go this process is a lock, 32 times cheaper alone and three times under load. A process with a mailbox of its own is wanted where a caller does not wait (`send`), where a step waits, or where it acts by itself; none of those is in the first program.

**What is owed**, each a refusal with a planted fault:
1. **Every touch is a step.** Outside a definition it is lent to, a read `n` is a step that answers the whole state, and a write is refused: `n := n + 1` in the handler is two events, and an update between them is lost.
2. **S holds after each step**, which is owed today of a slot.
3. **A step ends**: its loops proven, as `oro check` proves 1,765 of 1,813 of the corpus.
4. **A step cannot wait for itself**: it calls nothing that may run a kept function or take another cell. First rule: a step's host calls are pure, or on objects it owns. Two cells lent to one definition are taken in the order they are declared, which cannot deadlock (Dijkstra's hierarchy, 1968).
5. **Nothing known of the cell outlives the step**, in `main` too, once the host has the function.
6. **A step that crashes gives the lock back** and stores nothing, δ's failure being no state.

## 6. What a crash is there

`abandon` on Go is `panic`. In a handler, `net/http` recovers it, logs it, and serves the next request, so *the program ends* is false there. ADR 0081 has the word for what happens: the crash ends **the process it is in**, the activation, and the host is its supervisor, `one_for_one`. In a function of `time.AfterFunc`
nothing recovers it, and it ends the program, a supervisor that restarts nothing. So the meaning is one, *abandon ends its process and tells its supervisor*, and which supervisor is the host's declaration to say. A program of one process is unchanged.

## 7. The other targets

- **Browser**: one thread, so `kept` is all there is, and a page needs neither a lock nor §5's rules. A worker is a process with its own state and `postMessage` its mailbox: later.
- **Windows**: the window procedure is *later*. *Elsewhere* is `CreateThread` and the thread pool, a slot and an `SRWLOCK`: the same rules, printed when a program asks.

## 8. Decided by hamza, 2026-12-22 ([ADR 0267](decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md))

The word `kept` goes the same day ([ADR 0268](decisions/0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md) item 3): it is what an arrow with no `f' ↦ _` says. A with maps included, B and C in their second form, D, and of the six questions the first and the fourth; the second, third and fifth wait for a program.

**A. A shared cell is written by lending it, and is a process** (§5), with no new word: `hit(n)` in a handler. *Recommended.* The other way is a word, `process counter { … }`. It would say in a construct what `inout` says; it is wanted when a process has a mailbox of its own, and can be added
then with this as its case of one caller at a time.

**B and C, without their words** (hamza asked whether `concurrent` and `shared` are sugar for something more general). They are, and what is more general is here already.

*B is the absence of `ordered`.* Write I for the state a kept function touches and P, Q for what a call gives it and gets back. Called one after another, {I ∗ P} f {I ∗ Q}: I is handed from each call to the next. Where two calls may overlap no one hands it on, so the proof of f may keep only what can be duplicated, a triple under Iris's □, and I stands behind a lock.
`ordered` is the promise of one after another ([ADR 0192](decisions/0192-a-visitors-calls-are-its-answer.md) item 2), and by [ADR 0261](decisions/0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md) what a declaration leaves unsaid is the top. So `kept` alone may overlap, and `kept` of an `ordered` arrow is what is built today: the four of `flag` and `addEventListener` say it.
A `concurrent` forgotten was a wrong program; an `ordered` forgotten refuses one. What `ordered` says of *during the call* goes to the lack of `kept`, and `calls K` stands beside both: a function run once may use up what it is given, as a goroutine does.

*C is a set.* `Shared` is the values the right to use which may be duplicated **and is the same in every process**. The second half is needed: Rust's `Cell` may be aliased and not shared between threads. A number, a text and a table are in it, and a record is where its leaves are, derived; of a host's type it is said by the axiom there is, `axiom Client ⊆ Shared`, with the host's sentence.
A method that needs the object alone says so as `GlobalUnlock` does, `where self ↦ _`: Go's Regexp is safe to share "except for configuration methods", which a mark of the type could not say.

The sources: Iris's own library (`is_lock` persistent, a triple boxed, a fork's not), Rust's reference and its `Sync`, Chajed's notes on Go's mutex. RustBelt's paper was not read, only what is written of it.

**D. `abandon` ends its process, not always the program** (§6). *Recommended.* The alternative, `os.Exit` wherever a handler abandons, keeps the old sentence and takes a server down for one bad request.

The six of concurrency-research §7, of which the first program needs only the first and the fourth:

| | question | recommended | because |
|---|---|---|---|
| 1 | is determinacy reported? | **yes**, by `oro check`, never refused | it is computed (one caller, or steps that commute, as a count's do), and a program that is not determinate cannot be tested by its output |
| 2 | a full mailbox | **the sender waits** | it is the only one of the three that loses no message and needs no code at each send; a send that answers instead can be had beside it. No mailbox in the first program |
| 3 | Erlang's scan, or typed ports | **typed ports** | a scan costs the mailbox's length at each receive, and hides a message nobody takes; a port's type refuses it. Not in the first program |
| 4 | preemption | **a step's loops are proven to end** | the proof exists for 97 in 100 of the corpus's loops, and a counter costs every iteration of every loop |
| 5 | a supervisor's intensity | **in messages handled** | a clock makes every supervised program nondeterminate |
| 6 | the first program | decided: a web server with a shared counter | |

## 9. In what order it is built

Each a step with its program and planted faults.
1. **`kept` on Go** (§3), with `flag.Func`: a program's own flag, a span with weeks and days. **Built.**
2. **Calls that may overlap, and `Shared`**, with a handler that has no state: it reads its request and answers. **Built** ([sharedcell](../gauntlet/results/sharedcell-2026-12-23.md)).
3. **The shared cell**: the server with its counter, tested by many clients at once, the count at the end their number. **Built** (the same).
4. **`oro check` reports determinacy.** **Built** ([orderreport](../gauntlet/results/orderreport-2026-12-23.md)).
5. Then ADR 0081's processes with a mailbox, whose program is the supervised pipeline (concurrency-research §6, M2).

**What would prove this wrong**: a server whose step must wait, on a file or another cell, to be right; then a lock is held while it waits, and the process needs its own thread. A cache filled on a miss is such a program, and should be written before step 5.

## References

Brookes, *A semantics for concurrent separation logic* (2007). Dijkstra, *The structure of the "THE" multiprogramming system* (1968). Herlihy and Wing, *Linearizability* (1990). Hoare, *Monitors* (1974). Lamport, *Time, clocks, and the ordering of events* (1978).
Lauer and Needham, *On the duality of operating system structures* (1979). O'Hearn, *Resources, concurrency, and local reasoning* (2007). Clebsch et al., *Deny capabilities for safe, fast actors* (2015).
