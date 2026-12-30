# What the library's proofs, carried by the compiler, would save

2026-12-30. Measured before proposing, and not built.

A proof is stored on the machine that made it, under the function's text, the target and the compiler's own build (`ir/verdict.go`). So a new `oro` begins from nothing. The library's functions are proven by the check at every merge; their proofs
could come with the compiler. What would it buy?

Eight programs on Go, seconds, one compile at a time: from an empty store; from the store that 480 *other* programs left; from the program's own store. The second is the most that carrying can give. The first two are each the mean of two, the third one run.

| | empty | others' proofs | its own | proofs stored, and held by the others |
|---|---|---|---|---|
| lines/weblog | 4.7 | 2.8 | 1.7 | 90, 31 |
| access/who | 14.4 | 9.2 | 2.8 | 330, 143 |
| num/unitless | 16.6 | 14.4 | 8.3 | 264, 92 |
| json/fleet | 11.9 | 8.1 | 5.5 | 291, 128 |
| graph/freight | 11.5 | 4.8 | 1.5 | 133, 71 |
| text/alarms | 10.6 | 10.8 | 9.0 | 54, 31 |
| types/infer | 9.1 | 8.5 | 4.7 | 69, 17 |
| containers/schedule | 4.6 | 1.2 | 0.9 | 94, 56 |
| all | 83.4 | 59.8 | 34.4 | 1,325, 569 |

- **At most 28%, of a program's first compile after an update**, and nothing of any later one. A machine that has compiled a few programs has most of it already.
- **The larger part is the library proven again at a program's own set.** 756 of the 1,325 are held by nobody else: the program's own functions, and a library's at the program's record. They are 25 of the 49 seconds of proof. What takes those away is a definition decided once
  over every set, item 2 of the plan, and not a list of proofs.
- **34 of the 83 seconds are no proof at all.** With every proof found, the eight still take that: staging and the analyses. It is what a person waits for at each edit.

So the order is: what is left when everything is proven, then a definition once over every set, and the carried list last. If it is built, its key is the text, the target and the settings, without the build's name; the check that proves the library writes it and compares it.

The first series was taken with the store just copied, and gave times above the empty store's; it was thrown away and each program measured in pairs.

## Paid and bought

Nothing is changed. The tools are `warm.sh` and `wh.sh`, not kept.
