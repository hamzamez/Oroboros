# What comes later is a message: the refusal of `tick` shows the loop

*2027-01-02. Decided by hamza the evening before: a function that names itself stays refused, a browser's frame among its reasons.*

```oro
use browser/window
fn tick(t ∈ F64) () { ignore(window.requestAnimationFrame(tick)) }
```
```
tick is recursive: …
  If `browser/window`.requestAnimationFrame is to call it later, what comes later is a message: in a function that says `receive F64`, of the set of what comes,
    here = self
    loop { `browser/window`.requestAnimationFrame(fn(t) { send(here, t) }); receive { t -> { …; again() } } }   (ADR 0270, examples/page/bounce.oro)
```

The sentence is added where the definition's own name stands among the arguments of a module's function, given or called inside a λ. One that calls itself otherwise is told of `loop`, as before.

`examples/page/bounce.oro` is that loop now: a key and a frame are its two messages, main takes them in turn, and the steps that are due are made at each frame. It was a `setInterval` of 16 ms that asked for a frame at each step, with the keys written in a place that three functions of the host's shared.

## Checked

`TestAFrameLoopIsShown`, three shown and one not, and what is shown compiles; `PlantLaterUnsaid` seen. `TestBounceInABrowser` in Chrome: after two seconds the ball and the bat are where the rules, written apart, have them.

## Paid and bought

| | |
|---|---|
| bought | the refusal says what to write |
| compiler | about 50 lines, all of a message |
| code size | the example is 8,769 bytes of JavaScript where it was 4,964: the queue and the scheduler, which a program of processes carries |
| run time | not measured: one frame's work is 60 a second |
