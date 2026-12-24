# An object that answers an object

*2026-12-24. A proposal, for hamza to read: nothing here is decided or built. It goes on from [ADR 0284](decisions/0284-an-object-the-host-calls-is-a-record-of-functions.md), whose "not built" names it, and from [methods-research](methods-research.md) §7.*

**The answer in short.** A function of a record may answer a record, where the host's method answers an interface. No word is added. The new object holds values and no cell of its own. A definition whose answer is such a record may name itself inside the record's functions, which is no recursion that runs: the host's
next call takes the next step. What this leaves out, an object with a cell of its own, is one question for hamza (§6).

## 1. The programs

A handler of log records. `Logger.With("job", 7)` asks the handler for another one that writes `job=7` before each record's own attributes:

```
fn handler(before) {
    record {
        Enabled   : fn(_, level) { level >= 0 },
        Handle    : fn(_, r) { ignore(fmt.Println(before ++ Record.Message(r))); 'none },
        WithAttrs : fn(attrs) { handler(before ++ shown(attrs)) },
        WithGroup : fn(name) { handler(before ++ name ++ ".") }
    }
}

export fn main() { log = slog.New(handler("")); Logger.Info(Logger.With(log, "job", 7), "begun") }
```

A picture that is a formula, given to Go's PNG encoder:

```
png.Encode(out, record {
    ColorModel : fn() { color.GrayModel() },
    Bounds     : fn() { image.Rect(0, 0, 256, 256) },
    At         : fn(x, y) { color.Gray.color(color.Gray((x * y) mod 256)) }
})
```

In the second `At` answers an interface too, but what it answers is Go's own value, so nothing is made. The first is the subject.

## 2. How much it is

Of the 171 interfaces of Go's library that a program could implement (read by a program over their types; an interface with a private method is none), **45 have a method that answers an interface**: `slog.Handler` and `ast.Visitor`, which answer their own; `fs.FS`, `fs.File` and `http.FileSystem`; `image.Image`; `net.Listener`
and `net.Conn`; and 16 of `database/sql/driver`.

They are three cases, by what the answer is:

| | example | what is needed |
|---|---|---|
| the host's own value | `image.Image.At`, `net.Conn.LocalAddr` | that the method's answer may be of an interface: nothing is made |
| a new object of values | `slog.Handler.WithAttrs`, `ast.Visitor.Visit`, `fs.File.Stat` | §3 |
| a new object with a state that changes | `fs.FS.Open`, whose file knows how far it is read; `net.Listener.Accept`; the driver's `Rows` | §6 |

## 3. What it is

An interface Σ = { mᵢ : Aᵢ → Bᵢ } is a functor F(X) = Πᵢ Bᵢ(X)^Aᵢ, X where a method answers the interface itself. A value of it is an element of the final coalgebra νF, an object known by what it answers (Reichel 1995; Jacobs 1996).

`handler` is a map c : S → F(S), S the set of its parameters, here Σ\*. **Every such c has exactly one unfold ⟦c⟧ : S → νF** that commutes with it; that is finality. So `handler(s)` means something for every s, with no proof that anything ends: what runs is c, once for each call of the host.

**That is why it is no recursion.** [ADR 0014](decisions/0014-no-recursion.md) refuses a definition that calls itself because the call needs a stack and an end. Here the name stands under a function that only the host calls: Coquand's guard (1993). The rule is his, read off the text:

> A definition may name itself inside a function of a record it answers, and as that function's answer.

Anywhere else it is refused as it is today.

**It is made as Reynolds makes it** (1972): a function that outlives its call becomes a record of what it reads. S is what the record's functions read that is not in scope for good. In Go that is what a programmer writes, a type whose fields are S and whose methods are the functions' text:

```go
type handler struct{ before string }

func (o *handler) WithAttrs(as []slog.Attr) slog.Handler { return &handler{o.before + shown(as)} }
```

## 4. What S may be

Values: numbers, texts, a variant, a table no one writes again, and the host's own values, each with what is said of it. The first three cost what Go's own cost.

A cell in scope of `main` that the functions read or write is not in S. It is one place, shared by every object made, as it is by the functions of one record today: a handler that counts its records counts them all in one `n`. Where the calls may overlap it is behind its lock (ADR 0267), which is one for all the objects.

A cell of the definition itself has ended when the definition answers. It is refused, as today.

## 5. What is owed

- **The claims hold of every object by induction on the calls.** `handler`'s header is assumed of `before`, and owed where `WithAttrs` calls `handler`: a call like any other. So an invariant of S is written where the language writes claims, `fn handler(before ∈ String) where φ(before)`, and is proven once.
- **An answered object is kept** by who asked for it. So its functions hold what a kept function may hold, and their calls may overlap unless the header says otherwise.
- **The size of S may grow** with the calls, as `before` does. That is memory of the host's collector on Go and in the browser. On windows an object would be the program's own to give back, and COM's counting is what it would need; it waits with COM.

## 6. For hamza

1. **May a definition name itself there**, by the rule of §3? Recommended: no word is added, the meaning is unique, and the one other way to say it is a word for the unfold, `unfold(s, fn(s) { record { … } })`, which says the same with the state named twice. *Not* recursion allowed in general: ADR 0014 stands.
2. **An object with a cell of its own**, a file that knows how far it is read:

   ```
   Open : fn(name) { var at := 0; 'ok(record { Read : fn(p) { … at := at + n … }, … }) }
   ```

   The cell would live as long as the object, and the host says how long that is. That is a reference on the heap with one owner, the object, and today no cell outlives its block (R0). Two answers: **(a)** refuse it, and the program keeps the positions of all its open files in one table in `main`, each object holding its number, a
   value of S; **(b)** let a `var` captured only by an answered record's functions be a field of that object. The algebra allows (b): the object is the cell's one owner, νF's state S extended by a place, and no one else has its name. Recommended: (a) first, since it is §3 and nothing more, and (b) when a program written as (a) is worse
   for it.

## 7. The order, if agreed

An answer that is the host's own value (the picture); then §3 for an object that answers its own interface (`slog.Handler`, `ast.Visitor`), then another's (`fs.File.Stat`); each with its program.

## References

Reynolds, *Definitional interpreters for higher-order programming languages*, 1972. Coquand, *Infinite objects in type theory*, TYPES 1993. Reichel, *An approach to object semantics based on terminal co-algebras*, MSCS 1995. Jacobs, *Objects and classes, co-algebraically*, 1996.
