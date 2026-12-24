# Research: the host calls methods on the program's value

*2026-12-24. **Agreed** (hamza, 2026-12-24: "I agree to the methods-research.md"), §8's three questions as recommended. Nothing here is built. It rests on [ADR 0133](decisions/0133-the-window-procedure-is-a-lambda-at-the-hosts-field-over-a-cell-in-scope.md) (a function in a record given to Windows),
[ADR 0143](decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md), [ADR 0267](decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md) and [kept-research](kept-research.md).*

**The answer in short.** An object is a record of functions that share what is in scope, and the language has both. A program writes the record where the host's interface is wanted. What each function owes is already written: it is the header the target declares for *calling* that method,
read from the other side. No word is added to the language, and one line to a target's file.

## 1. The programs

A reader that turns the letters it reads, as Go's own tour asks its students to write:

```
export fn main() {
    r = strings.NewReader("Lbh penpxrq gur pbqr!\n")
    ignore(io.Copy(os.Stdout(), record { Read : fn(p) {
        (n, e) = r.Read(p)
        loop i = 0 { i < n -> { p[i] := turn(p[i]); again(i + 1) }; else -> (n, e) }
    } }))
}
```

A flag the program reads for itself:

```
export fn main() {
    var n := 0
    flag.Var(record { String : fn() { "" }, Set : fn(s) { if n < 9 { n := n + 1 }; 'none } }, "name", "a name, as often as you like")
    flag.Parse()
    fmt.Println(n)
}
```

Asked of today's compiler, both stop at one place, `a record where one value is wanted`. **The same shape is accepted today for Windows**: a window's class is a record one of whose fields is a function over a cell (`examples/native/wndproc-win.oro`).

## 2. How much it is

Of 158 packages of Go's library (its Go tools left out), read by a program over their types:

| | |
|---|---:|
| functions and methods | 4,176 |
| that take an interface a program could implement | 460 |
| those interfaces that some function takes | 53 of 167 |
| `io.Reader`, `io.Writer`, `context.Context` | 103, 82, 81 |
| interfaces of one method | 75 of 167 |

These functions are declared already and take Go's own values. So this adds few names to the count (9,297 of 9,433) and widens what 460 of them can be given.

## 3. What it is

An interface is a signature Σ = { mᵢ : Aᵢ → Bᵢ }. A value of it is a state, hidden, with one step for each method: ∃S. S × Πᵢ (S × Aᵢ → S × Bᵢ). This is Mitchell and Plotkin's reading of an abstract type (1988), Reichel's and Jacobs' coalgebra (1995, 1996), and what Cook (2009) says an object is, against an
abstract type: a value known only by its functions. With one method it is a function with a state, which is what the host may be given already. **So the one new thing is several functions over one state**, and a record of λs over a cell in scope is exactly that: S is the cell, hidden because no one else has its name.

## 4. The header, read from the other side

`Read` is declared for a program that calls it:

```
pub fn Read(self ∈ Reader, p ∈ Array(0..255) inout) (n ∈ 0..2^63-1, r ∈ result.Result((), error)) ensure n <= len(p') && len(p') == len(p)
```

| | the program calls the host's `Read` | the host calls the program's |
|---|---|---|
| p's set, the `where` | the program owes it | the program may assume it |
| the result's sets, the `ensure` | the program may assume it | the program owes it |

**Proposition.** Let every function of the record meet its header, assuming its `where` and proving its `ensure`. Then no reasoning that holds of every value of the interface by its headers alone fails of this one. *Why*: such reasoning uses of a call only that its `where` was met and its `ensure` follows; that is what was
proven, call by call, the state being any. It is Liskov and Wing's behavioural subtyping (1994), with the header as the specification. ∎

**What it buys over Go.** Go checks a method's types and says the rest in comments. A `Read` that answers more than `len(p)` compiles in Go and breaks its caller; here it is refused, because `n <= len(p')` does not follow.

**The trap.** A header weaker than the host's contract is harmless to a caller, who assumes less, and wrong for one who implements, who would owe less. Go's `io.Writer` says a write that takes fewer bytes than it was given must answer an error; the declared header does not say so, and nobody was hurt by it until now.
So each interface is read again before a program may give one, and a line in the target's file says it has been:

```
repr Writer record { Write }
```

*the representation of a Writer of the program's is a record of these functions*. Without the line, a record is refused there in words. This is the one new line, in target files alone.

## 5. When the host calls

A parameter says it today, of functions, and an object is given by the same words: `ensure w' ↦ _`, it is given back at the return, so called during the call only; without it, the host may keep it, and a cell it touches must be `main`'s; and where the calls may overlap, it holds only what may be shared (ADR 0267).
Nothing known of the cell outlives a call that may run a method, as for every function the host has.

## 6. What is made of it

- **Go**: a type for each record written, its methods the functions' text, its fields what they read of the scope; a cell of `main`'s that is kept is the package's variable, as it is now. **Not fields that are functions**, which is the first form one thinks of. Run by hand, `flag.PrintDefaults` makes a zero value of the type
  and calls its `String`: with the methods written on the type it prints, and with function fields it says `panic calling String method on zero main.oro3`. The first is also what a Go programmer writes, so the cost is Go's; not measured.
- **The browser**: an object with those names, `{ acceptNode(n) { … } }`; `NodeFilter` is the one the library asks for.
- **Windows**: COM's object, the address of a record whose first field is the address of a table of functions. The same answer, with three methods to count its owners that the program should not have to write. It needs what an address held by the host needs, so it comes after.

## 7. What is not covered

- **A state made while the program runs.** `fn counter(w) (io.Writer) { var n := 0; record { … } }` answers an object whose cell has ended. A record that reads only values (`rot13(r)` over a given reader) may be answered; one over a cell of the definition is refused, as today, and the cell is written in `main` or lent.
- **Objects in a table**, a different one each: their functions would be chosen while running. Where all are one record's text, the table is of what they read; until a program asks, refused.
- **A method Go asks for if it is there** (`io.Copy` asks a reader for `WriteTo`): not given, so Go does without it. A name the interface has not is refused.

## 8. For hamza

1. **The surface**: a record of functions, written where the interface is wanted, as for Windows. Recommended. *Not* a word such as `object`, nor `io.Reader { … }`: the place says which interface, and a second way to write a record says nothing more.
2. **The header is the claim**, read from the other side, and `repr T record { … }` in a target's file for each interface someone has read for it.
3. **The state is a cell in scope**, as the window procedure's, and an object that outlives its cell is refused.

If the three are agreed, the order is: `io.Writer` and `io.Reader` during a call; a kept object, `flag.Value`; `sort.Interface` and `heap`'s; one whose calls overlap, `slog.Handler`; the browser's filter; COM with its own research.

## References

Mitchell and Plotkin, *Abstract types have existential type*, TOPLAS 1988. Reichel, *An approach to object semantics based on terminal co-algebras*, MSCS 1995. Jacobs, *Objects and classes, co-algebraically*, 1996. Liskov and Wing, *A behavioral notion of subtyping*, TOPLAS 1994. Cook, *On understanding data abstraction, revisited*, OOPSLA 2009.
