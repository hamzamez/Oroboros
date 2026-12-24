# A transport of the program's own, and an object that is everybody's

2026-12-24. Item 5 of the plan, methods the host calls on the program's value (ADR 0284): `http.RoundTripper`, by a program that needs it.

## The program

`examples/net/patient.oro` prints a page and asks again where the server is busy, waiting longer each time. The patience is one function given as the client's transport,

```oro
client = Client.SetTransport(http.NewClient(), record { RoundTrip : fn(req) { patiently(under, req) } })
```

so a redirection's requests have it too, and nothing that uses the client knows. Its declaration needed one line, `repr RoundTripper record { RoundTrip }`; Go may call it from any goroutine, so it holds only the transport beneath it, which is `Shared`.

## What it found: a race, in main

As first written the program took `http.DefaultClient()` and set *its* transport, and compiled. `SetTransport` needs the client to itself, `where self ↦ _` (ADR 0267 item 2), and that was asked only of an object some function had been given. So this compiled, and two requests wrote one place at once:

```oro
http.HandlerOf(fn(w, r) { ignore(Client.SetTimeout(http.DefaultClient(), 5)) })
```

A permission is had from somewhere: `{emp} p = F() {p ↦ v}` gives it, by F's `ensure p ↦ _`, and nothing else does. So a call that needs an object to itself is now refused where the object is a host call's answer that does not say it is new, through a choice and a loop's variable; an answer that is the call's own object, `t.Parse(s)`'s, is as
alone as that object. The refusal names the call it came from: *"…`Client`.SetTimeout needs a value to itself while it runs, and `go/net/http`.DefaultClient answers one that others may have too … Make one of your own"*.

It refused six programs of the corpus, each of a constructor whose declaration had not said its answer is new: `regexp.Compile` and `Copy`, both `template.New`s, `ParseFiles`, `ParseGlob`, `ParseFS` and `Clone`, `Client.new`, `Transport.Clone`, httputil's two proxies, cgi's handler. They say it now. A template's `New` *writes* the template it is asked of
(its table is made then), and says so.

Not asked: an entry point's own parameter, whose caller is Go's.

Tests: `TestAPatientClient`, three cases of `TestACallThatMayOverlapHoldsWhatIsShared`; fault `PlantAnswerTakenForNew`.

## Paid and bought

| | |
|---|---|
| wrong answers | one, a race, of the six types of Go's that are shared and have a method needing them alone |
| refusals | such a method of an object some call answers without saying it is new |
| hosts | `http.RoundTripper` of the program's own; fifteen constructors that say they are |
| compiler | about 60 lines |
| compile time | one more question at the calls that need an object alone, of which most programs have none. Not measured |
