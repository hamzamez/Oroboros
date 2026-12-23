# golib-system: sync, time, os, runtime, syscall and their children, and debug's (2026-12-23)

One of four groups finishing Go's library. Each package's algebra, and what is not declared and why, is in its file's header.
Its base is `e00573a9`. No line of the compiler or of the language changed.

## The packages

"Go's names" is `gauntlet/stdlib/coverage.go`'s count. An integer with a name of its own, a `Duration` or a `Machine`, is held as the integer it is, so its type is counted
as missing and is no wall.

| package | Go's names | before | now | not declared |
|---|---|---|---|---|
| sync | 42 | 37 | 40 | `OnceValues`; `Map` is declared under another spelling the count does not see |
| sync/atomic | 90 | 41 | 84 | the four over `unsafe.Pointer`; `Bool` is `Flag`, `Pointer` a set of a set, which the count does not see |
| runtime | 66 | 33 | 65 | `SetCgoTraceback`; `CPUProfile`, which always panics |
| runtime/debug | 20 | 19 | 20 | none |
| runtime/metrics | 15 | 14 | 14 | `ValueKind`, an integer |
| os | 189 | 186 | 188 | `FileMode`, an integer |
| os/exec | 31 | 28 | 31 | none |
| os/signal | 6 | 4 | 4 | `Notify`, `Stop`: channels |
| time | 138 | 133 | 134 | `Tick`, a channel; `Duration`, `Month`, `Weekday`, integers |
| context | 17 | 16 | 17 | `Done` is a channel, not counted |
| unique | 2 | 2 | 2 | none (the count sees one) |
| weak | 2 | 0 | 2 | none (the count sees one); a pointer to an object of the host's |
| structs | 1 | 0 | 1 | none |
| reflect | 164 | 0 | 27, and 13 methods of `Type` | `Value` and all of its operations; making types; fields, tags and methods |
| syscall | 241 | 66 | 225 | `StartProcess` and `ProcAttr`; `BytePtrFromString`; `ForkLock`; 12 records of the socket calls |
| debug/elf | 1,649 | 653 | 1,615 | 33 named integers; `Section.ReadAt` is reached by `io.ReaderAt` |
| debug/macho | 168 | 154 | 160 | 8 named integers |
| debug/dwarf | 349 | 344 | 344 | `LineReader.Files`; 4 named integers |
| debug/gosym | 27 | 23 | 27 | none |
| debug/pe | 126 | 125 | 125 | `StringTable`, which is the table it is |

The "before" of debug/macho, debug/gosym, runtime/debug, os/exec and context are the count now less what was added.

**What of reflect means anything here.** A set of this language is a claim, proven and gone before the program runs, so no value of its own has a type to ask for. One thing does:
Go's `any`, `go.Value`, a box the host fills. `go.as` asks it for one set the program names. Two questions are left: which type it is, `TypeOf`, and whether two are the same all
the way down, `DeepEqual`, which no program can write, since the depth is the box's. Those two are declared, with what a `Type` says of itself.

`targets/go/builtin.oro` gained four things two of these packages need: `Ref(T)`, Go's `*T`, with `ref` and `at`; and `Uintptr` with its two conversions.

## The programs

| program | what it does | its test's other side |
|---|---|---|
| `examples/os/psum.oro` | SHA-256 of many files, on as many goroutines as asked, in the files' order | Go's digests of 200 files |
| `examples/os/stall.oro` | copies its input, and ends with 124 where nothing comes for a time | a pipe that stops |
| `examples/net/forward.oro` | forwards TCP both ways, until Ctrl-C or a time | 16 Go clients at once, an echo that waits for the end, and a client that stays |
| `examples/os/include.oro` | puts files where a file names them, its memo held by weak pointers | 600 inclusions of 60 files of 100 kB |
| `examples/json/jsoneq.oro` | whether two files hold the same JSON | seven pairs |

Tests of values rather than programs, each compared with the same calls in Go: the latches and atomics (`psum_test.go`); what is kept and run later, the types and the weak pointer (`stall_test.go`);
syscall's calls in a folder of the test's own, and a socket's options (`syscalls_test.go`); a fat file of Go's own test data (`fatfile_test.go`). Together the 12 tests took 13.2 s, one of them, the refusals
and acceptances of what a goroutine may hold, 12.9 s with the others beside it and 6.9 in an earlier run.

## What a goroutine may hold

`⊆ Shared` is said of a type only where Go's own documents say it, a row each in `shared-go.txt`: the locks, `Map`, `Once`, `WaitGroup`, `Cond`, the atomics, `Context` and its cancels.
It is **not** said of `Pool`, `atomic.Value`, `atomic.Pointer(T)`, `OnceValue`'s function and `StopFunc`. Go says the first three are safe, and so they are; but each hands to one goroutine an object
another may hold, and the compiler does not follow an object through a container.

**`sync.Map` has the same hole, and its axiom was accepted before this work.** This program is accepted, and its answer is a race's:

```oro
fn put(m) { case Map.Load(m, 1) { 'none -> (); 'some(v) -> case go.as(go.Value, bytes.Buffer)(v) { 'none -> ()
    'some(b) -> loop i = 0 { i >= 100000 -> (); else -> { ignore(Buffer.WriteString(b, "x")); again(i + 1) } } } } }
export fn main() {
    m = sync.NewMap()
    Map.Store(m, 1, bytes.NewBufferString(""))
    g = sync.NewWaitGroup()
    WaitGroup.Go(g, fn() { put(m) })
    WaitGroup.Go(g, fn() { put(m) })
    WaitGroup.Wait(g)
    // the Buffer's length: 200000 is right; 117493, 142973, 147796 were printed, and once it panicked
}
```

`Context.WithValue` and `database/sql`'s `any` are ways to it too. ADR 0267's rule reads what a function captures, not what it reaches.
Two declarations here were written so as not to add another: a cleanup of `AddCleanup` is given a number and not any value, and a finalizer is not given its object.

## Walls

| cause | names | the refusal |
|---|---|---|
| a function that answers two values | `sync.OnceValues` | `line 4: "," where ")" was expected`; with one name, "a claim has one result" |
| a law of a constructed set | `atomic.Pointer(T) ⊆ Shared` | `"(" where "⊆" was expected` |
| what a host's set points at | `weak.Pointer`, `atomic.Pointer` of a `*bytes.Buffer` | none: a set names the pointer, and no set names `bytes.Buffer` |
| a channel | `signal.Notify`, `Stop`, `time.Tick` | known, ADR 0265 |
| an address | the four of `sync/atomic`, `BytePtrFromString`, `SetCgoTraceback` | none: no set of an `unsafe.Pointer` |
| a table whose entries may be nil | `dwarf.LineReader.Files` | "a table of `Option` is no result a host may give" |
| a handle the program must close | `syscall.StartProcess`, `Open`, `Socket` | none: a handle would be a number, and nothing says it is closed once |
| a buffer in a goroutine | none of Go's; a program that fills a table in parts | "a callback's state is given a set where it is lent, `s ∈ S inout`, and this one is lent nowhere (ADR 0133)" |

## Bugs of the compiler, none mended here

1. **An object given up as `go.Value` is not followed.** `fn keep(b ∈ go.Value) () where b ↦ _`, then `keep(c); Buffer.WriteString(c, "y")` is accepted; with `b ∈ bytes.Buffer` it is refused, as it should be.
2. **A target with a result `Option(X(T))`**, a set at its arguments inside `Option`, ends the compiler with a nil pointer, `emit/retract.go:458`, `(*shape).host`.
3. **`loop _ = 0 { else -> case x { 'some(_) -> 1; 'none -> 2 } }`** is refused, "a clause pattern is a constructor … got ('some #0.0)": the loop's `_` is taken for the pattern's.
4. **A callback whose result is a type parameter's**, `fn(f ∈ fn() (T) calls 0..1)`, is written as a Go function of no result, which Go refuses.
5. **A value of an instanced set is no `go.Value`**: `fmt.Println(unique.Make(go.bytestring)("a"))` ends "IR_P does not verify: W5".
6. **A right program refused**: `c = array { b[i] : i ∈ 0..9 }` of a `var b`, held by a goroutine's function, is refused as holding `b`; and `archs = array { w[i] : … }` of a host's window is refused as reading the window
   later. In both the copy is not made where it is written.
7. **A guard's fact ends at a call.** After `k = Type.Kind(t)` and a print, `if k == 23` no longer proves `Kind(t) == 23`: the print may write what `t` holds. A type whose objects never change would say it may not.

## What failed first

- `Pool`, `atomic.Value` and `Pointer(T)` were declared `Shared` from Go's sentences, and the program above was then written for each.
- `reflect.Type.Elem` in a program that prints first (bug 7): the program asks the kind after the print.
- `Readlink` as a `Result` with a bound on its number: a call that writes a buffer may not have one, so it answers two.
- Three of syscall's templates gave a Go `int` where an `int64` or a `uint32` is asked. The program that called them with constants was accepted by Go; `TestEveryTemplateIsGos` was not.
- syscall's constants without backquotes, `SO_RCVBUF`, are read `SO-RCVBUF`: the check against the host said so of each.
- My tests were first written over `cmd/build/kept_test.go`, a file that was there. It was restored from git the same minute, unchanged, and mine are in `stall_test.go`.

## Paid and bought

- **Bought**: 1,247 of Go's names, among them everything a program of goroutines asks of `sync` and `context` but channels; a socket's options, through `RawConn`.
- **Compile time**: debug/elf's 962 relocations were left out in golib-files because they cost every program 0.08 s of 0.56. A program now loads the modules it names: over 12 pairs, alternating, with the four sessions'
  work beside, `hello` took 0.313 s without them and 0.336 with (least), 0.375 and 0.389 (median); `exe.oro`, which reads ELF, 0.509 and 0.500, 0.603 and 0.602. Under the noise, and not judged finer.
- **Lines**: 1,877 more and 51 fewer before this document. **Compiler**: none. **Emitted text of the corpus**: not measured; no check of the emission was run.
- **Proofs**: no obligation of an older program was read again.

## What was checked

`TestHandDeclarationsAgreeWithTheHost`, `TestEveryHandModuleIsListed`, `TestEveryTemplateIsGos`, `TestAnAppendTakesItsBuffer`, `TestEverySharedTypeIsItsHostsSentence`, `TestEveryKeptCallbackIsCalledLater`, and the 12
tests above. All pass but one row of the first, `go/database/sql: the survey declares nothing in go/database/sql/Null, so nothing is checked`, a row of another group's that failed at this base before any change.

Of four sets of methods the survey reads another signature or none, and their rows say so: `reflect.Type`, `syscall.RawConn`, the records of `runtime`'s profiles, `Timespec` and `Timeval`. Go compiles the
templates that take no function, and a test runs most of `Type`'s, `Control`, and some of the others: none of `BlockProfileRecord`.

## What was not done

- A program that asks for `debug/gosym`'s four new reads: Go compiles them, and nothing runs them.
- `RawConn.Read` and `Write` are declared and not run; `Control` is.
- The Go target is built on Windows. syscall's `SetsockoptInt` and `GetsockoptInt` name `syscall.Handle` and are not built elsewhere, as `EscapeArg` and `SysProcAttr` were not.
