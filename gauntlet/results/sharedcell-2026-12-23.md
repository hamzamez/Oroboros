# A function whose calls may overlap, and the cell they share

2026-12-23. [ADR 0267](../../docs/decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md) built on Go, items 1 to 5; item 6, `oro check`'s report, is left. Program:
[examples/net/hits.oro](../../examples/net/hits.oro), a server that counts its visits.

```oro
fn hit(n ∈ 0..2^62 inout) (0..2^62) { if n < 2^62 { n := n + 1 }; n }
…
var n := 0
http.HandleFunc("/", fn(w, r) { ignore(fmt.Fprintf(w, "%d\n", hit(n))) })
```

is, in the handler,

```go
oroPpMain_slot1_mu.Lock()
v7 := int(oroPpMain_slot1_0)
v9 := (v7 < 4611686018427387904)
…
oroPpMain_slot1_0 = v10
oroPpMain_slot1_mu.Unlock()
fmt.Fprintf(v4, "%d\n", v10)
```

which is what a Go programmer writes: the lock around the step, and the page written with none held.

## What it is

- **A place is shared** where a function a host keeps touches it and the function's arrow is not `ordered`. A count does not make it safe: a function called once still runs beside `main`.
- **A step** is a call of a definition the place is lent to (`eval/step.go`). The lock is taken, the place is an ordinary one while the definition runs, it is stored in its set, and the lock given up. Several lent to one definition are taken in the order they are bound, so `swap(m, n)` and `swap(n, m)`
  take them alike and cannot wait for each other (Dijkstra 1968).
- **Refused**, each saying what to do: a read or a write outside a step, in `main` too; a step inside a step; in a step, a host call that is not pure, a loop not proven to end, an operation `-checked` traps; and in the function, anything held from outside whose type is not in `Shared`.
- **`abandon` in a step** gives the locks up before it, and nothing is stored.
- **`axiom T ⊆ Shared`** is said of ten of Go's types, each on its document's sentence (`gauntlet/stdlib/shared-go.txt`): its strings, `Regexp`, `Logger`, `Replacer`, `Time`, `File`, `Conn`, `Listener`, `sync.Map`, `sql.DB`. Go sets a Regexp's configuration methods aside, so `Longest` and `UnmarshalText`
  say `where self ↦ _ ensure self' ↦ _`: they need the object alone, and are refused once a handler has it.
- **Declared**: `http.HandlerFunc`, `HandleFunc`, `ServeMux.HandleFunc`. Five arrows gained `ordered`, as the decision said: flag's four and the browser's `addEventListener`.

## What failed first

- An `ordered` arrow gives its call variants that are lent buffers, and the kept ones got them too: a buffer lent for a call the function outlives. No program could reach one (a table in such a place is refused before), and there are none now.
- The language's own `Int` was asked for an axiom, being among the types a target names.
- `Map` in go/sync's axiom is a set the target knows as `go/sync.map`, and a name that names no type was called shared, so the evidence file's wrong spelling passed. Such a name is not shared now.

## What asks it

- `TestASharedPlaceIsTouchedByItsSteps`: 320,000 requests of 16 goroutines count to 320,000, each its own number, one in ten beside a step that ends in a panic. Faults: no lock, and counts are lost; the lock kept at a crash, and every later request waits for ever.
- `TestACallThatMayOverlapHoldsWhatIsShared`: six programs taken beside nine refused, each compiled with its rule's fault.
- `TestHitsCountsItsVisits`: the program over the network, 2,000 visits of 20 clients.
- `TestEverySharedTypeIsItsHostsSentence`, both ways, three faults; `TestEveryKeptCallbackIsCalledLater` asks the sentence of what is kept and `ordered`, and refuses a handler declared so.

Go's race detector, which the plan named, needs a C compiler Go accepts, and this machine has none: the counts are asked instead.

## Not built

- `oro check` saying where the order of the calls can change what a program prints (item 6), and with it the footprint's places (ADR 0269).
- A table, a map or a host's object in a shared place; a step that asks an object. A cache filled on a miss needs them.
- `http.Client`, `Transport` and `Server` in `Shared`: Go says the first two are safe, and a program writes their fields, which is not.
- An object reached through another it was put in is not followed: `Longest` of a Regexp taken back out of a `sync.Map` is not refused.
- The lock on windows and the JVM. The browser has one thread and needs none.

## Paid and bought

| | |
|---|---|
| bought | a program's own web handlers, 2 of the 8 functions Go runs elsewhere; the rest wait to be declared |
| the compiler | about 330 lines: the step 125, the check 200 |
| the language | no new word; `Shared` a set an axiom may name |
| made less general | a function given to a host that keeps it may no longer read or write its place itself unless the arrow is `ordered`: nothing in the corpus did |
| emitted text | none of the 388 programs changed, on Go and the browser, but the one renamed by the steps before |
| compile time | not measured |
