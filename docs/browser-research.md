# The browser: a page is a machine, and its handlers are kept

2026-11-29. hamza agreed (2026-11-28) to the browser now, beginning with this note and one program. The
target is ADR 0039's: the browser, with ECMAScript a layer under it and Node a third-party layer beside it.
Nothing in this repository has run in a browser; the JavaScript backend's host has been Node. This note
derives what a page is, what is missing, and the order. §8 lists the decisions.

## 1. A page is a Mealy machine

A page after its load runs no code but its handlers', and the HTML standard's event loop runs each to its
end before the next (a task, "run to completion"). So a page is

    s₀ ∈ S,     step_e : S × Args_e → S × O      one for each event source e

a Mealy machine over the disjoint union of its sources' events, Σ_e Args_e, whose outputs O are its calls on
the document. It is the window procedure's shape (concurrency-research §2.1), and the differences are two:
- Windows has one procedure with the message in its arguments, an element of the sum; a page has one function
  per source, the copairing's components: Σ_e Args_e → X ≅ Π_e (Args_e → X). The same machine, curried.
- The loop is the host's. On Windows the program runs it (`GetMessageA` … `DispatchMessageA`); a page has no
  loop of its own, and `main` ends before the first event.

## 2. A handler is kept

`addEventListener(type, f)` returns, and f is called at every later event. That is hamza's word `kept`
(views-finish-research, decided 2026-11-19): a callback is *during the call* (ADR 0143), *at a field* (ADR
0133) or *kept*. Let a kept f be λ(x̄). b over cells c₁ … c_k in scope.

**Theorem 1 (a kept λ's state is static).** The host may call f after every scope of the program has ended,
so a cell f captures outlives its scope. A cell is a binder of a block and its scope the block (ADR 0047), so
the only cells with the needed extent are those of a block that nothing encloses in time: `main`'s own, or a
module's. There is one of each, so the cell *is* a static slot: ADR 0133's Theorem T, whose premise was that
the host keeps the code, and nothing else of Windows. A kept λ capturing a cell of a loop's body, a
definition's or another λ's is refused: each activation of that scope would make another machine.

**Theorem 2 (run to completion separates main from the handlers).** No handler runs while `main` does, but
those `main`'s own calls dispatch (§3). So after `main` a handler starts from the slots as `main` or a handler
left them: each slot's fact at a handler's entry is the least fixed point of

    h = fact(main's exit) ⊔ ⨆_f exit_f(h)

over every kept λ f that writes it, which is ADR 0143's fixed point of one lent region with the registered
handlers as its body's disjoint union. A declared set, `set S = record { n ∈ 0..1000 }`, is a claim on it
decided so, and not an assumption.

**Theorem 3 (determinacy).** A page's outputs are a function of the word of its events: steps are functions
(ADR 0086's D, Theorem D of every construct), and the order of events is the input. Two events in two orders
may give two answers, as two lines of input do. Nothing is concurrent until a handler waits (`await`, a
promise, a worker), which is ADR 0081's, not built and not needed here.

## 3. A call may dispatch

`el.click()` and `dispatchEvent` run their handlers *before they return*, as `SendMessageA` does, and so do a
few others (focus, some DOM mutations). ADR 0133 item 5 already answered it: the state is lent to every host
call in its scope, written to the slot before and read back after, *with no classification of which calls
dispatch*. A page's host calls are the same: a slot's fact does not survive a host call. Nothing new.

## 4. What exists and what does not

| | exists | missing |
|---|---|---|
| the engine | the JavaScript backend (numbers, BigInt, tables, maps) | none of it is the browser's |
| the layers | one target `js`, Node's names among ECMAScript's | ECMAScript, the browser over it, Node over it |
| an event's λ | a callback during a call, on JavaScript the host's own closure (ADR 0143); at a C field (0133) | `kept` at a JavaScript parameter: Theorem 1 and 2 |
| the document | nothing | `Document`, `Element`, `Event`: host types, methods by hand, checked |
| the build | a `.mjs` run by Node | a page: an HTML file and the module beside it |
| a test | Node | Edge, headless: `--dump-dom` after a program that dispatches its own events |

**On JavaScript `kept` prints as it is written.** The host's closure captures a variable, the runtime keeps it
alive, and a static slot is a variable of the module's own scope. So the backend needs no lifting (Windows'
§6c), only the two theorems: which captures are allowed, and what is known of a slot.

## 5. The document is an algebra

A document is a tree the host holds; a program holds *handles* into it (`Element`), compared by identity,
`==` within the kind (ADR 0146's handle, on a host with garbage collection, so no release). Its operations:
- **reads**, a function of the document: `getElementById : String → 1 + Element` (null its niche),
  `textContent : Element → String`, `value`. None is pure: the document is state, and reads are ordered with
  writes by the program (ADR 0010).
- **writes**, actions of a monoid on documents: `setText(e, s)`, `append`, `remove`, `setAttribute`. The laws
  a program can rely on are the lens laws of text (put-get, get-put, put-put) at one element, and that
  `append` on an element already in the tree *moves* it: it is remove then insert.
- **registrations**, `on(e, type, f)`: the sum of sources grows by one.

A UI library over it (an element tree as data, a diff) is a fold from a value to writes, the language's own,
and is not needed for the first program.

## 6. The first program

In J as it is, with one new word, `kept`, and the names of a `browser/dom` module:

```oro
use browser/dom
set S = record { n ∈ 0..1000000 }

fn show(e ∈ dom.Element, n ∈ 0..1000000) { dom.set_text(e, decimal(n)) }

export fn main() {
    var s := record { n : 0 }
    case (dom.by_id("count"), dom.by_id("up"), dom.by_id("down")) {
        ('some(count), 'some(up), 'some(down)) -> {
            dom.on(up, "click", fn(e) { if s.n < 1000000 { s.n := s.n + 1 }; show(count, s.n) })
            dom.on(down, "click", fn(e) { if s.n > 0 { s.n := s.n - 1 }; show(count, s.n) })
            show(count, s.n)
        }
        _ -> ()
    }
}
```

with, in `targets/browser/dom.oro`,

```oro
set Element = host "Element"
fn by_id(id ∈ String) (Option(Element)) { host expr "document.getElementById(${id})" }
fn set_text(e ∈ Element, s ∈ String) (Element) { host stmt "${e}.textContent = ${s}" }
set Handler = fn(e ∈ Event) ()
fn on(t ∈ Element, type ∈ String, f ∈ Handler kept) (Element) { host stmt "${t}.addEventListener(${type}, ${f})" }
```

It meets everything above: two kept λs over one cell (Theorem 1), a bound on n proven by Theorem 2's fixed
point and not by a clamp, an Option at a host's null, a document's writes in program order. Its test appends
three buttons' clicks to the page (`el.click()`, §3) and compares Edge's dumped document with what hand-written
JavaScript leaves.

## 7. The order

1. **The layers**, behaviour unchanged: `ecmascript` (numbers, BigInt, typed arrays, Math), `browser` and `node`
   over it; `os` and `io`'s Node cells move to `node` (this is T5's JavaScript half), and what the repository
   runs under Node is built for `node`.
2. **`kept` at a JavaScript parameter**: j.md and the spec, Theorem 1's refusal, Theorem 2's fixed point, each
   its planted fault (a cell of a loop captured; a handler's bound assumed and not proven).
3. **`browser/dom`**, the names the counter calls, each checked against the host's own account of it (§8.2).
4. **The counter**, built to a page and run in Edge; then a list (an element made and removed per item), which
   asks for a kept λ per item: Theorem 1 refuses it (a scope per item makes a machine per item), so the
   program dispatches on the event's target from one handler, delegation, which is §1's sum written by hand.
5. The book's chapter on hosts.

## 8. Decisions for hamza

1. **The target's name and the layers'**: `browser` and `node` over `ecmascript` (recommended), with `js` kept as
   a name for nothing, or as `node`'s alias while the tests move.
2. **What the declarations are checked against.** The host's own account is WebIDL, the standards' interface
   files. They are not on this machine: the `webref` package collects them (a download, for your yes), or
   TypeScript's `lib.dom.d.ts`, which Node's tools carry on some machines (it is derived from WebIDL by
   Microsoft), or nothing until a program needs more than ten names.
3. **The program's page**: `build -target=browser -o page/` writes `index.html` and `main.mjs`, the HTML a file the
   program's author wrote beside the source (recommended), or one the compiler writes.
4. **A kept λ's capture**: a cell of `main`'s block (Theorem 1), or a module's cell too, which the language does
   not have (a `var` at a file's top). The counter needs only the first.
5. **An event's fields**: `Event` a host type with methods (`dom.target(e)`, recommended), or a record the host
   fills, which no event is.
