# The browser's sound, pictures and devices, and JavaScript's own library

2026-12-24. The standards of sound and film (Web Audio, WebCodecs, media source, recording, streams, sessions, WebVTT, the media elements) and of devices (MIDI, serial, place, orientation, clipboard, screen, speech, encrypted media), said by a person beside what their
interfaces say; then `targets/js/namespaces.oro` and `methods.oro`, read against ECMA-262.

## The programs

Eight pages, `examples/page/`, each with a test in headless Chrome (`cmd/build/page_media_test.go`), with Chrome's fake camera or its refusal alone.

| page | what it does | what the test checks |
|---|---|---|
| tone | a sine rendered apart from time, packed as a WAV file | every sample within 1/5000 of the sine, at two notes; the head's fields |
| transcript | a film's cues as lines, a click goes to one | the lines, the time gone to, a file that is not there |
| mirror | the camera on the page, a photograph | the photograph's size and that it is a picture; a refusal said |
| far | how far a place is | the distance by another formula; a refusal said |
| record | a drawing recorded to a film | the film is read back by a video |
| metronome | beats put ahead on the sound's own clock | the times to 1e-9 |
| codecs | the bytes each codec makes of one drawing | three codecs answer, a fourth is said to be absent |
| player | play, pause, time, the system's own buttons | playing, the session, a file that is none, play refused |

## What was said

| kind | rows | of what |
|---|---|---|
| throws | 22 | a stream with no sound given to a context; a decoder whose film begins with no key frame; a frame of a picture not come; a kind of file this browser has not, and no room for more of a film; a recorder with nothing to record; a session's button the browser has not, a duration not known; a session of encrypted media; a MIDI port pulled out |
| pure | 15 | an AudioBuffer's size, a chunk's four facts, a TimeRanges: none ever changes |
| promises | 7 | the table a call fills is the program's (`inout`): an analyser's bytes, a chunk's, a sound's; the table copied into a channel is given back |
| answers | 2 | an AudioBuffer has at least one channel and one sample |

42 are shown by Chrome and 4 read in a standard (EME's createSession, Web MIDI's send), `gauntlet/stdlib/browser/prose_media.tsv`. Thirteen declarations have a `where`: a channel below how many there are, a table with room for a chunk, an interval that is there. 21 files and three modules begin with what they are, their laws, and what a
wrong program meets that is not declared.

`MediaStreamAudioSourceNode.new` throws too, and has no row: see below.

**JavaScript's library.** `cmd/build/page_script_test.go` runs 28 claims in Chrome against what the standard says, worked out by hand; three false ones put back were each caught. What was false:

- `Set.delete` and `Map.delete` were statements that said they answered a Boolean, and answered the set: `if Set.delete(s, x)` was always true. **A wrong answer.**
- `String.charAt` past the end answered undefined, by `a[b]`, and `at` and `codePointAt` too; `charCodeAt` answers NaN, so it asks that the index be inside.
- `JSON.stringify` was `pure` and a text: it throws for what holds itself, and is undefined for undefined.
- `pure` on what makes a new array: from, of, slice, concat, flat, map, filter, values, entries, fields.
- `Any` where the set is known: lengths, sizes, indexOf, delete, Date.now, `split` and `Object.keys` (tables of texts).

The five programs of the corpus that use these modules are emitted on `js` byte for byte as before. `TestAnObjectIsNamedWithItsState` (cmd/gen) reads `js/Set`: it was not run, five of its programs were compiled by hand and answered as it asks.
**A program that calls `JSON.stringify` must now take its Result apart**: examples/page/notes.oro, another worker's, does.

## What a program meets

**A wrong answer: a table given at `Any` to a call that changes it.** A table of texts a host answered is let through at `Any`, and the compiler goes on believing it:

```oro
ns = Element.getAttributeNames(e)
n = len(ns)
if 0 < n {
    ignore(Array.pop(ns))
    assert len(ns) == n              // proven, and false
    console.log(ns[n - 1])           // proven inside, prints undefined
} else { () }
```

A table of integers, a buffer and a table by a rule are refused there, "a table is a table, but Any is required here"; a graph of texts and a host's table are not (`eval/claim.go`, "a value enters the empty interface as one host value"). A call that is not `pure` and does not say `a' == a` may write what it is given (ADR 0191), so the
table should be handed on by it, as a buffer is. `js/Array` says so in its comment, which mends nothing.

**`==` of a host's double.** `<` of two is refused and `==` is taken, emitting `v === v`: of `Math.sqrt(-1)` it answers false, against the law x = x. No false proof was found from it.

**A `host stmt` said to answer another set than its receiver's**, `(Bool) { host stmt "${a}.delete(${b})" }`, is taken, answers the receiver, and a pure reading written before it in the same expression, `decimal(Set.size(s)) ++ yes(Set.delete(s, 1))`, is emitted after it. No declaration of `js/` has that shape now; it might be refused where it is declared.

**Walls**, each with its refusal:

1. A function that asks to be called again: "frame is recursive … (ADR 0014)". Stops requestAnimationFrame, requestVideoFrameCallback, a chain of setTimeout. The programs use setInterval.
2. What is kept between events is integers, Booleans and texts: "a kept function's state is a record of integers of the word, booleans and strings (ADR 0193), and its leaf `main~slot1` is F64". Stops a recorder made at a click, a stream to be stopped, the pieces of a film, a time in seconds. Of an object the words are others and do not help: "a callback's state is
given a set where it is lent, `s ∈ S inout`, and this one is lent nowhere (ADR 0133)".
3. A host's double is not compared or rounded onto an integer. `js.safe` and `js.word_of` are the way round.

**The draft's own faults**, for the generator:

- A `Float32Array` that a call writes is made anew for it, `getFloatFrequencyData(new Float32Array(${array}))`, so what it writes is lost: AnalyserNode.getFloatFrequencyData and getFloatTimeDomainData, AudioBuffer.copyFromChannel and copyFromChannel3, getFrequencyResponse of BiquadFilterNode and IIRFilterNode. getChannelData is the way round for a buffer; the others are of no use as they are.
- `Promise.then` and `then2` call their functions one after another: `ordered`, in `sets.oro` and to be put in `webidl/page.go`.
- A list's own `[i]` is not declared where it has no name: TextTrackCueList, TextTrackList, SourceBufferList. `js.at(list, i)`.
- The check takes a constructor of anything below EventTarget for EventTarget's own, `X.new` for `EventTarget.new`, so none is compared with its line and none may have a row.
- The check at this commit refuses a call that writes its table and answers nothing: it looks for "" where the line's answer is "prod()" (`browser_test.go`, `writes && d.Result == ""`). With that word mended it passes; without it five declarations here fail it.

## Paid and bought

| | |
|---|---|
| declarations | 87 lines of members, 146 of comments, 46 rows |
| programs | 707 lines of eight, 338 of tests |
| compiler, language | none |
| emitted text | none of the corpus changed; compile time not measured |

## Not done

Nothing of the speech, serial, MIDI, orientation, clipboard and encrypted standards was run past their refusals: they need a device, a person or a server. Their modules' words are the standards', and fewer. JavaScript's library was not widened: `Array.map`, `filter`, `reduce`, `find` and `sort` take a function at `Any` and no program can give one; `Intl`, `RegExp`,
`Promise.all` and a date's parts are not declared.
