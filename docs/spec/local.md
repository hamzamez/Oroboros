# `var`: a scope of local state

Status: built. [ADR 0047](../decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md),
[0052](../decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md), [0048](../decisions/0048-a-host-writes-a-cell-through-a-reference.md),
and since the evaluator [0205](../decisions/0205-a-place-is-a-static-value.md), whose three rules took the place of the translation's
nine. Rewritten in J 2026-12-12; the document in the notation J replaced, with the translation S and its rules R0 to R4, is in git, at
5982cfeb. A block marked `oro` is read, and one with an entry point compiled, by `TestTheSpecificationsBlocksAreJ`.

```oro
export fn primes(n ∈ 2..100000) (Array(Bool)) {
    var composite := array { false : _ ∈ 0..n-1 }
    loop i = 2 {
        i * i >= n -> ()
        else -> {
            loop j = i * i {
                j < n -> { composite[j] := true; again(j + i) }
                else  -> ()
            }
            again(i + 1)
        }
    }
    composite
}
```

---

## 1. What it is

`var x := e` binds **local state**: a place its block may write, `x := v`, and whose value nothing outside can see change, so the block is a
function of its inputs. It is Reynolds' `new x in C` (Idealized Algol, 1981), observationally pure by parametricity (O'Hearn and Tennent
1995), and the state monad's `runST` (Launchbury and Peyton Jones 1994).

**What it is bound to decides what it is**:

| bound to | it is | |
|---|---|---|
| a table, `array { … }`, or one there is, `xs` | a **buffer** holding those contents | its elements are written, `b[i] := v`. One bound to a table there is copies it, one another `var` holds among them, unless that `var` is not named again |
| `map(cap)`, or a map there is | a **map buffer** | `m[k] := v` inserts ([maps.md](maps.md)) |
| anything else | a **cell** | a record's field or a tuple's part is written too, `p.l := v`, and a table's element in it, `p.t[i] := v` |

A cell is a buffer of length one, so this is one thing with three index sets. `array { 0 : _ ∈ 0..n-1 }` is a buffer already zero on every
host, and is made so, with no loop that fills it.

## 2. Buffers

### 2.1 In program order

A read sees the last write before it on its path, a buffer's as a cell's:

| form | means |
|---|---|
| `b[i] := e` | `b := set(b, i, e)`, McCarthy's store on the current contents |
| `b[i][j] := e` | the same at (i, j): a table of tuples is a function of both ([products.md](products.md)) |
| `p.t[i] := e` | the store into the table that is p's component t, where it lies ([ADR 0310](../decisions/0310-a-table-in-a-record-is-written-where-it-lies.md)) |
| `p.l := e` | `p := p with { l : v }`, v what e made: p is read after e, so what e wrote in the rest of p stays |
| `x₁[i₁], …, xₖ[iₖ] := e₁, …, eₖ` | every index and right side first, then the stores, left to right: Dijkstra's concurrent assignment |

```oro
export fn rotate(n ∈ 3..99) (Array(0..99)) {
    var b := array { k : k ∈ 0..n-1 }
    b[0], b[1], b[2] := b[1], b[2], b[0]
    b
}
```

**A store owes its table's domain**, `0 <= i < len(b)`, as a read does ([ADR 0119](../decisions/0119-a-store-owes-its-tables-domain.md)).

**A loop carries what it writes** and nothing else: a place its body writes is one of the loop's variables, which is what it would be
written by hand. So a program with a cell and the program with a loop variable are one program in what is emitted.

**A name bound to a buffer is the table it holds then**, as a name bound to a cell is its value then, and a table by a rule is of what its places hold then ([tables.md](tables.md) §4). The buffer may be written after it,
and the name stands for the contents before:

```oro
export fn before(n ∈ 1..99) (Array(Int)) {
    var b := array { 0 : _ ∈ 0..n-1 }
    b[0] := 7
    c = b
    b[0] := 8
    c
}
```

is the table with 7 in it, the second store read by nothing. But the two are one storage, so where both are wanted the store has written
over the one kept, and the program is refused (P3, below); `c = alloc(b)` is a table of its own.

**The block's value freezes what it returns**: a buffer that leaves its scope is a table, which nothing writes again
([ADR 0031](../decisions/0031-a-builds-result-is-a-product.md)).

## 3. What a place is, and the three rules

A place is a value of the static level, as a function is. A λ may capture one, and means what it holds when the λ runs:

```oro
export fn sum3(n ∈ 0..9) (Int) {
    var total := n
    add = fn(x) { total := total + x }
    add(1)
    add(2)
    total
}
```

is `n + 1 + 2`. The evaluator keeps the store beside the program as it stages ([eval.md](eval.md) §7), so a cell whose uses are all known is
gone from what is emitted, and one a loop changes is a variable of the loop: never memory, never an allocation.

| | rule | why |
|---|---|---|
| P1 | a place does not leave its scope, but with a function that reaches it, and then it is the enclosing block's (ADR 0307) | outside it there is no store to read |
| P2 | two places lent to one call do not overlap | writing one would change the other, and which is written last is not the program's to say |
| P3 | a buffer's contents are not kept once written over | one storage holds one of the two |

So a λ handed to a host that runs it during the call may write a cell only where the host promises the order of its calls, `ordered` or at
most one ([callbacks.md](callbacks.md), ADR 0143), and a λ the host keeps has a static slot for its state (ADR 0133).

## 4. The scope's value

A block's value is its last expression's: a cell's, a frozen buffer's, or a product of them. A cell's last value leaves only where it is in
it.

```oro
export fn both(n ∈ 0..9) ((Int, Int)) {
    var c := n
    var d := 0
    if n > 3 {
        c := 1
        d := 2
    } else {
        ()
    }
    (c, d)
}
```

An `if` that writes is a join: each place it writes has one value after it, the arm's that ran ([choice.md](choice.md) §7).

## 5. A place lent to a call

**To a definition of the program.** A parameter's mode says it is a place, `c ∈ Int inout` a cell and `b ∈ Array(V) inout` a buffer, and
the definition writes the caller's:

```oro
fn fill(b ∈ Array(0..9) inout, v ∈ 0..9) () {
    loop i = 0 {
        i >= len(b) -> ()
        else        -> { b[i] := v; again(i + 1) }
    }
}

fn bump(c ∈ Int inout) () { c := c + 1 }

export fn nines(n ∈ 1..99) (Array(0..9)) {
    var b := array { 0 : _ ∈ 0..n-1 }
    var c := 8
    bump(c)
    fill(b, 9)
    b
}
```

A cell's set is owed at the call and what comes back is in it. It may be a variant's, `k ∈ Option(0..9) inout`, except at an entry point, where a variant is no parameter ([variantplace](../../gauntlet/results/variantplace-2027-01-01.md)). A mode is read at a call, by the name of what is called, so a definition with
one is not bound to another name or handed on (M1, [modes](../../gauntlet/results/modes-2026-11-29.md)).

**To a host.** A host function f : X × Ref T → R that writes through the address it is given, and keeps none, is f′ : X × T → R × T. So the
call passes the address of a fresh copy of the cell's value, and after it the cell holds what the copy does
([ADR 0048](../decisions/0048-a-host-writes-a-cell-through-a-reference.md)):

```oro
use go/fmt
use go

export fn main() {
    var age := 0
    var name := ""
    (n, e) = fmt.Sscan("42 ana", age, name)
    ignore(e)
    ignore(n)
    fmt.Println(age, name)
}
```

A table's copy is its contents, to its last row, and no storage another name reads ([celltable](../../gauntlet/results/celltable-2026-12-24.md)). What the host left there is known only to be in the cell's set. The declaration says which parameters are places, `inout`; a C function's
`_Out_`, which it never reads, is no place but a result of the declaration ([ADR 0131](../decisions/0131-an-out-parameter-is-a-result.md)). A
buffer is lent whole, or a segment of it, `b[lo:hi]` ([ADR 0070](../decisions/0070-a-header-is-the-callers-view-of-a-borrow.md), 0074), and
what the call leaves in it is what its `ensure` says of `b'`.

**On each target.** Go: a variable whose address is passed, declared once at the function's top, so that a loop allocates none
([outcells](../../gauntlet/results/outcells-2026-10-09.md)). Windows: a stack slot. A page: no browser function takes an address.

What a declaration is lent reaches the core as two marks of the loader's, `cells` and `borrows`, which no program writes.

## 6. `out T`: a cell for one call

Where the program chooses what a host writes, a Go function's `...any`, `out T` is a fresh cell of T holding its zero, for the one call,
whose value is then the cells' values followed by the call's own:

`out` is the language's only before a set, where an argument stands, and the reader gives it a name no program can write, `#out`: `out(b)` is a call of
what the program itself named `out` (base64-2026-12-19).

```oro
use go/fmt
use go

export fn main() {
    (age, name, n, e) = fmt.Sscan("42 ana", out Int, out go.bytestring)
    ignore(e)
    fmt.Println(age, name, n)
}
```

**T is the whole of what the cell holds.** A host is given the cell and not the set, so what it wrote is known to be of the cell's type and no less: `out Int` is Go's
`int`, `out Array(0..255)` its `[]byte`, and `out 0..5` is refused, since 85 may be written there
([outwhole](../../gauntlet/results/outwhole-2026-12-23.md)). What the program needs of the value it asks, with an `if`.

## 7. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `x = 3; x := 4` | *"`:=` writes a `var` … a name bound with `=` is a value, which never changes"* |
| `b[n] := 7`, where `len(b) == n` | *"b[n] := … is a store, defined only on its table's domain, and n < len(b) is false here"* |
| `{ var c := n; fn() { c } }()` | **accepted**: n. The cell lives with the function (ADR 0307) |
| `c = if b { counter(1) } else { counter(2) }`, b known when it runs | *"which function a choice gives is not known before the program runs, and a function is a value of staging …: apply it in each arm"* |
| `loop i = 0, k = counter(7) { …; else -> again(i + 1, counter(i)) }` | *"a variable of this loop is a function, and another after a round: … Call it in the round, and carry what it answers"* |
| `two(b, b)`, two `inout` parameters | *"one place is lent to one call of two twice (ADR 0205, P2)"* |
| `c = b; b[0] := 8; c[0]` | *"a buffer's contents are read here as they were before a store: keep what is needed of them first, or copy it with alloc (ADR 0205, P3)"* |
| `c = b; b[0] := 8; (b, c)` | *"a buffer is kept here as it was before a later store into it, and that store wrote over it: copy it before the store, `c = alloc(b)`"* |
| `bump(n)`, n a value | *"bump's parameter c takes a cell in scope, and is given a value"* |
| `g = bump; g(c)` | the same: *"a definition with a mode is called by its name, with a `var`"* |
| `x, y := y, x` | **accepted**, and swaps: both right sides are read first |

## 8. Not built

- **A set on a cell**, `var c ∈ 0..200 := 0`: what a cell holds is known by what is written to it.
- **A buffer made of a table nothing reads after**, in place. It is copied.
- **A host's `out` whose set its result names**, `errors.As`.
