# Assessment: Go's packages to the old way's census, and the witnesses (2026-12-10)

The plan in force at the round's start was [assessment-2026-12-09](assessment-2026-12-09.md)'s §5. On 2026-12-10 hamza set a new
one: what part of the language runs in a target file, then "what else is still done the old way? put them on the plan, and
answer the question first", and "at the end of all these steps, and before resuming work in go's modules, we should update
all the declared targets to the new state of the language". This assessment is due by count: 30 commits since d7e00781 (to 27a0b290), the
assessment the 31st.

## 1. What the plans asked for, scored

| plan, item | asked | where it is |
|---|---|---|
| 12-09, 1: further Go packages | a program first, the algebra, the declarations checked | **The round's first half, 22 commits.** image/draw's OVER, color.Palette, crypto/hmac, unicode's categories, image.Paletted, a CRC affine over GF(2), container/ring and list, net/netip's IPv4 half, archive/zip, crypto/ed25519, ecdh, hkdf, des, rc4, pbkdf2, math/big (ADR 0219), mime/quotedprintable, image/gif, net/mail. Coverage 1,744 of 2,296 names in 60 packages → **1,923 of 2,710 in 75** |
| 12-09, 2: the gaps the packages find | each with its program | **Four built**: ⊕'s law and box in a claim (golibdes), a conjunct on a length reaching its arm (golibhkdf), a named `[]T` a table (namedtable), a host set's diagonal the target's and a word widened at a host's `big` (hostdiag). Set down still: `sort.Ints`'s multiset, a narrowed element range at a host's table result, a guard on one read reaching another, `maphash.Hash ⊆ hash.Hash64` |
| 12-09, Q: `-timing` | under the rule hamza decides | **Decided and built** (f7c0c666: judged with the instance store off), **not run**: the machine was in use, and since 12-10 sweeps ran on it. Owed |
| 12-10, 1: the stale made true, the dead path removed | CLAUDE.md's "The language today", core/reduce.go's header, `emit/fact.go` | **Done, then extended** (18a1691e, staledead): the refinement layer's remains deleted; then the planted faults: 69 no test switched on (witnesses), 17 more read by nothing and counted witnessed, and `emit/linear.go`, dead, found by coverage (readers), and each owed fault swept over the compiles that reach its code: 16 given a corpus witness. **Open**: 40 faults owed a witness |
| 12-10, 2–7 | the front end on the trees; a target file as phase 0; the five embedded libraries into the targets; every target restated; ρ and ι as data; the specification in J | not begun |

## 2. What this round established

- **A host package is an algebra before it is a list of functions**, now 75 of them. A CRC is affine over GF(2); a key exchange
  is the commutativity of a ℤ-module; a signature scheme is a relation; HMAC, HKDF and PBKDF2 are compositions of their hash,
  each written from the one below and checked against its RFC vector; `container/ring` is ℤ/n acting on itself.
- **The host's integers are the language's** (ADR 0219, hamza: "our promise is give full access to the host"): a host method
  that writes a value of the language is the function it computes, its receiver fresh.
- **A target file is the language's static level, run as phase 0** (targetlang-research, hamza: "the root cause is the
  restriction of what can be written in a target file"): the phase distinction (Harper, Mitchell and Moggi 1990; Flatt 2002),
  a former a static function from sets. It set the plan in force.
- **What is still done the old way** (oldway-2026-12-10): eight items, A to H, ordered by dependence into the plan.
- **A witness is a relation, and it has a necessary condition.** A compile is a function C_F of the faults switched on; a test
  witnesses f when it passes against C_∅ and fails against C_{f}. The census asks that a test switch each fault on
  (witnesses) and that shipping code read it (readers), since an unread fault leaves C_{f} = C_∅. Each of the four new
  faults' witnesses, two of which failed first, was run before it was trusted.
- **P2 is the condition under which a call's meaning is one function** (readers §P2): a mode is a lens, a call the product of
  its lenses, a lens exactly when the places are disjoint. `both(n, n)` is 11 by reference and 10 or 1 by copies.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py d7e00781 27a0b290`: **25.5 → 25.3 : 1**.
- The compiler shrank 135,627 → 134,730 lines: `emit` −1,137 (the linear fragment, the refinement layer's remains),
  `core` −128, `presburger` −8; `eval` +196, `ir` +180.
- Its tests grew 29,801 → 29,937.
- The language's own programs are unchanged at 5,322 lines; the acceptance programs grew 2,459 → 3,195 and the targets
  11,895 → 12,516, the round's hand declarations.

The ratio fell by deletion and by programs, the first round since 12-06 where the compiler shrank.

### 3.2 Precision and performance

- **Proofs**, once a definition: **5,285 of 5,287** operations and **1,212 of 1,296** loops, unchanged.
- **Compile time**: not judged (§1, Q owed). The plain check noted 1.25× its baseline under the sweeps' load.
- **The gauntlet**: not run; emission byte-identical at every commit.
- **Code size**: unchanged; TinyRetroPad 33,280 bytes.

### 3.3 Soundness: the round's findings

**Wrong answers**: none found.

**Correct programs refused**:
- a loop no exit leaves, followed by code, refused by W3 (witnesses): a statement into ∅ never completes in three forms, a call
  into ∅, a loop with no break, an `OIf` with no yielding arm;
- `==` at a host's set, a pointer's being identity, refused by W5 in the verifier's words; now the target's stated diagonal or
  refused with its reason (hostdiag).

**Proofs lost and restored**: `a && b`'s second conjunct on a length dropped at the join (golibhkdf); ⊕ and | by a constant
leaving [0, 2ⁿ) (golibdes).

**The checks of the checks** (witnesses, readers):
- 69 planted faults no test switched on, most since step 5(e1); the census and its owed list;
- 17 faults no shipping code read, flipped by tests and counted witnessed;
- a JavaScript build in a test helper refused by `node --check` for its extension, every one, so every "the build fails under
  the fault" on JavaScript passed;
- four rules of the evaluator with no fault: P2, P3, a range owed at a call (its two procedures), Δ's unselected slot;
- `emit/linear.go`, the old linear fragment, run by no compile and kept by two tests of it.
- the IR's text did not read back for a string that is not NFC, nor for a claim's sentence quoting one: two encodings of a
  string, one a section of the reader (compileonce: every string through `quote`);
- an accept of a tree that had passed could not run, the memo reusing the emission step it keeps (compileonce:
  `requiredStep`, the rule `-timing` had alone).

**The check's time** (hamza: "it feels like we are back to before the rewrite"): 21½ minutes from scratch, as on 11-28. ADR
0207's gate compiled every program a second time, serially; it is retired, each program compiled once and its proven
functions read from their text, the eval step 11m48s → 4m39s. The wall did not move, the compiler step bounding it at
20m43s: its tests are the next item of the check's time (compileonce §What did not move).

Every rule built this round has a planted fault, read by shipping code and witnessed.

### 3.4 Process failures

1. **A claim to hamza not derived first.** The P2 set-aside said no program here told reference from copies apart;
   `both(n, n)`, the program in front of me, does. Withdrawn the same day when hamza asked for the examples. A claim about what
   a program shows is checked on that program before it is stated.
2. **A generalization built before its premise was checked.** `armLength` re-read every join's length, and 17 tests and 10
   chapters failed W2 and W6; narrowed to a constant other side. The general rule needed the scope the verifier keeps.
3. **Files written into a tree a running check read, twice**, and **a heredoc ate `\n` twice**, both rules in memory and in
   CLAUDE.md. The scratchpad and the Write tool, every time.
4. **A background job read standard input forever**: a search's empty result made `grep` read stdin, the memory's own rule.
   hamza asked after it; checking a job at a fixed cadence was agreed and I could not keep it without a timer, and said so.
5. **Measurements whose method was wrong, three, each caught before it was used**: a coverage build that wrote nothing
   (`-coverpkg` by package names), a `case` condition counted unreached (Go's block begins after the colon), the census's first
   count reading comments (39 for 69).
6. **A time saving estimated and not met.** The gate's retirement was estimated at 15 minutes a run; the run took 21½, the
   compiler step bounding it. Said as an estimate and measured before it was claimed, but the bound was not read first: the
   step that bounds a run is read before a saving elsewhere is estimated.
7. **A sweep's artifacts read as results**: a string switch and a function switch set as booleans, and `PlantNoStaticTables`'
   1,076 changes, the code of a measurement switch.

## 4. What is left

**Item 1's remainder**: 40 owed faults. The sweep (readers §Owed, compileonce) compiled each fault, switched on alone, over
every compile coverage shows reaching its code: 16 changed a compile and have a corpus witness (TestEachFaultChangesItsCorpusWitness,
18 entries); 39 are reached and change no compile, and SrcUnguarded is reached by none. A rule reached that changes nothing
when off is implied by another downstream there, so each is read next by the program its comment names: a witness where the
fault is observable, the rule's deletion where its conclusion is shown implied. Then items 2–7 of the plan in force, then the
Go packages.

**What waits for a program**: settypes step 2; the four gaps set down (§1); D, P2's generalization to aliasing whose puts
commute (readers §P2); TinyRetroPad's template as data; a kept definition returning a table.

**What waits for a quiet machine**: Q, `-timing` with the instance store off.

## 5. The next plan

The plan in force, set 2026-12-10, continues in its order of dependence (CLAUDE.md, README's "Current work"):

1. **Item 1's remainder**: each owed fault given a witness, or its rule deleted where nothing tells it from its absence.
2. The front end on the trees: resolution there, names as positions, lines, the evaluator out of the trees.
3. A target file as the language's static level run as phase 0: the ADR first.
4. The five embedded libraries into the targets as D_T.
5. Every declared target brought to the new state, Go, JavaScript and the JVM stating their realizations.
6. ρ and ι as each target's data.
7. The specification in J.

Q: `-timing` on a quiet machine, with the instance store off; and the check's time, the compiler step's tests read by what
they observe (compileonce).

### Deliberately not next

Go's packages (hamza: after the plan, "before resuming work in go's modules, we should update all the declared targets");
settypes step 2; P2 relaxed (readers §P2: kept, hamza agreeing); the parameters' conversions in templates; Houdini's
variable-grained cone; a target's claims checked by a test; TinyRetroPad's template as data; a kept definition returning a
table; `decimal` of a constant integer; K(ℕ\*)'s memo by plant; `sort.by`'s `ensure`; G3's two passes fused; ARM, Linux and
macOS; concurrency; `float`; formers and the dialog's form D; a set of tables of a fixed length.

## 6. For hamza

1. **P2 kept** (hamza, 2026-12-10: "agree, keep P2"), the algebra's (readers §P2); D, aliasing where the puts commute,
   waits for a program.
2. **Q** needs a quiet machine: say when.
3. **Push**: main passes the full check at its last commit.
4. **The book session** has L70–L72 (ADR 0219, the host's diagonal, the named table). None changes a chapter.
