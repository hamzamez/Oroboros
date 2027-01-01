# 24. Results that must be used, and giving up

[Chapter 23](failures.md) made a failure a value and passed it on with `try`. This chapter is about the
two things a value alone does not give: that nobody drops a failure without meaning to, and a way
to stop where going on makes no sense. Then the world, which can say no, and failures of your own.

The examples are in [code/fail/](code/fail/). `go run docs/book/check.go docs/book/results.md`
re-runs every block.

## 24.1 A result must be used

Failure-as-a-value has one weakness that exceptions do not: a value can be thrown away. Call
a function that can fail, ignore what it returns, and you have C's `errno` again. This is
not hypothetical. C programs that never check whether `write` or `close` succeeded are the
rule, and files have been silently lost to them for fifty years.

One dropped result opened most of the Android phones of 2010. A system program on the phone
started with full powers and gave them up with a call, `setuid`, before doing anything a user
asked. That call can fail, and when it does it says so in its return value and changes nothing.
The program did not look. An attacker's program first used up the phone's quota of processes,
which is one of the reasons `setuid` fails, then had the system program restarted: it asked to
give up its powers, was told no, did not hear, and carried on as the most powerful program on
the device, taking the attacker's orders. The fix was to read one integer.

So the second extra word on `Result` is **`relevant`**: a value of this variant *must be
used*.

<!-- file docs/book/code/fail/no-dropped.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn f(n ∈ 0..1000000) (Int) {
    half(n)
    0
}
```

<!-- gen go docs/book/code/fail/no-dropped.oro -->
```
oro: f, line 6: the result of half is a value of a relevant type (spec/errors.md §7), and it is discarded: use it, or discard it with ignore(…)
```

Giving it a name and then not reading the name is the same thing:

<!-- file docs/book/code/fail/no-unread.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn f(n ∈ 0..1000000) (Int) {
    r = half(n)
    0
}
```

<!-- gen go docs/book/code/fail/no-unread.oro -->
```
oro: f, line 6: the result of half is a value of a relevant type (spec/errors.md §7), and the binder r is not used on every path: use it, or discard it with ignore(…)
```

"On every path." Looking at the result in one branch of an `if` and not the other leaves a
way through the program on which the failure is never heard:

<!-- file docs/book/code/fail/no-one-path.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn f(n ∈ 0..1000000, loud ∈ Bool) (Int) {
    r = half(n)
    if loud { case r { result.'ok(v) -> v; result.'err(e) -> -1 } } else { 0 }
}
```

<!-- gen go docs/book/code/fail/no-one-path.oro -->
```
oro: f, line 6: the result of half is a value of a relevant type (spec/errors.md §7), and the binder r is not used on every path: use it, or discard it with ignore(…)
```

Sometimes you really do not care whether it worked: a log message that could not be written,
a temporary file that could not be removed. Then say so. **`ignore(e)`** is the one way to
drop a value that must be used, and it is a word a reader can search for:

<!-- file docs/book/code/fail/ignore.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn quiet(n ∈ 0..1000000, loud ∈ Bool) (Int) {
    r = half(n)
    if loud { case r { result.'ok(v) -> v; result.'err(e) -> -1 } } else { ignore(r); 0 }
}

export fn or_zero(n ∈ 0..1000000) (Int) {
    case half(n) { result.'ok(h) -> h; result.'err(e) -> 0 }
}
```

<!-- gen go docs/book/code/fail/ignore.oro -->
```go
func FailOrZero(v0 int) int {
    if ((v0 & 1) == 0) {
        return (v0 >> 1)
    }
    return 0
}
```

`ignore` emits nothing. It is a statement to the compiler and to the next person who reads
the code: *I know this can fail, and here it does not matter.* `or_zero` shows the other
kind of "handling": a `case` that turns a failure into an ordinary value, on purpose.

### A failure put somewhere

A result does not have to be read at once. It can be kept, in a `var`, in a record, in a table.
That is a second way to lose one: put it somewhere, and then put something else there.

<!-- file docs/book/code/fail/no-over.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn f(n ∈ 0..1000000) (Int) {
    var r := half(n)
    r := half(n + 2)
    case r { result.'ok(v) -> v; result.'err(e) -> -1 }
}
```

<!-- gen go docs/book/code/fail/no-over.oro -->
```
oro: f, line 6: r holds the result of half, a value of a relevant type (spec/errors.md §7), and on some path nothing reads r before it is written again or its block ends: use it first, or discard it with ignore(…)
```

The first `half(n)` went into `r`, and the next line wrote over it. Nobody ever asked whether it
had failed. To the compiler a `var` is the series of values it has held, and *each one* that
must be used must be read before the next store replaces it, or before the block ends.

That rule is easy to live with, because the thing it asks for is what you meant anyway. Here is
a program that halves a list of numbers and stops asking at the first that cannot be halved:

<!-- file docs/book/code/fail/first.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

// halve each number in turn, and stop asking at the first that cannot be halved
export fn main() {
    numbers = array { 12, 8, 9, 6, 5 }
    var r := half(numbers[0])
    loop i = 1 {
        i >= len(numbers) -> ()
        else -> {
            case r { result.'ok(v) -> { r := half(numbers[i]) }; result.'err(e) -> () }
            again(i + 1)
        }
    }
    case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(0 - e) }
}
```

<!-- run go docs/book/code/fail/first.oro -->
```
-9
```

12 and 8 halve. 9 does not, and from then on `r` is left alone, so 6 and 5 are never asked. Each
time round, the `case` reads `r` before the store that may replace it: a success is replaced by
the next answer, and a failure is kept. The last `case` reads whatever `r` ended with.

Write the loop without the `case`, storing a new answer every round, and each answer but the
last is written over unread:

<!-- file docs/book/code/fail/no-last.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

// halve each number in turn, and keep the last answer
export fn main() {
    numbers = array { 12, 8, 9, 6, 5 }
    var r := half(numbers[0])
    loop i = 1 {
        i >= len(numbers) -> ()
        else -> {
            r := half(numbers[i])
            again(i + 1)
        }
    }
    case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(0 - e) }
}
```

<!-- gen go docs/book/code/fail/no-last.oro -->
```
oro: main, line 9: r holds the result of half, a value of a relevant type (spec/errors.md §7), and on some path nothing reads r before it is written again or its block ends: use it first, or discard it with ignore(…)
```

This program would print 5's failure and say nothing of 9's. The refusal is at line 9, where the
`var` is made, since that is the name that held a failure nobody heard.

What holds a result owes it, too. A record's field that is one must be read, like a name:

<!-- file docs/book/code/fail/no-field.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn f(n ∈ 0..1000000) (Int) {
    p = record { asked : n, got : half(n) }
    p.asked
}
```

<!-- gen go docs/book/code/fail/no-field.oro -->
```
oro: f, line 6: the result of half is a value of a relevant type (spec/errors.md §7), and the binder p.got is not used on every path: use it, or discard it with ignore(…)
```

The record was built, one field was read, and the other, the one that could have said "this
failed", was not. A pair and a table that hold results are owed whole, in the same way. Putting a
result into a table is a use of the result, and from then on it is the table that must be read:

<!-- file docs/book/code/fail/no-table.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn f(n ∈ 0..1000000) (Int) {
    r = half(n)
    var o := array { r : i ∈ 0..2 }
    0
}
```

<!-- gen go docs/book/code/fail/no-table.oro -->
```
oro: f, line 7: o holds a value of a relevant type (spec/errors.md §7), and on some path nothing reads o before it is written again or its block ends: use it first, or discard it with ignore(…)
```

Read an element of `o` in a `case`, and the program is accepted.

[Chapter 34](effects.md) had three things the compiler may not do to an effect: drop it, copy it, move it.
`relevant` is the first of those rules applied to a *value*. The logic of things that may
not be dropped has a name, relevance logic, and that is where the word is from.

## 24.2 Giving up on purpose: `expect`

Some failures are part of the job. The user typed a file name that does not exist: tell them
and carry on. Others mean the program itself is wrong. The configuration this program wrote
a second ago cannot be read back. A table that is sorted by construction turns out not to
be. There is nothing sensible to carry on *with*.

For those there is **`expect`**:

<!-- file docs/book/code/fail/must.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn must(n ∈ 0..1000000) (Int) {
    expect result.'ok(h) = half(n) else "an even number is expected"
    h
}
```

<!-- gen go docs/book/code/fail/must.oro -->
```go
func FailMust(v0 int) int {
    if ((v0 & 1) == 0) {
        return (v0 >> 1)
    }
    panic("an even number is expected")
}
```

<!-- gen browser docs/book/code/fail/must.oro -->
```js
export function failMust(v0) {
    if (((v0 & 1) === 0)) {
        return (v0 >> 1);
    }
    throw new Error("an even number is expected");
}
```

Read `expect result.'ok(h) = half(n) else "…"` as: *I expect this to succeed. Call the
answer `h` and go on. If it did not, stop the program and say this.*

After the `expect` line, `h` is a plain integer and the rest of the function has no failure
in it at all: `must` returns `Int`, not a result. The price is that the "no" case ends
everything. Each host does it in its own way, `panic` on Go and a thrown `Error` on
JavaScript, and each prints the reason.

<!-- file docs/book/code/fail/crash.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn main() {
    expect result.'ok(h) = half(10) else "ten is even"
    io.print_int(h)
    expect result.'ok(k) = half(7) else "seven is not even"
    io.print_int(k)
    io.print_line("never printed")
}
```

<!-- run windows docs/book/code/fail/crash.oro -->
```
5
seven is not even
```

The first `expect` held. The second did not: the program printed its reason and ended, and
the last two lines never ran.

The reason is not optional, and that is the point of the construct. `expect` is where the language lets
you say "trust me". (It is written over a smaller thing, `abandon("why")`, which stops the program where it
stands and may be called by itself; and [chapter 46](proofs.md)'s `-checked` stops one at a claim that fails.) The sentence after `else` is
you writing down *why* you believe it, for the person who will read it on the day it turns
out to be false. `"unreachable"` and `"cannot happen"` are bad reasons. `"the config file was
written by this run"` is a good one.

`try` or `expect`? Ask who is at fault if it fails.

| if it fails, the fault is… | use | because |
|---|---|---|
| the world's: bad input, a missing file, a full disk | `try`, or `case` | the program should say so and carry on, or let its caller decide |
| the program's: something its own logic guarantees turned out false | `expect` | carrying on with a broken assumption does more harm than stopping |

Stopping at the first broken assumption sounds drastic, and it is one of the better ideas in
the field. The telephone switches Erlang was built for in the 1980s ran for years without a
break on the rule "let it crash": a part that finds itself confused stops at once, and
something outside it starts a fresh copy ([chapter 59](processes.md) is that rule, built). The alternative, a part that keeps running on
values it knows are wrong, is how small faults become large ones.

### What is known after giving up

Stopping has a second use, and it is about proof. A division owes that its divisor is not zero
([chapter 5](integers.md)), and here nothing says so:

<!-- file docs/book/code/fail/no-share.oro -->
```oro
fn share(total ∈ 0..1000, people ∈ 0..10) (Int) { total / people }

export fn each(people ∈ 0..10) (Int) { share(100, people) }
```

<!-- gen go docs/book/code/fail/no-share.oro -->
```
  known: 0 <= people, people <= 10
  false at: people = 0
```

One repair is a narrower header, `people ∈ 1..10`, which hands the duty to every caller. The
other is to say what the function does about it. If zero people is a mistake of the program
and there is no sensible answer, give up there:

<!-- file docs/book/code/fail/share.oro -->
```oro
use io

fn share(total ∈ 0..1000, people ∈ 0..10) (Int) {
    if people == 0 { abandon("nobody to share with") } else { () }
    total / people
}

export fn main() {
    io.print_int(share(100, 4))
    io.print_int(share(100, 0))
    io.print_int(share(100, 5))
}
```

<!-- run windows docs/book/code/fail/share.oro -->
```
25
nobody to share with
```

After `if people == 0 { abandon("…") } else { () }`, **the rest of the block knows `people !=
0`**: the only way past that line is the `else`. So the division is proven, with no `else`
branch wrapped round everything that follows. The second call stops the program with its
reason, and the third never runs.


`expect` may stand beside a buffer's writes too ([chapter 18](state.md)). `put` writes an element only
where the index is inside the buffer, and gives up otherwise:

<!-- file docs/book/code/fail/put.oro -->
```oro
use io

fn slot(n ∈ Nat, i ∈ Int) { if i ∈ 0..n-1 { 'some(i) } else { 'none } }

fn put(b ∈ Array(Int) inout, i ∈ Int, v ∈ 0..255) {
    expect 'some(k) = slot(len(b), i) else "put: index out of range"
    b[k] := v
}

export fn main() {
    var b := array { 0, 0, 0 }
    put(b, 1, 7)
    io.print_int(b[1])
    put(b, 4, 9)
    io.print_int(b[2])
}
```

<!-- run windows docs/book/code/fail/put.oro -->
```
7
put: index out of range
```

A function that writes a buffer hands the buffer's next version back to its caller, and a
crash has no next version to hand back. It needs none, because it never returns. The crash is
a value of the empty set, and there is exactly one way to go from the empty set to anything
else, so whatever was to happen after it is the crash itself. The buffer is left as it was,
and the program stops.

## 24.3 The world can say no

So far the failures were invented. Here is a real one. Reading a file can fail in ways no
program can prevent, and the library function says so in what it returns:

<!-- file docs/book/code/fail/file.oro -->
```oro
use io
use os
use result

fn size(path) {
    try result.'ok(data) = os.ReadFile(path) { result.'ok(len(data)) }
}

fn report(r) {
    case r {
        result.'ok(n) -> io.print_int(n)
        result.'err(why) -> case why {
            os.'not_found -> io.print_int(-1)
            os.'exists -> io.print_int(-2)
            os.'permission -> io.print_int(-3)
            os.'other(e) -> io.print_int(-4)
        }
    }
}

export fn main() {
    report(size("docs/book/code/fail/hello.txt"))
    report(size("docs/book/code/fail/no-such-file.txt"))
}
```

<!-- run go docs/book/code/fail/file.oro -->
```
12
-1
```

**`os.ReadFile(path)`** gives a result: `'ok` carrying the file's bytes ([chapter 14](tables.md)'s
`Array(0..255)`), or `'err` carrying the reason. `size` uses `try` to turn the bytes into
their count and let any failure through. `hello.txt` holds the twelve bytes of `hello, file`
and a line end. The other file does not exist.

The reason is itself a variant, declared in `os`:

```oro
pub set OsError = 'not_found ∪ 'exists ∪ 'permission ∪ 'other(error)
```

and `report`'s inner `case` must answer for all four ([chapter 11](data.md)). That is worth dwelling
on. With exceptions, "what can this call throw?" is answered by documentation that may be
out of date. Here it is answered by a set, and a `case` that forgets a member does not
compile. The three named kinds are the ones a program can usually do something about. The
fourth, `'other`, carries the host's own error for everything else.

<!-- run windows docs/book/code/fail/file.oro -->
```
12
-1
```

One source, and hosts that disagree about how a failure is reported. Go reports a missing file
as a returned value, the JVM throws an exception for it, and the Windows system call returns 0
and leaves a code to be fetched. The `os` module turns each into the same `os.'not_found`.

Writing a file can fail too, and that result is `relevant`:

<!-- file docs/book/code/fail/no-save.oro -->
```oro
use os

export fn save(path ∈ String, data ∈ Array(0..255)) (Int) {
    os.WriteFile(path, data)
    0
}
```

<!-- gen go docs/book/code/fail/no-save.oro -->
```
oro: save, line 4: the result of os.WriteFile is a value of a relevant type (spec/errors.md §7), and it is discarded: use it, or discard it with ignore(…)
```

This is the fifty-year-old C bug, refused. The program believed it had saved the user's
work and never asked. Ask:

<!-- file docs/book/code/fail/save.oro -->
```oro
use os
use result

export fn save(path ∈ String, data ∈ Array(0..255)) (Int) {
    case os.WriteFile(path, data) { result.'ok(u) -> 0; result.'err(why) -> 1 }
}
```

<!-- gen go docs/book/code/fail/save.oro -->
```go
func FailSave(v0 string, v1 []byte) int {
    v3 := (os.WriteFile(v0, v1, os.FileMode(438)))
    if (v3 == nil) {
        return 0
    }
    return 1
}
```

On Go, `os.WriteFile` returns an `error` that is `nil` when all went well, and the `case` is
the test `v3 == nil`: Go's own convention, used as it stands. Nothing was wrapped. On a host
that throws, the JVM for one, the emitted code has one `try`/`catch` around the call, and that is
the bridge that turns the exception back into a value ([chapter 60](targets.md)). (`'ok(u)` carries the empty tuple `()`: a write that
worked has nothing to report.)

## 24.4 Failures of your own

`Result` is a library declaration, not a built-in. Any variant can say which case is its
success and that it must not be dropped:

<!-- file docs/book/code/fail/own.oro -->
```oro
set Parsed = 'value(Int) ∪ 'empty ∪ 'bad(Int) success 'value relevant

fn digit(c ∈ 0..127) {
    case {
        c == 0 -> 'empty
        c >= 48 && c <= 57 -> 'value(c - 48)
        else -> 'bad(c)
    }
}

export fn twice(c ∈ 0..127) (Parsed) {
    try 'value(d) = digit(c) { 'value(2 * d) }
}
```

<!-- gen go docs/book/code/fail/own.oro -->
```go
func FailTwice(v0 int) (int, int) {
    var v3 int
    var v4 int
    if (v0 == 0) {
        v3, v4 = 1, 0
    } else {
        if ((v0 >= 48) && (v0 <= 57)) {
            v3, v4 = 0, (v0 - 48)
        } else {
            v3, v4 = 2, v0
        }
    }
    if (v3 == 0) {
        return 0, (2 * v4)
    }
    if (v3 == 1) {
        return 1, 0
    }
    return 2, v4
}
```

`Parsed` has one success and *two* ways to fail, one of which carries the offending
character. `try 'value(d) = …` continues on `'value` and passes `'empty` and `'bad(c)` out
as they are. A domain usually has its own failures (an order can be `'out_of_stock`,
`'card_declined`, `'address_unknown`), and a variant that names them is better documentation
than any comment.

One rule: **every `try` in a chain passes failures of the same kind**, since they all become
the answer of one function. When two steps fail in different ways, translate one into the
other. `result.err_map(f, r)` applies `f` to the reason inside an `'err` and leaves an `'ok`
alone:

<!-- file docs/book/code/fail/kinds.oro -->
```oro
use result

set Why = 'odd(Int) ∪ 'too_big

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

fn check(n ∈ 0..1000000) { if n > 1000 { result.'err('too_big) } else { result.'ok(n) } }

export fn code(n ∈ 0..1000000) (Int) {
    r = try result.'ok(m) = check(n) { result.err_map(fn(e) { 'odd(e) }, half(m)) }
    case r {
        result.'ok(v) -> v
        result.'err(why) -> case why { 'odd(k) -> -1; 'too_big -> -2 }
    }
}
```

<!-- gen go docs/book/code/fail/kinds.oro -->
```go
func FailCode(v0 int) int {
    var v3 int
    if (v0 > 1000) {
        v3 = 1
    } else {
        v3 = 0
    }
    var v12 int
    var v13 int
    var v14 int
    if (v0 <= 1000) {
        if ((v0 & 1) == 0) {
            v12, v13, v14 = 0, (v0 >> 1), 0
        } else {
            v12, v13, v14 = 1, 0, 0
        }
    } else {
        v12, v13, v14 = 1, 0, v3
    }
    if (v12 == 0) {
        return v13
    }
    if (v14 == 0) {
        return -1
    }
    return -2
}
```

`check` fails with a `Why`. `half` fails with an integer. `err_map(fn(e) { 'odd(e) }, …)`
wraps `half`'s integer as a `Why`, so the two can share a chain. The final `case` answers for
every kind.

Then look at the Go. Two variants, a `try`, a function passed to `err_map`, a nested `case`:
what is left of them is a handful of local integers, the tags and what they carry, and tests of
those. No object, no allocation, no call: `err_map` and the function handed to it were run by
the compiler. The whole apparatus of this chapter is a way of *writing down* which failures
exist and where they go, and what runs is the tests the problem needed plus at most a tag
compare per step.

## What to remember

- **A `relevant` value must be used on every path.** `ignore(e)` discards one on purpose.
- **`expect 'ok(x) = e else "why"`** continues on success and stops the program otherwise,
  printing the reason. Use it when failing means the program is wrong, and write a reason
  worth reading.
- **`os.ReadFile` and `os.WriteFile` give results**, and the reasons are a variant: not
  found, exists, permission, other.
- **Any variant can declare `success 'c` and `relevant`.** Name your domain's failures.
  `result.err_map` translates one kind of failure into another.

## Exercises

1. `digit` of the last chapter fails for a number that is no digit's. Where the program itself
   wrote the number, 55, a failure would be the program's own mistake. Take the digit with
   `expect`, and say why in its text.

### Answers

<!-- file docs/book/code/fail/ex-expect.oro -->
```oro
use io
use result

fn digit(c ∈ 0..255) { if 48 <= c && c <= 57 { result.'ok(c - 48) } else { result.'err(c) } }

export fn main() {
    expect result.'ok(d) = digit(55) else "55 is a digit, or the table of characters has changed"
    io.print_int(d)
}
```

<!-- run go docs/book/code/fail/ex-expect.oro -->
```
7
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#failures).

Next: [chapter 25](modules.md), Modules: where a name lives.
