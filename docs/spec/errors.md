# Errors

Status: built but for what §13 names ([ADR 0040](../decisions/0040-a-failure-is-a-value-of-a-marked-sum.md),
[0041](../decisions/0041-a-success-arm-is-a-tail.md), [0043](../decisions/0043-relevance-is-checked-where-a-binder-meets-its-value.md),
[0044](../decisions/0044-a-partial-successs-error-is-relevant.md), [0057](../decisions/0057-the-handled-bind-and-its-tail.md),
[0222](../decisions/0222-a-throwing-method-is-a-kleisli-arrow-and-its-run-is-the-targets.md)); the research is
[errors-research.md](../errors-research.md). Rewritten in J 2026-12-12, section numbers kept; the document in the notation J replaced is in git,
at 5982cfeb. A block marked `oro` is read, and one with an entry point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
use os
use result

fn size(path) {
    try result.'ok(bytes) = os.ReadFile(path) { result.'ok(len(bytes)) }
}

export fn report(path ∈ String) (Int) {
    case size(path) {
        result.'ok(n)             -> n
        result.'err(os.'not_found) -> -1
        result.'err(e)            -> -2
    }
}
```

---

## 1. Three kinds of error, three algebras

1. **An operation outside its domain**: an index out of range, a zero divisor, a `where` false at a call. It is a bug, and no event of the
   run: an obligation, proven or refused ([claims.md](claims.md)).
2. **Giving up**: a state the program has no way on from, crash : E → 0. It happens only where the source says `expect` or `abandon` (§8) or the
   build says `-checked`, and ends the process.
3. **The world's failure**: a file is not there. It is not a bug, and no proof excludes it. It is a **value**, a summand of a sum, and most of this
   document is about it.

## 2. The theory the compiler knows: a sum with a success

The compiler knows no error type. It knows a variant one of whose constructors is marked the success, A + R, A that constructor's payload and R the
rest. Any variant that says so is a model of it:

```oro
set Reading = 'got(Int) ∪ 'missing ∪ 'denied success 'got relevant
```

- **`success 'c`** names one of its constructors, the value `try` goes on with; at most one;
- **`relevant`** says a value of it may not be dropped (§7).

A + R is the **exception monad** with E = R (Moggi 1991): its return is the success, its bind is `try`, and the monad's laws (§5) ask nothing but
this shape, so they hold of every model:

| model | declared in | success | relevant |
|---|---|---|---|
| `Result(T, E)`: `'ok`, `'err` | `lib/result` | `'ok` | yes |
| `Option(T)`: `'some`, `'none` | the language | `'some` | no: a map's read may be ignored |
| a program's own, `Reading` above | the program | as it says | as it says |

## 3. The result type, in a library

```oro
module result {
    pub set Result(T, E) = 'ok(T) ∪ 'err(E) success 'ok relevant

    pub fn err_map(f, r) { case r { 'ok(v) -> 'ok(v); 'err(e) -> 'err(f(e)) } }
}
```

`Result(T, E)` is the coproduct T + E. It is a library's, not the language's: what the compiler does reads the marks, never the name. A call that
succeeds with nothing is `Result((), E)`, `()` the unit, so one `Result` serves every fallible call.

**`err_map` is functoriality in E**: err_map(id) = id, and err_map(g ∘ f) = err_map(g) ∘ err_map(f). It is where one module's errors meet
another's.

**Why a sum and not a pair.** Go's (value, error) with its unwritten rule, the value means nothing where the error is not nil, is T + E encoded in
T × (1 + E), and an encoding admits the states its rule excludes: reading the value after a failure compiled, and gave 0 on Go and a crash on
the others (errors-2026-10-04).

## 4. A fallible host call

### 4.1 The encoding is a property of the host's error type: a niche

Go's `error` is 1 + E: nil is the 1, absence, written in the type's own values. A target says so once for the type:

```
repr error niche host expr "%s == nil"
```

**JavaScript's `null` is the 1 of every set.** Its values carry what they are, so one test serves all: `repr Any niche host expr "%s === null"`, said once of the set above every other, is the niche of a set that states none of its own
(`emit/absent.go`), and `Option(browser.Element)` and `Option(String)` are each the host's own value or null.

So a host's (T, error) is T × (1 + E), and a declaration whose result is a sum with one constructor besides its success, that one's payload E, means
the host's pair composed with the retraction

```
r : T × (1 + E) → T + E        r(t, none) = the success of t        r(t, some e) = the other constructor of e
```

```oro
module go/os {
    use result

    pub fn ReadFile(name ∈ bytestring) (result.Result(Array(0..255), error)) {
        host expr "os.ReadFile(${name})" import "os"
    }
}
```

### 4.2 What the loader makes of it

Two things: the host's own call, under a name no program can write, giving the host's values; and a definition under the host's name that applies r.
A definition in a target unfolds by δ as any does, so no construct, pass or printer is added. It is by recursion on the result's set: H(R) the
host's values behind R, and r what rebuilds R of them,

```
H(T) = [T]        H(()) = []        H(Option(E)) = [E]        H(V(T, E)) = H(T) ++ [E]        H(R₁ × … × Rₙ) = H(R₁) ++ … ++ H(Rₙ)
```

so one rule covers a sum, a unit with an error, a partial product and their composites.

**A function's own niche.** Win32 has none shared by a type: a handle's failure is −1 of `CreateFileA` and NULL of `CreateEventA`. So the
declaration says its own, `niche -1` or `niche NULL` ([ADR 0146](../decisions/0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md)),
and an `Option` given to such a host is the same correspondence read the other way, its section
([ADR 0164](../decisions/0164-an-option-at-a-pointer-field-is-a-niche-at-null.md)).

**A declaration a generator writes stays the host's pair**: whether a call's value means something beside its error is a claim about its
documentation, which a generator does not read ([ADR 0023](../decisions/0023-a-generator-does-not-make-a-claim-it-cannot-justify.md)).

### 4.3 A partial success is a product with a relevant 1 + E

`io.Reader.Read` gives n bytes **and** an error, and its documentation says to use the n bytes first. Its set is a product:

```oro
module go/io {
    use result

    pub fn Read(r ∈ Reader, p ∈ Array(0..255) inout) (n ∈ 0..2^63-1, e ∈ result.Result((), error)) {
        host expr "${r}.Read(${p})"
    }
}
```

`Result((), E)` and `Option(E)` are one set, 1 + E, and one pair of host values; they differ in what they mean. An option is an absent value, which
may be ignored; a result is a failure, which may not ([ADR 0044](../decisions/0044-a-partial-successs-error-is-relevant.md)). `Option(error)`
is kept where the host's own algebra makes the error say nothing, and the declaration says why: `strings.Builder.Write` documents *a nil error*
always, and a `bufio.Writer`'s errors are sticky, the first kept and given again by `Flush`, so a write's is subsumed by `Flush`'s.

### 4.4 A sentinel that varies by function

Win32 says a failure by a result that differs by function and its reason by `GetLastError`. It is a term over those declarations, written in the
library ([ADR 0112](../decisions/0112-os-on-windows-is-a-library-over-kernel32-and-valid-utf-8-is-recognized-by-its-monoid.md)), and no form of
the declaration's.

### 4.5 Declared truthfully

A call that can fail is declared so, whatever its host does with a failure: a method that throws is marked `throws` and its result a sum, and the
target says once how such a call is run (ADR 0222).

## 5. Passing a failure on: `try`

```
try 'c(x) = e { body }    =    case e { 'c(x) -> body; 'd(y) -> 'd(y); … }        'c the set's success, each other constructor itself
```

It is the bind of the exception monad. Several binds are one chain, `try p = e, q = f { body }`. Its pattern names the success, which is how a sum is
known, as in a `case`; another constructor is refused, and so is a variant that marks none.

**The monad's laws are the rewritings a program relies on**: a helper inlined, split, or a chain regrouped changes nothing.

```
try 'c(x) = 'c(v) { M }                           =  M[v/x]
try 'c(x) = e { 'c(x) }                           =  e
try 'c(y) = (try 'c(x) = e { M }) { N }           =  try 'c(x) = e { try 'c(y) = M { N } }        x not free in N
```

**One set of failures in a chain**: every `try` of it gives back the same R, and `err_map` is the way between two.

Its body is a tail (§8). Inside a program it costs nothing: each step's test on a known tag is decided while compiling, and one branch per failure
is left.

## 6. Kinds: what an error carries

A module chooses: the host's own error, opaque but to the host's functions, or **kinds**, a variant of the failures a program can act on, the
host's error kept as the rest. The portable `os` gives kinds:

```
pub set OsError = 'not_found ∪ 'exists ∪ 'permission ∪ 'other(error)
```

the three Go's `io/fs` declares, each with its counterpart on the other hosts:

| kind | Go | Windows | the JVM |
|---|---|---|---|
| `'not_found` | `fs.ErrNotExist` | `ERROR_FILE_NOT_FOUND`, `ERROR_PATH_NOT_FOUND`, `ERROR_BAD_NETPATH` | `NoSuchFileException` |
| `'exists` | `fs.ErrExist` | `ERROR_FILE_EXISTS`, `ERROR_ALREADY_EXISTS`, `ERROR_DIR_NOT_EMPTY` | `FileAlreadyExistsException` |
| `'permission` | `fs.ErrPermission` | `ERROR_ACCESS_DENIED` | `AccessDeniedException` |
| `'other(e)` | the rest, with the host's error | | |

The classification h : E → kinds is total, and is written once, over three predicates each host's part of the library states: a portable call is
`err_map(h, host's call)`. That one failure is one kind on every host is a claim, checked by a program, `examples/io/roundtrip.oro`.

A directory where a file is wanted is no kind, Go having no portable name for it; a closed file and a bad argument are bugs (§1).

## 7. A failure must be used: relevance

A value of a `relevant` set is used on every path, or the program is refused:

```
os.WriteFile(path, data)                 refused: the result is looked at by nobody
ignore(os.WriteFile(path, data))         the discard, written
```

### 7.1 The rule

The structural rule that lets a variable go unused, weakening, is denied to such a value (relevance logic, Anderson and Belnap; Walker, *Substructural
Type Systems*, 2005). Where x is bound to one in a body M, x is used in M **on every path**: by `if c { a } else { b }` where c uses it, or a and b
both do, since a sum's elimination takes its arms in one context; and by every other form where a part that is evaluated uses it.

Two paths are used by nothing and owe nothing:
- **one that gives up**, `abandon`, whose set is ∅;
- **one that goes round**, `again`, for a variable bound **outside** the loop: it ends at another round's exit. For a variable bound inside the
  round the path ends at the jump, so what is dropped before an `again` is dropped. A loop's own variable is bound by each round.

```
loop i = 0 { i >= n -> 0; else -> { os.WriteFile(p, b); again(i + 1) } }          refused
loop r = os.WriteFile(p, b), i = 0 { i >= n -> 0; else -> again(…) }              refused: r
if verbose { show(r) } else { 0 }                                                 refused: the quiet path
```

**A `var` is the names of its versions** ([ADR 0262](../decisions/0262-what-is-held-is-used.md)): a store makes one, and its scope ends at the next store or where the block does. Each is used on every path of its scope:

```
var r := half(n); r := half(3)                                           refused: the first is written over
loop i = 0 { i >= n -> look(r); else -> { r := half(i); again(i + 1) } }  refused: each round writes over the last's
case r { result.'ok(v) -> { r := half(i) }; result.'err(e) -> () }       taken: r is read, then written
```

**What holds one owes it.** A record is asked by its fields, each a name of its own, and `p with { l : e }` and `p.l := e` read every field but l. A tuple and a table are asked whole: taking a tuple apart gives each part its own name, and reading any element is the table's use.

### 7.2 Where it is checked

Where a binder meets its value, the evaluator having both: a block's name or statement, a definition's parameter, a λ's, a pattern's, a loop's
variable at its entry and at each jump ([ADR 0043](../decisions/0043-relevance-is-checked-where-a-binder-meets-its-value.md)). What is relevant is the
value, by its constructor, so it flows through definitions with nothing written: a host's call declared a `Result`, whatever calls it, a pure
choice of two. Handing it to a definition is a use where the definition uses it, checked there. After staging the question has no answer, since
the laws of the conditional erase a test whose arms agree, and only one of the two programs was written by someone who looked.

A `case` is a use of what it takes apart, an arm `_` included.

### 7.3 `ignore` is the map to the unit

`ignore(e)` evaluates e and gives `()`: the one arrow A → 1. The language has it as a word because a program cannot define it: `fn(x) { () }` is the λ the
rule refuses. Its effects stay, and nothing else is emitted.

### 7.4 What it does not see

- **A table's other elements**: `t[0]` is a use of t, whatever the others hold. That each was looked at is a claim over its indices.
- **A table's rule that is never read**: none of its elements was made.
- **A payload bound and left**, `result.'err(e) -> 0`: the failure was looked at, which is the rule; what it carried is the program's to read or not.
- **A value handed to a host's call**: the host has it.

## 8. Giving up on purpose: `expect` and `abandon`

```
expect 'c(x) = e else "why"          =    case e { 'c(x) -> the rest of the block; _ -> abandon("why") }
```

`expect` is a statement: on the success it binds the payload and the block goes on, and on anything else the process ends with the reason.

```oro
export fn first(m ∈ Map(Int, Int)) (Int) {
    expect 'some(x) = m[1] else "no entry for 1"
    x
}
```

**`abandon("why")`** ends the process. Its set is ∅, and there is one function from ∅ to any set, so three rules follow:
- **it absorbs what is around it**, k ∘ abandon = abandon: an operation given one is it, the effects before it done in order;
- **it is of any set**, so a choice with one arm that gives up is of the other's;
- **it ends its path**: nothing after it is emitted.

**A success's arm is a tail**, so it may hold an `again` (ADR 0041):

```oro
use result

fn half(n ∈ 0..999) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn sum(n ∈ 0..99) (result.Result(Int, Int)) {
    loop i = 0, acc = 0 {
        i >= n -> result.'ok(acc)
        else   -> try result.'ok(h) = half(2 * i) { again(i + 1, acc + h) }
    }
}
```

Giving up is never silent: it is at an `expect`, an `abandon`, an operation `-checked` made a trap, or a host's call declared to end the process. There is
no form that asks a proof that a failure cannot happen: a host's call is run by no compiler, so its tag is known only where a `case` has already asked.

## 9. `abandon`, on each target

| target | `abandon(why)` |
|---|---|
| Go | `panic(why)` |
| the browser | `throw new Error(why)` |
| the JVM | `throw new IllegalStateException(why)` |
| windows | why's bytes and a line break to standard error, then `ExitProcess(1)` |

Every target prints the reason, after the same output, which the differential suite checks. The status and the words around the reason are the host's,
and no portability is claimed of them.

## 10. Laws, and what they buy

| law | what it buys |
|---|---|
| a `case` on a constructor is its arm | a sum made and taken apart in one program leaves nothing |
| the monad's, of `try`, in every model | fallible code may be regrouped |
| A + (K₁ + K₂) ≅ A + K₁ + K₂ | a result of kinds costs what a flat sum does |
| functoriality of `err_map` | passing between error sets composes |
| a relevant value is used on every path | no failure of a host's is dropped in silence |
| `ignore` is the one arrow into 1 | a discard costs nothing and is written |

What is emitted for a call is the host's own test, `if err == nil { … }`.

## 11. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `os.WriteFile(p, b)` as a statement | *"the result of os.WriteFile is a value of a relevant type (spec/errors.md §7), and it is discarded: use it, or discard it with ignore(…)"* |
| `r = os.WriteFile(p, b)`, r used in one arm | *"…, and the binder r is not used on every path"* |
| `r = …; try result.'ok(u) = e { … r … }` | the same: where e fails, r is never looked at |
| `try 'a(x) = g(n) { … }`, of a set that marks no success | *"try: R does not say which of its values is the success"* |
| `expect result.'err(e) = …` | *"'err is not the success of Result, which is 'ok"* |
| `try result.'ok(b) = e { len(b) }` | *"one arm of a choice gives a value of result.Result and another Int: no set holds both"*: its body gives a result too |
| `set M = 'got(Int) ∪ 'gone success 'nope` | *"success 'nope names no constructor of it"* |
| `set M = 'got(Int) ∪ 'success` | refused: a marker's word is no constructor's |

## 13. Not here

- **`try` with handlers of its own**, `try p = e { … } else { q -> … }` ([j.md](j.md) §2.8, ADR 0057): specified, not built; a `case` says it.
- **Inferred sets of failures** (Zig): the union of a chain's. `err_map` until programs ask for more.
- **Releasing on the way out** (`defer`): its handles are the language's to have first.
- **Failure on another thread**, a goroutine's panic, a promise's rejection: concurrency's ([ADR 0081](../decisions/0081-concurrency-is-typed-processes.md)).
- **Every failure and not the first**: an applicative over a monoid of failures, a library's.
