# Callbacks

Status: built at a host's callback parameter on every target, at a C struct's field on windows, and kept on JavaScript and Go
([ADR 0053](../decisions/0053-the-arrow-is-a-claim-on-a-host-parameter.md),
[0133](../decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md),
[0143](../decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md),
[0175](../decisions/0175-a-callbacks-tables-are-its-arrows-sets.md), [0192](../decisions/0192-a-visitors-calls-are-its-answer.md),
[0200](../decisions/0200-what-a-callback-is-lent-is-a-fact-only-its-host-gives.md)); what is not is §11. Rewritten in J 2026-12-12; the
document in the notation J replaced is in git, at 5982cfeb. A block marked `oro` is read, and one with an entry point compiled, by
`TestTheSpecificationsBlocksAreJ`.

```oro
use go/strings

export fn first_digit(s ∈ String) (Int) { strings.IndexFunc(s, fn(c) { 48 <= c && c <= 57 }) }
```

A host that asks for a function is given a λ, printed as the host's own function value.

---

## 1. Functions in the language, and at a host

A function is a value of the **static level** (closures-direction.md): it is bound, passed, returned and chosen while compiling, and applied by then.
None is left when the program runs, so the language allocates no environment and calls through no pointer:

```oro
fn adder(n) { fn(x) { x + n } }

export fn f(a ∈ 0..9, c ∈ Bool) (Int) {
    g = if c { adder(a) } else { fn(x) { x } }
    g(1) + g(2)
}
```

is two additions. A host's function that takes a function is the one place a λ meets the running program, and there the λ is not a value of ours: it is
code the host is given.

## 2. Three places a λ may stand

| | the host | the λ |
|---|---|---|
| **a parameter** (§8) | applies it during the call, and keeps nothing | a region of the call |
| **a field of a struct** (§7), or a parameter not said to be given back (§9) | holds it, and applies it later | a procedure of the module, its state static |
| **a value of the program's** | | refused where it would be one at run time |

The first is most of what hosts ask: of the 150 of Go's functions that take one, 105 (callbacks-tier1-research). Closure conversion into the context word a
C function passes along is the windows printer's, so a λ that reads its scope is given to `EnumWindows` as one is to `slices.IndexFunc`.

## 3. What a λ may read

Any value of its scope, which it holds as of the call; a table among them, which is immutable. A cell or a buffer it only reads is read at the call too.

## 4. What a λ may write

A place of the caller's, where the host promises its calls come one after another, `ordered` (§8): the cell or the buffer is lent to the call, and what the
λ left there is what the caller reads after it. Several buffers are lent together, up to four, each handed back in order ([ADR 0260](../decisions/0260-several-buffers-are-lent-as-one-borrow.md)). A table keeps its storage and its length: another assigned to it, `t := u`, is written into it, and is refused where it is not as long:

```oro
use go/slices

export fn compared(a ∈ Array(0..9), b ∈ Array(0..9)) (Int) {
    var n := 0
    ignore(slices.EqualFunc(a, b, fn(x, y) { n := n + 1; x == y }))
    n
}
```

Given to a host that promises nothing, a λ that writes is refused: the answer would be the host's accident. And a λ that might run while the caller does, on another
thread, has no declaration yet.

## 5. A definition given by name

`strings.IndexFunc(s, digit)` is `strings.IndexFunc(s, fn(c) { digit(c) })`: the definition's header is owed of what the host may give, so a
`digit(c ∈ 0..9)` is refused where the host promises an `int32`.

## 6. The shape of a claim

A declaration says what it takes and what it wants back by an arrow, named or in place:

```oro
module go/strings {
    pub set runePred = fn(r ∈ -2^31..2^31-1) (b ∈ Bool)
    pub fn IndexFunc(s ∈ bytestring, f ∈ runePred) (-1..2^63-1) pure {
        host expr "strings.IndexFunc(${s}, ${f})" import "strings"
    }
}
```

The λ's parameters are assumed in the arrow's sets, the host's promise, and its result is owed in the arrow's result set, decided as any claim is.

## 7. A function at a C struct's field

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
  (ADR 0199). An Option is a pointer, NULL its `'none` (ADR 0164). `s.l` loads l alone, and `s.l := e` stores it. On Go and in
  the browser a leaf is an integer, a Boolean, a text, or a table of these of one length.
- **A table is N cells**, N the constant length its initial value gives it, on every target. Read whole it is a copy, and written
  whole it owes `len(t) == N` and the elements' set. One entry is read and written where it stands: `s.t[i]` and `s.t[i] := e` owe
  `0 <= i < N`, and the write `e`'s set. Nothing says a set of a plain `var` of `main`'s: its entries are in the word.
- **A definition lent the slot is specialized to it**, f(…, N, …) = f_N(…) (ADR 0199 item 4), and kept where it pays, unless a
  formula of its header names the place.
- **A read knows S, and what was read or written since the last host call.** Two reads of one leaf, or of one entry at one index,
  with no host call and no write of it between are one value, so a guard on `s.clicks` or `s.hits[k]` holds of it until then. A write
  of an entry leaves nothing known of the table's others, which may be the same one. What a program keeps past a call it reads once,
  `c = s.clicks`.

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
that is no λ. An ordinary cell, one no λ at a field captures, may be passed to a step too
([local.md](local.md) §5). A message after the cell's scope runs the λ on the state the scope left, the slot being
static.

## 8. What a host promises of its calls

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
host applies it after the call, whenever it does (browser-research §2). Built on JavaScript and Go, where a function's closure
lives as long as anything holds it; refused at the load elsewhere.

- **The state is static** (Theorem 1). A cell the λ captures must outlive its scope, and the only scope with that extent
  is `main`'s own block, at any depth that runs once with it: an arm, a binding, not a loop's body, a definition, another
  λ. It is the cell's slot (ADR 0133's, §7), a variable of the module's own scope on JavaScript and of the package on Go, shared by every kept λ
  that names it. An exported function that is not `main` has none, since other code may run it twice. A cell of any other scope, a cell a definition is lent and a buffer are refused, naming it.
- **The slot's set** is the step's, `s ∈ S inout` (§7 item 6), one for every step. It is an invariant: each write is owed
  in S, and a read is known in S and no more, since anything may have run between two reads. A program reads it once and
  names what it read. On JavaScript and Go a leaf is an integer of the word, a Boolean or a string.
- **Any other capture is the value at the call.** A λ of a host with mutable variables would capture a loop's variable,
  so the printer holds its value first.
- **`ordered` says that its calls come one after another** ([ADR 0267](../decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md)), on the program's thread, and their order is the program's input (Theorem 3). What follows is of an arrow that does not say it.
- **Two calls may run at once**, or one beside `main`. The function holds from outside it only what is in `Shared`: a number, a text, a table, a product of them, and a host's type where `axiom T ⊆ Shared`. An operation that needs such an object alone says `where self ↦ _ ensure self' ↦ _`, and is refused once the function has it.
- **A place it touches is touched by steps**, calls of a definition it is lent to, `hit(n)`, each under the place's lock, in `main` too. A read or a write outside one is refused. A step ends, waits for nothing (its host calls are pure, and it holds no step), stores the place in its set, and one that ends in `abandon` stores nothing and gives the lock back.
  Several places lent to one definition are taken in the order they are bound. Built on Go.
- **`oro check` says where the order of such calls can matter**: each place two of them, or one and `main`, touch and one writes, with the steps and their lines; or that they share nothing that one of them writes. The host's calls whose doings outside the program are not declared are listed as not followed ([ADR 0269](../decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md) item 5).
- **A definition that gives its λ to a kept parameter keeps it too**, the least fixpoint over the program's definitions.

**`fr ∈ T inout kept`, a struct the host keeps the address of** (LLVM; [keptstruct](../../gauntlet/results/keptstruct-2026-11-30.md)):
{fr ↦ _} F {emp}, FindTextA's. The argument is a cell of the entry point's own block, or a definition's `inout` parameter whose
every caller gives it one (the same least fixpoint). It is the cell's slot, held as the host holds it: T's C layout in static
memory, its determined fields written once, each table field's buffer static and of a constant length. `fr.l` is a load at l's
offset, an Option's retraction, a table's copy; `fr.l := e` writes l alone, a table owing the buffer's length.

## 10. What the host gives the λ

A claim has a `where` after its result, over its parameters: `set WNDPROC = fn(h ∈ HWND, m ∈ UINT, w ∈ WPARAM, l ∈ LPARAM) (r ∈ LRESULT) where
message(m, w, l)`. It is the host's promise, assumed where the λ is decided, as a definition's `where` is in its body; nobody owes it, and it is
only a host's claim that has one. `message` is a header with no body, a symbol of the logic: a fact that only this promise gives, and that each declaration reading what `l`
is the address of asks for, with its message's number. A definition the λ calls may state it in its header, and is then a function; one that does not is
expanded where its claims need it. Written in place, it may speak of the call's other parameters, each as it is at the call:
`Shuffle(n ∈ 0..2^63-1, swap ∈ fn(i ∈ 0..2^63-1, j ∈ 0..2^63-1) () where i < n && j < n ordered)` ([picture](../../gauntlet/results/picture-2026-12-24.md)).

### 10.1 An object whose methods the host calls

A host's function that takes an interface may be given a record of functions ([ADR 0284](../decisions/0284-an-object-the-host-calls-is-a-record-of-functions.md)), where the target says so, `repr I record { m₁, …, mₖ }` beside the set I. Built on Go; another target refuses it.

- **The record's labels are the methods**, all and no other, each a function of as many arguments as its header has after `self`.
- **Each function is a function given to that call**, and §2 to §9 hold of it. `w ∈ I ordered` says the methods are called one after another on the caller's thread, `ensure w' ↦ _` that they are not called once the call has returned; unsaid, they may overlap, and the object is kept.
- **It owes its method's header read from the other side**: the parameters' sets and the `where` are given; the results' sets, the `ensure`, what is left in a table it is lent, `inout`, and `pure` are owed.
- **A spec of the object is what a method answers**: from `Len … ensure n == places(self)`, places(self) in another's header, and in that of a function that takes the object, is `Len()` at that moment. A method whose header says `ensure places(self') == places(self)` owes that `Len()` is after it what it was before; `Len` is `pure`.
- **What one of a call's functions writes the others read as any number of their calls leave it**: they are analysed as one loop.
- **What holds a function that is called in order is called in order too**: `bufio.NewWriter` over the program's object, given to `Cmd.setStdout`, which writes from a thread of its own, is refused (`ir/inorder.go`).
- **A function of it may answer an object**, a record where its method answers an interface, of its own kind or another's, alone or in an `Option` or a `Result` ([ADR 0289](../decisions/0289-a-definition-may-name-itself-in-the-object-it-answers.md)). A definition that says it answers an interface may name itself inside such
  a function, and nowhere else; it is then a function of the program, whose parameters say their sets, and has no `var` of its own.
- **A cell such a function shares holds what is stored in it** where the program gives it no set: the least interval that every store keeps, else the host's signed word, else its unsigned one, and two reads with no write and no host's call between are one value ([slotset](../../gauntlet/results/slotset-2026-12-24.md)).

## 11. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| a definition whose answer is a λ, at an entry point | *"a function is a value of staging, and here the program would hold one"* |
| `t = array { fn(x) { x + 1 }, fn(x) { x + 2 } }; t[a](1)`, a known only at run time | *"which function a choice gives is not known before the program runs …: apply it in each arm"* |
| a λ that writes a cell, given to `strings.IndexFunc` | *"… writes a place, and the host does not promise the order of its calls (ADR 0143)"* |
| a λ with a loop not proven to end, given to `strings.IndexFunc` | *"the λ has a loop that is not proven to end, and its host does not promise the order or the number of its calls …"* (ADR 0269); to `slices.EqualFunc`, which is `ordered`, it is built, and the call stays though nothing reads it |
| `strings.IndexFunc(s, fn(r) { r })` | *"the function given to `go/strings`.IndexFunc answers: r is Int, but Bool is required here"* |
| `strings.IndexFunc(s, fn(r, q) { … })` | refused: a function of two arguments is given one |
| `fn digit(c ∈ 0..9)` given by name | *"digit's parameter c is in 0..9, which is not proven here"* |

**Not built**: a function a host returns, which is a host's value whose one use is application ([arrow-research.md](../arrow-research.md)); a kept function on the JVM and windows; taking a kept function back (`removeEventListener`), where the host compares functions by identity; a lock
on windows and the JVM; a table, a map or an object in a place calls share; a lower end to the number of calls.
