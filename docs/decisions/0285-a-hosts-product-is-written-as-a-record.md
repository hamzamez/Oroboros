# 0285 — A host's product is written as a record

Date: 2026-12-24
Status: Accepted by the algebra, for hamza to read; built on the browser and Go ([dictionaries](../../gauntlet/results/dictionaries-2026-12-24.md)).

## Context

`new Request(url, { method: "POST", keepalive: true })` is how a page asks for something, and 466 sets of the browser are such dictionaries. Go has them as structs of options. The language had for it

```oro
i = RequestInit.new()
RequestInit.set_method(i, "POST")
RequestInit.set_keepalive(i, true)
Request.new_String(url, i)
```

which is three lines and a module for a value that JavaScript writes in place. The language has records.

## Decision

A dictionary D is a product of members, D = Π_{l ∈ R} T_l × Π_{l ∉ R} (1 + T_l), R the members that must be there. A record `record { l : e, … }` whose labels lie between R and all of D's names exactly one element of it: the one that has those members and no other. So

1. **`repr D record`**, in D's companion, says that D is such a product.
2. **Where a D is taken and a record is given, the record is that element.** It is made by D's own declarations, `new` at the members of R and `set_l` for each other, in the order the program would have to write them; nothing of the host is declared a second time, and what each member owes is what its `set_l` says.
3. **A member of several sets has a `set_l` for each**, `set_body_Blob`, `set_body_Ints`: the first whose set the value is in, all of them being one text of the host's.
4. **A refusal names the member**: *"in method of browser.RequestInit: an integer literal is Int, but String is required here"*.

It is so at an argument, of a host's function or of a definition, at `'some` of one, and in an array written there. A record given a name is still a record, and is made a D at each call it is given to: a dictionary is read by the call and not kept, so two made alike are one. An object of Go's that is made once and used in a loop is still made by its own functions.

## Why not

- **A dictionary *is* a record**, `RequestInit = record { method ∈ Option(String), … }`: a record has every label of its set, so each of 14 would be written, or the language would have records with labels that may be missing. The host's value has no component to read back without asking the host.
- **An object literal of the host's, `({ method: …, keepalive: … })`**: the same object in fewer lines of output, and a second way to say each member, 466 declarations with every subset of their members. V8 makes the two alike.
- **Named arguments**, `Request.new(url, method: "POST")`: a second notation for the product the language has.
- **Any record at any host's object that has setters**: an `Element` has `set_id` and is no product; what it is made of is not its members.

## Consequences

- Five of the page programs lose their `Init` modules; what is emitted is the same calls, the members in the order of their labels.
- A program that writes a record opens the modules of the products it names, by the index of the target's parts, and no other.
- Go's structs of options are the same product with another way in, `zero` and a `SetL` that answers what it was given: `slog.NewTextHandler(w, record { Level : level })`. Six are declared so, `slog.HandlerOptions`, `net.Dialer`, `tls.Config`, `os.ProcAttr` and `syscall`'s two.
