# The compiler, following one program

This is the program, and every output below is what the compiler really gave for it on 2026-12-27.

```oro
fn square(x ∈ 0..1000) (r ∈ Int) ensure r == x * x { x * x }

export fn total(t ∈ Array(0..1000)) (r ∈ Int) where len(t) <= 1000000 {
  loop i = 0, s = 0 {
    i < len(t) -> again(i + 1, s + square(t[i]))
    else -> s
  }
}
```

The sections follow `oro gen sum.oro` in order. The function that drives most of it is `Compile` in [eval/compile.go](../../eval/compile.go), called from
[cmd/gen/gen.go](../../cmd/gen/gen.go).

## 1. Load the target

The target is read before the program, because it says what names exist. A target has three parts:

- **a printer**: one of `go`, `js`, `java`, `llvm`;
- **declarations**: for each host function, its header and how it is written;
- **realizations**: how the host does each operation of the language, such as `+` or `++`.

```oro
pub fn tick(n ∈ 0..9) (Int) { host expr "clock.Tick(${n})" import "example.com/clock" }
```

Targets are built from layers. `windows` adds to `win32`, which adds to `llvm`. Inside a layer two files may not disagree about a name; between
layers the nearer one wins.

Windows alone has thousands of functions, so a compile first loads only the modules the program mentions. If that part does not work out, it
loads everything and tries again.

*Code:* [emit/target.go](../../emit/target.go), [emit/loadpart.go](../../emit/loadpart.go). *Rules:* [target-system.md](../spec/target-system.md).

## 2. Read the program

```
text ──► tokens ──► tree ──► terms ──► names resolved
         jlex.go    jparse.go desugar.go  reduce.go
```

The tree has one shape for each construct of the language. *Desugaring* then turns it into a very small language of seven kinds of term: a name,
an integer, a number, a string, a truth value, a function and a call. A `case`, a `try` and a pattern all become these.

Resolving finds what each name means: a local, a definition of this file, of a library, or the target's. A name nobody has is refused here.

*Code:* [core/](../../core/). *Rules:* [j.md](../spec/j.md), [abstract.md](../spec/abstract.md).

## 3. Run what is known: the evaluator

The evaluator is an interpreter that sometimes meets a value it does not know yet. If it knows both numbers, `2 + 3` is `5` and no code is made.
If it does not know `x`, then `x * x` becomes an instruction and the result is a new unknown.

`oro stage sum.oro` shows what is left. `square` is gone, and so is the call:

```
total =
fn(t) { loop i = 0, s = 0 { i < len(t) -> { v1 = t(i); again(i + 1, s + v1 * v1) }; else -> s } }
```

A function given to a function, a record of functions, a module and a `var` are all gone by the end of this stage. That is why abstractions cost
nothing when the program runs.

**Claims are written down here and not yet decided.** Whenever the program says something that must be true, the evaluator puts a `require` at that
place. Our program gives these:

| where | what is owed |
|---|---|
| `t[i]` | `0 <= i && i < len(t)` |
| `square(t[i])` | the argument is in `0..1000` |
| `square` itself | its body gives `r == x * x`: proven once, at the definition, and then used at each call |
| `where len(t) <= 1000000` | nothing: it is *assumed*, since whoever calls `total` promises it |

A [ledger](../../eval/ledger.go) numbers every claim written in the program. At the end of a compile, each one must have been proven, assumed or
shown to be unreachable. One with no answer is a fault of the compiler and is reported.

*Code:* [eval/eval.go](../../eval/eval.go), [call.go](../../eval/call.go), [claim.go](../../eval/claim.go), [define.go](../../eval/define.go).
*Rules:* [eval.md](../spec/eval.md).

## 4. The IR

The evaluator's output is the IR, the *intermediate representation*. It is a small typed language in which every value has a number and is never
changed. This is the loop's body, as the evaluator leaves it, with the claims shortened:

```
(val (%10 bool) (lt %7 %9))                      is i < len(t) ?
(branch %10
  (region
    (pi %11 int (%7 lt %9))                      i again, in the arm where i < len(t) is known
    (val (%14 int) (add exact %11 %13))          i + 1
    (do (require (claim … "0 <= i && i < len(t)") …))
    (val (%15 int) (index %12 %11))              t[i]
    …
    (continue %14 %18))                          again(i + 1, s + …)
```

`pi` is the important idea. Inside the arm, `i` gets a **new name** that carries what the test said. Whoever asks later what is known of `%11` finds
`i < len(t)` attached to it, and needs no search.

The IR has two stages:

- **A**, what the evaluator writes: numbers are ordinary whole numbers of any size, and claims are still in it;
- **P**, what a printer reads: every number has a range and a representation, and no claims are left.

You can see both: `ORO_IRA_DIR=DIR` writes stage A, and `oro gen -ir=FILE` writes stage P.

*Code:* [ir/ir.go](../../ir/ir.go), [builder.go](../../ir/builder.go). *Rules:* [ir.md](../spec/ir.md).

## 5. One body or many

In a small program, a call is replaced by the function's body, which the evaluator runs there. That gives the best code, because each copy knows its own
arguments. In a large program it is also the largest cost: in one tool of 2,700 lines, 92% of the values were second and later copies.

A program of 100 statements or more has each body compiled **once** instead (since 2026-12-28; the plain JVM not). If a proof needs to see inside a function, that
function is opened again at its calls. If it still fails, the whole program is compiled the old way, so no program is refused because of this.

## 6. Prove or refuse

This half is the function `legal` in [ir/builder.go](../../ir/builder.go). In order:

1. **Kinds.** Nothing uses a number as a text.
2. **Things of the host's.** What was lent is not used after its end. What was taken is given back once, such as a handle by `CloseHandle`.
3. **Decimals.** A number with decimal places is given a scale, so that it becomes a whole number.
4. **Claims.** Each `require` is proven, or the program is refused.
5. **Ranges and loops.** Every value gets a range, every operation must fit the target's word, and every loop is asked whether it ends.

**How a claim is proven.** The prover gathers what is known on the way to that point, adds the *opposite* of the claim, and looks for a
contradiction. If it finds one, the claim is true. Two methods for whole numbers answer: the simplex first, which is quick, and then the Omega
test, which is complete.

If that fails inside a loop, the compiler looks for an *invariant*, something true at every turn. It starts from many candidates and drops each one
that the first turn or a next turn does not keep. What is left is true, and the claim is asked again with it.

**How a false claim is found.** A search for a proof only ends early when there is one, so a wrong line would cost the most. Before the search, and
beside it, the function is run on made-up inputs that its header allows, and each claim is computed. If one comes out false, the search stops and
the program is refused with those inputs. The prover has a veto: when it can show that these values cannot happen, the run is thrown away
([runfalse](../../gauntlet/results/runfalse-2026-12-29.md)).

**How ranges are found.** The compiler goes round a loop with ranges instead of numbers until nothing changes. Here it finds `i ∈ 0..1000000` and
`s ∈ 0..1000000000000`, so nothing passes 64 bits, and it says:

```
note: total: 3 of 3 integer operations bounded; 1 of 1 loop(s) proven terminating
```

**When it is wrong**, the refusal says what was known and, where it can, the values of such a run. With `t[i + 1]` in place of `t[i]`:

```
total, line 5: t[i + 1] is an indexing, and i + 1 < len(t) does not follow
  known: len(t) <= 1000000, 0 <= i, i <= 999999, i < len(t)
  false at: t = array { 1, 0, 1000000 }, i = 2
```

*Code:* [prove.go](../../ir/prove.go), [runfalse.go](../../ir/runfalse.go) (the runs), [invariant.go](../../ir/invariant.go), [interval.go](../../ir/interval.go),
[decide.go](../../ir/decide.go), [sct.go](../../ir/sct.go) (loops), [taken.go](../../ir/taken.go) (handles), [presburger/](../../presburger/).

## 7. Choose how each value is held

This half is `represent`, in [ir/builder.go](../../ir/builder.go) and [ir/pipeline.go](../../ir/pipeline.go). The program is already right; this
decides how fast it is.

| question | choices |
|---|---|
| how is a whole number held? | a word, an unsigned word, two words, or a number of any size |
| how is a table held? | by its values' range: here `0..1000` fits 16 bits, so Go gets `[]uint16` |
| what is a map where the host has none? | a table with a hash, on Windows |
| who frees memory? | on Windows: one owner for each value, freed where it is last used; a dead table's memory may go to the next one |
| how is each operation done? | the target's realization, the cheapest whose conditions are proven |

After a pass that changes the operations, the ranges are computed again. Most of the time of this half is that.

Without the `where len(t) <= 1000000`, the same program is still accepted, but nothing limits the sum. The compiler then keeps `s` in two words
while it adds, and answers a `*big.Int` on Go.

## 8. Verify and print

Before anything is printed, a separate [verifier](../../ir/verify.go) checks the finished IR against its own rules: every value is defined before
it is used, types agree, a table is freed once and not read after. It does not trust the passes that made it.

The four printers read the IR and nothing else. The same program:

```go
func SumTotal(v0 []uint16) int {
	var v7 int = 0
	var v8 int = 0
	for ; ; v7 = (v7 + 1) {
		if (v7 < len(v0)) {
			v15 := int(v0[v7])
			v8 = (v8 + (v15 * v15))
			continue
		}
		break
	}
	return v8
}
```

```js
export function sumTotal(v0) {
	let v7 = 0;
	let v8 = 0;
	for (;; v7 = (v7 + 1)) {
		if ((v7 < v0.length)) {
			const v15 = v0[v7];
			v8 = (v8 + (v15 * v15));
			continue;
		}
		return v8;
	}
}
```

```llvm
.then6:
  %v14 = add nuw nsw i64 %v7, 1
  …
  %v15 = zext i16 %.b11 to i64
  %v16 = mul nuw nsw i64 %v15, %v15
  %v17 = add nuw nsw i64 %v8, %v16
```

On Windows, `nuw nsw` tells LLVM that the operation cannot overflow. It is written only because the compiler proved it, and it lets LLVM optimize
further.

`oro gen` stops here. `oro build` gives the text to the host's own tools, `go` or `clang` with its linker, and `oro run` then runs the result.

## 9. When a program is refused

The first refusal stops the compile. The compiler then starts again in another mode to look for **other** faults, so that you see them together.
What depends on something already refused is not asked. This second search can cost far more than the first
([eval/others.go](../../eval/others.go)): one broken heap was refused in under a second, and the search after it took 41. A fix is written and not
tested yet.

## 10. What the compiler remembers between runs

Some answers are kept on disk, in `%LocalAppData%\oroboros`: the compiler's own arithmetic functions, already compiled for a target, and claims
already proven of exactly the same text by the same compiler. That a definition keeps what its header says is kept too, so a later compile does not stage it again to ask
([eval/verdict.go](../../eval/verdict.go)); what its body asserts is still asked at each call. Whether an operation fits its word is asked once as well. `ORO_NOCACHE=1` turns this off.

## Useful switches

| | |
|---|---|
| `oro check -v FILE` | what is proven, function by function |
| `oro check -target=all FILE` | which targets accept it, and why not |
| `oro stage FILE` | what is left after the evaluator |
| `oro gen -ir=OUT FILE` | the finished IR |
| `ORO_IRA_DIR=DIR` | the IR as the evaluator leaves it |
| `ORO_RUN=1` | runs each function in the compiler, against an invented host that promises only what its declarations say, and stops at a proven claim that is false |
| `ORO_FALSE=whole` | with `ORO_RUN`: asks every proven claim of all the runs that look for a false one, and not of the first tenth |
| `oro run -orders=N FILE` | runs a program of processes in N different orders |
