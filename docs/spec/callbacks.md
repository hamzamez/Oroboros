# Callbacks — what refusing closures actually costs

hamza's question: the Windows API, Go and JavaScript all use higher-order functions. Does refusing
closures cost us access to them?

**Short answer: much less than it looks, and the current refusal is broader than the design needs.**
Three tiers, and only the third is a genuine closure.

> **How a declaration states a callback's shape** is decided by
> [ADR 0053](../decisions/0053-the-arrow-is-a-claim-on-a-host-parameter.md)
> ([arrow-research.md](../arrow-research.md)): the parameter's set is a claim, a λ's header without a
> body, meaning a function space Π(P). R with markers for call count, escape and no captured buffer.
> A function the host returns is a host type whose eliminator is application, not a callback.
>
> **Tier 1 is researched** in [callbacks-tier1-research.md](../callbacks-tier1-research.md)
> (2026-11-18, no decision): a callback applied only during the call is a second-class value, a
> region of the call read as a loop whose trip count is the host's; its markers a usage in 𝕌 and an
> order; §4's buffer hazard belongs to escaping callbacks. The window procedure, an installed
> handler, is [callbacks-research.md](../callbacks-research.md).

> **Tier 2 is decided for the window procedure** by [ADR 0133](../decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md)
> (hamza, 2026-11-18, on [callbacks-sketches.md](../callbacks-sketches.md)): a closed λ or a
> definition at a claim's field, lifted and printed at the claim's C convention
> ([llvm.md](llvm.md) §6c); its state a cell in scope that the λ captures, lent to every host call
> in the scope. §7 below states it.

---

## 1. The refusal is broader than "no closures"

A **closure** is a function value carrying an environment — free variables from an enclosing scope,
outliving it. A **function pointer** is a function value with *no* free variables. Every one of our
four hosts can express a function pointer; three can express a closure.

Today we refuse both, with one message:

```lisp
(def twice  (fn (x) (go.* x 2)))
(def get-fn (fn (a) twice))
```
```
gen: a bare abstraction reached the emitter: (fn (x) (go.* x 2))
  This is an escaping closure.
```

**`twice` is not a closure.** It has no free variables, and it is exactly `func twice(x int) int`
in Go, `twice` in JavaScript, a static method on Java and a label on x86. The diagnostic is wrong
and the refusal costs more than [ADR 0018](../decisions/0018-immutable-values-linear-buffers.md)
needs, which is only that a *buffer* cannot be captured.

---

## 2. Three tiers

### Tier 1 — the lambda is written at the call site, and the HOST closes over it

This is most callback APIs, and it needs **no function values in our language at all**.

```lisp
(go.go     (fn () body))                    →  go func() { body }()
(go.defer  (fn () body))                    →  defer func() { body }()
(sort.Slice a (fn (i j) less))              →  sort.Slice(a, func(i, j int) bool { return less })
(js.addEventListener el "click" (fn (e) b)) →  el.addEventListener("click", (e) => { b })
(js.setTimeout (fn () b) 100)               →  setTimeout(() => { b }, 100)
```

The lambda never becomes a value in *our* residual. It sits in a **structural position** — the same
kind of position a `loop`'s body or a `let`'s continuation sits in, which the backends already read
positionally and never treat as a value (§14.1 of [tables.md](tables.md)). The backend emits the
body inside the **host's own** lambda syntax, and **the host does the capture**.

That last point is the one that matters: Go's closure, V8's closure and the JVM's lambda are all
free to us and are exactly what hand-written code would use, so the result is at parity by
construction rather than by analysis.

**What it needs:** a *callback hole* in the template language — a `%s` that receives a lambda's
parameter names and its emitted body rather than an expression. That is a mechanism the target file
format does not have and is not a language change.

**On x86 there are no lambdas**, so a callback hole must lower differently: emit a separate
procedure and pass its address, with captures made explicit (§2.2). That is a backend difference,
not a capability gap.

### Tier 2 — a function pointer, no capture

```lisp
(win.EnumWindows my-callback context)
(js.addEventListener el "click" on-click)
(qsort a n size compare)
```

A top-level definition with no free variables, referenced by name. All four hosts have this and
none of them needs a heap environment.

**And the Win32 API is designed for exactly this.** C has no closures, so every Windows callback
takes a bare function pointer plus an explicit context word:

```c
BOOL EnumWindows(WNDENUMPROC lpEnumFunc, LPARAM lParam);
HANDLE CreateThread(…, LPTHREAD_START_ROUTINE lpStartAddress, LPVOID lpParameter, …);
void qsort_s(…, int (*compare)(void*, const void*, const void*), void *context);
```

The `LPARAM` / `lpParameter` / `context` **is the environment, passed explicitly**. So the OS API
that looks most hostile to a closure-free language is the one best suited to it — the C convention
*is* closure conversion done by hand, and it is what we would have had to invent.

The same convention appears wherever C does: POSIX `pthread_create`, `bsearch`, signal handlers,
`SetConsoleCtrlHandler`, window procedures.

**What it needs:** the ability to reference a top-level function by name in an argument position —
that the emitter emits `twice` as a real function and passes `twice` rather than inlining it. This
is *not* a closure and should not be refused. It is the cheapest thing in this document to fix and
the one with the clearest payoff.

### Tier 3 — a genuine closure that escapes

```lisp
(def make-adder (fn (n) (fn (x) (+ x n))))      ; n is captured and outlives make-adder
```

**Refused, and it stays refused.** This is what needs a heap environment, and it is what
[g6](../derivations/g6-escaping-closures.md) priced and
[ADR 0018](../decisions/0018-immutable-values-linear-buffers.md) depends on not existing.

The mitigation, where the host would have used one, is the Tier 2 convention: pass a function and a
context explicitly. That is not a workaround — it is what C, Win32 and every OS API already do.

---

## 3. What is actually lost

Going through the APIs that matter:

| | reachable? | how |
|---|---|---|
| **Windows** callbacks — `EnumWindows`, `CreateThread`, `SetConsoleCtrlHandler`, `WndProc` | **yes** | Tier 2; the API already passes context explicitly |
| **Go** `go func(){}`, `defer func(){}` | **yes** | Tier 1 — these are *syntax*, not values |
| **Go** `sort.Slice`, `http.HandleFunc`, `sync.Once.Do`, `time.AfterFunc` | **yes** | Tier 1 |
| **JS** `addEventListener`, `setTimeout`, `fs.readFile`, `.then` | **yes** | Tier 1 |
| **Java** `Runnable`, `Comparator`, `CompletableFuture` | **yes** | Tier 1 |
| **JS** array methods — `map`, `filter`, `reduce`, `sort` | Tier 1, and **we do not want them** | measured **3.6×–133× slower than a loop** (js-toplevel-2026-08-18) |
| **Go** `strings.FieldsFunc`, `TrimFunc`, `IndexFunc` | Tier 1 | |
| storing a handler **in a table** for dispatch | **no** | needs Tier 3 |
| a **partially applied** function handed to the host | **no** | needs Tier 3 |
| currying, function factories, combinators as values | **no** | needs Tier 3 |

**The pattern: a callback written at the call site is reachable; a callback *manufactured* and
handed over is not.** Almost every host API is the first kind, because almost every host API is
called from the place that knows what to do.

And one of the "losses" is a win already measured: the JS array methods are declared in
`targets/js/methods.oro` and recorded as uncallable, and
[js-toplevel-2026-08-18](../../gauntlet/results/js-toplevel-2026-08-18.md) puts them at **3.6× to
133× slower than a loop**. The one thing the language cannot reach on that host is the one thing
not worth reaching.

---

## 4. Two hazards to write down before any of this is built

**A callback body must not capture a buffer.** If a lambda body is emitted inside a *host* closure,
the host closure captures our locals — and if one is a `(buffer V)`, two goroutines could hold it
and ADR 0018's linearity is gone:

```lisp
(go.go (fn () (set b 0 1.0)))          ; MUST BE REFUSED
```

The check is the occurrence machinery ADR 0018 already needs: **the free variables of a callback
body may not include a buffer.** Tables are fine — they are immutable and freely shareable, which
is precisely the property that makes concurrency safe here.

**A host closure allocates, and that is correct.** Emitting `go func(){…}()` lets Go build an
environment record. That is hidden allocation, which this project warns about — but it is *the
host's own idiom*, it is what hand-written code does at that call site, and it is therefore at
parity by construction. The rule against hidden allocation is about the **core**; this is the
parasite model using the host's machinery where the host has it.

---

## 5. What this means for concurrency

[ADR 0018](../decisions/0018-immutable-values-linear-buffers.md) was written partly so that
concurrency would be safe when it arrives: tables are immutable and shareable, buffers are linear
and never shared. **Every concurrency entry point on every target is Tier 1 or Tier 2** —
`go func(){}`, `CreateThread(fn, ctx)`, `new Thread(runnable)`, `new Worker(url)` — so the closure
refusal does not block it.

Which is the answer to the question in one line: **the refusal costs us function values, not host
APIs**, and the two places it genuinely bites — dispatch tables and manufactured callbacks — are
places this language has other reasons not to go.

---

## 6. Recommendation

**Fix the diagnostic and Tier 2; specify Tier 1 when a program needs it; keep Tier 3 refused.**

1. **Stop calling a closed lambda a closure.** `emit/*.go` should distinguish a lambda with free
   variables from one without, and say which:
   ```
   in get-fn: `twice` is returned as a value.
     A function with no captured variables can be passed to a target that asks for one,
     but it cannot be returned from an exported function — the caller is host code.
   ```
2. **Allow a top-level function to be referenced by name** where a target primitive declares a
   function parameter. Emit it as a real function and pass its name. No closure, no environment,
   four targets, and it is what every C-style API wants.
3. **Add a callback hole to the target file format** when a program needs Tier 1 — a `%s` that
   takes a lambda's parameters and body. Target-native, capability-graph territory, no language
   change. With the buffer-capture check of §4.
4. **Tier 3 stays refused**, and if it is ever revisited, ADR 0018 must be revisited with it.

None of this is a language change. All of it is emitter and target-file work, which is the shape
of change this project handles well.

---

## 7. Tier 2, as decided (ADR 0133)

**A claim at a struct's field.** A host header declares a callback type as a named claim and its C
signature (llvm.md §6c):

```oro
set WNDPROC = fn(h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (r ∈ minwindef.LRESULT)
repr WNDPROC c(h, m, w, l) stdcall
set WNDCLASSA = record { style ∈ minwindef.UINT, lpfnWndProc ∈ WNDPROC, … }
```

**A closed procedure, by name.** A definition whose header fits the claim is passed at the field:

```oro
fn wndproc(h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    case { m == 1024 -> 42; else -> winuser.DefWindowProcA(h, m, w, l) }
}
wc = record { style : 0, lpfnWndProc : wndproc, … }
```

It means its η-expansion, `fn(h, m, w, l) { wndproc(h, m, w, l) }`, a λ checked under the claim: the
λ's parameters assumed in the claim's sets, its result decided in the claim's result set, and the
definition's own header an obligation at the inlined call.

**A procedure with a state.** The state is a cell, and the λ at the field captures it. The extent is
the cell's own scope, so the state exists before `CreateWindowExA`, whose `WM_CREATE` runs the λ:

```oro
var s := record { clicks : 0 }
wc = record { …, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) } }
… RegisterClassA, CreateWindowExA, the message loop …
```

- **The cell is the λ's slot**, static storage, one per captured cell, each leaf of its set a global
  of the triple: every read of the cell, in the λ and in the scope, a load, and every write a store,
  in program order (core/slot.go). That is the C program whose state is one global, which Theorem T
  proves equal to the state threaded through every host call that may dispatch. Lending the state to
  a call is then the identity: a read after any host call sees what an activation inside it wrote,
  and no host call need be classified (ADR 0133 item 5, option 3).
- **Its set is the step's**: the cell passed to a cell parameter, `fn step(s ∈ S inout, h, m, w, l)
  (LRESULT)`, whose S is the slot's. A read is known in S, a write is claimed in S and proven or the
  program refused. In the step a parameter's read is the slot's load and its write the slot's store,
  so its writes are the caller's cell's, in program order.
- **A leaf is an integer, a Boolean, a pointer, a handle, an `Option` of these two, or a table of integers of one length**
  (ADR 0199). An Option is a pointer, NULL its `'none` (ADR 0164). A table is N cells, N the constant length its initial value
  gives it: a read is a copy, a write owes `len(t) == N` and the elements' set. `s.l` loads l alone, and `s.l := e` stores it.
- **A definition lent the slot is specialized to it**, f(…, N, …) = f_N(…) (ADR 0199 item 4), and kept where it pays, unless a
  formula of its header names the place.
- **A read knows only S.** Two reads are two loads, and nothing proves them equal, even with no host
  call between: a guard on `s.clicks` does not bound a later `s.clicks`. A program keeps the fact by
  reading once, `c = s.clicks`, and guarding and writing through `c`.

```oro
fn step(s ∈ S inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    c = s.clicks
    case {
        m == 1024 -> { r = winuser.SendMessageA(h, 1025, 0, 0); s.clicks }   // what the inner activation left
        m == 1025 && c < 1000 -> { s.clicks := c + 1; 0 }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}
```

**Refused**: a λ that captures a value of its scope other than a cell it passes to a step; a captured
cell passed to no cell parameter, whose set nothing states; a λ of the wrong arity; a field value
that is no λ. An ordinary cell, one no λ at a field captures, may be passed to a step too: local.md
§5. A message after the cell's scope runs the λ on the state the scope left, the slot being
static (ADR 0133's question set aside for hamza).

## 8. Tier 1's markers, as decided (ADR 0143, 0175, 0192)

A λ written at a host's callback parameter is a region of the call: the host's activations are a
loop whose trip count is the host's (ADR 0143). What may be done in it, and what is known in it,
is what the declaration promises of the host, each promise kept with its host's sentence in
`gauntlet/stdlib/callbacks-hosts-evidence.txt` (Go's `ordered` in `callbacks-go-markers.txt`) and
checked both ways by the tooling step:

| marker | where | the promise | what it gives the λ |
|---|---|---|---|
| `ordered` | on the claim, `set Q = fn(…) (r ∈ R) ordered` | the activations come one after another, on the caller's thread and during the call, in a sequence that is the host's answer, one element at a time, or that its documentation fixes (ADR 0192); never an accident of how an answer is computed | an effect: a cell written (threaded through a reference, ADR 0048), a buffer written (lent to the call, ADR 0171), a host's IO |
| `calls K` | on the claim, K a range of naturals | the number of activations is in K | K ⊆ 0..1: an effect as under `ordered` (Theorem D: one activation has one order) |
| `x ∈ elems(a)` | a claim parameter's set, in an arrow written as the callback parameter's set, a an earlier binder (j.md §2.4, ADR 0175) | the host's calls are on a's elements | the table's set (`∀ k ∈ 0..len(a) − 1 : a[k] ∈ S`, ADR 0170) holds of the parameter |
| `calls 0..len(a)` | the arrow's count, its bound an earlier table's length (ADR 0175) | at most len(a) activations | the activations at most B, the least such length; a state the λ raises by at most Δ a call within (B − 1)·Δ of its start when read and B·Δ after the call (Theorem 1 over the activations), a buffer's elements and a cell alike |

With none, the λ is pure (Theorem D): read-only state is a value at the call under any host
(bufread-2026-11-25), and a λ's parameters are its claim's sets. **On every target the same**:
the markers are facts the analysis uses, and no printer reads them; each target prints the λ as its
host's own function value. **A λ's latent effect is its call's**: a call given a λ that writes
state has that effect, so it is never dropped or moved, though its host is `pure` (the book's
finding 139). **Not built**: a count with a lower end (the middle strength's exact n = len(a),
§3.7 of callbacks-buffer-research), a host table parameter polymorphic in its element set.

## 9. A function the host keeps (ADR 0191, 0193)

`f ∈ Q kept` on a declaration's callback parameter: the call takes the function's view and does not give it back, so the
host applies it after the call, whenever it does (browser-research §2). Built on JavaScript, where a function's closure
lives as long as anything holds it; refused at the load elsewhere.

- **The state is static** (Theorem 1). A cell the λ captures must outlive its scope, and the only scope with that extent
  is `main`'s own block, at any depth that runs once with it: an arm, a binding, not a loop's body, a definition, another
  λ. It is the cell's slot (ADR 0133's, §7), a variable of the module's own scope on JavaScript, shared by every kept λ
  that names it. A cell of any other scope, a cell a definition is lent and a buffer are refused, naming it.
- **The slot's set** is the step's, `s ∈ S inout` (§7 item 6), one for every step. It is an invariant: each write is owed
  in S, and a read is known in S and no more, since anything may have run between two reads. A program reads it once and
  names what it read. On JavaScript a leaf is an integer of the word, a Boolean or a string.
- **Any other capture is the value at the call.** A λ of a host with mutable variables would capture a loop's variable,
  so the printer holds its value first.
- **No `ordered` is owed** (Theorem 3): events come one after another, and their order is the program's input.
- **A definition that gives its λ to a kept parameter keeps it too**, the least fixpoint over the program's definitions.

**`fr ∈ T inout kept`, a struct the host keeps the address of** (LLVM; [keptstruct](../../gauntlet/results/keptstruct-2026-11-30.md)):
{fr ↦ _} F {emp}, FindTextA's. The argument is a cell of the entry point's own block, or a definition's `inout` parameter whose
every caller gives it one (the same least fixpoint). It is the cell's slot, held as the host holds it: T's C layout in static
memory, its determined fields written once, each table field's buffer static and of a constant length. `fr.l` is a load at l's
offset, an Option's retraction, a table's copy; `fr.l := e` writes l alone, a table owing the buffer's length.

**Not built**: `kept` at a callback parameter on Go, the JVM and LLVM (there its code is lifted as at a field, §7, and a C struct holds it);
taking a kept function back (`removeEventListener`), where the host compares functions by identity.

## What the host gives the λ (ADR 0200)

A claim has a `where` after its result, over its parameters: `set WNDPROC = fn(h ∈ HWND, m ∈ UINT, w ∈ WPARAM, l ∈ LPARAM) (r ∈ LRESULT) where
message(m, w, l)`. It is the host's promise, assumed where the λ is decided, as a definition's `where` is in its body; nobody owes it, and it is
only a host's claim that has one. `message` is a `spec` with no body: a fact that only this promise gives, and that each declaration reading what `l`
is the address of asks for, with its message's number. A definition the λ calls may state it in its header, and is then a function; one that does not is
expanded where its claims need it.
