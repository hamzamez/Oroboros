package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// releaseSrc carries a table round a loop, makes a fresh one from it each
// iteration, and joins two tables at an `if`: a birth, a move by `continue`, a
// move by `yield`, two borrows of one table, and deaths on both arms.
const releaseSrc = "export fn f(n ∈ 0..100) (Int) {\n" +
	"    loop k = 0, t = { var a := array { 0 : _ ∈ 0..9 }; a } {\n" +
	"        k >= n -> {\n" +
	"            u = { var c := array { 7 : _ ∈ 0..9 }; c }\n" +
	"            s = if n > 5 { t } else { u }\n" +
	"            len(s)\n" +
	"        }\n" +
	"        else -> {\n" +
	"            x = (if len(t) > 3 { t[2] } else { 0 }) % 7\n" +
	"            again(k + 1, { var b := array { 0 : _ ∈ 0..9 }; b[0] := x; b[1] := (x + len(t)) % 7; b })\n" +
	"        }\n" +
	"    }\n}\n"

// loopMoveSrc moves a table made before the loop into its carried table on one
// iteration: a move inside a loop it is defined outside of, which happens once
// an iteration, so the table is not owned and nothing of it is released.
const loopMoveSrc = "export fn f(n ∈ 0..100) (Int) {\n" +
	"    w = { var o := array { 5 : _ ∈ 0..9 }; o }\n" +
	"    loop k = 0, t = { var a := array { 0 : _ ∈ 0..9 }; a } {\n" +
	"        k >= n -> len(t)\n" +
	"        else -> again(k + 1, if k == 3 { w } else { { var b := array { 0 : _ ∈ 0..9 }; b[0] := len(t) % 7; b } })\n" +
	"    }\n}\n"

// loopEachSrc moves a table made before the loop into the carried table on every iteration, by the loop's continue.
const loopEachSrc = "export fn f(n ∈ 0..100) (Int) {\n" +
	"    w = { var o := array { n : _ ∈ 0..9 }; o }\n" +
	"    loop k = 0, t = { var a := array { n + 1 : _ ∈ 0..9 }; a } {\n" +
	"        k >= n -> len(t) + t[k % 10]\n" +
	"        else -> again(k + 1, w)\n" +
	"    }\n}\n"

// releaseEntry runs the windows pipeline on src and counts the frees printed.
func releaseEntry(t *testing.T, src string) (int, error) {
	t.Helper()
	_, frees, err := releaseCounts(t, src)
	return frees, err
}

// releaseCounts compiles src on windows and counts the allocations
// and the frees printed.
func releaseCounts(t *testing.T, src string) (int, int, error) {
	t.Helper()
	c, err := compiled(t, "windows", src) // IR_P, by the compiler that ships (viagen_test.go)
	if err != nil {
		return 0, 0, err
	}
	f := c.final(t)
	allocs, frees := 0, 0
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			if allocatorCall(&s) == "free" {
				frees++
			}
			// a drop glue called as its term's function (storagecall-2026-12-07) is its frees, as inlined it was
			if s.Op == OCall && (s.Name == termPrefix+"lang.maps-drop" || s.Name == termPrefix+"lang.strs-drop") {
				frees++
			}
			if allocatorCall(&s) == "alloc" {
				allocs++
			}
		}
	})
	return allocs, frees, nil
}

// A TABLE IS RELEASED AT ITS DEATH (ADR 0096): the carried table on the arm
// that makes its successor, the fresh table nothing moves on, and whichever
// of the two the join did not take; W11 accepts each release.
func TestATableIsReleasedAtItsDeath(t *testing.T) {
	loopsAsCode(t) // its loops over constants are the witness's subject, so code (ADR 0250)
	frees, err := releaseEntry(t, releaseSrc)
	if err != nil {
		t.Fatal(err)
	}
	// t's on the loop's continuing arm, and t, u and s on its exit: the join
	// takes one of t and u, and the other dies on that arm of the `if`.
	if frees < 4 {
		t.Errorf("want a release for each death, at least 4, got %d", frees)
	}
	// A MOVE INSIDE A LOOP the table is defined outside of is a leak, never a
	// refusal: w is moved once an iteration, so nothing it reaches is owned.
	if _, err := releaseEntry(t, loopMoveSrc); err != nil {
		t.Errorf("a move inside a loop: %v", err)
	}
}

// THE PLANTED FAULTS, each a way the pass could free storage a reference
// still reaches, and each refused by W11 before anything is printed.
func TestAReleaseW11RefusesIsAFault(t *testing.T) {
	loopsAsCode(t) // its loops over constants are the witness's subject, so code (ADR 0250)
	for _, c := range []struct {
		name  string
		plant *bool
		src   string
	}{
		{"released after its first use", &PlantReleaseFirstUse, releaseSrc},
		{"released where it was moved", &PlantReleaseMoved, releaseSrc},
		{"moved inside a loop it is defined outside", &PlantReleaseInLoop, loopMoveSrc},
		{"a continue read as leaving its loop", &PlantLeavesByContinue, loopEachSrc},
	} {
		*c.plant = true
		// a table given once a round by a loop it is defined outside of is given as a copy now (tablecopy-2026-12-19), and is moved by none
		PlantTablesUncopied = c.plant == &PlantReleaseInLoop
		_, err := releaseEntry(t, c.src)
		*c.plant = false
		PlantTablesUncopied = false
		if err == nil || !strings.Contains(err.Error(), "W11") {
			t.Errorf("%s: want W11's refusal, got %v", c.name, err)
		}
	}
}

// deadBuildSrc is a buffer whose scope's value is an integer, a read of it,
// and nestedBuildSrc the JSON tree's shape: a stack inside the build of a node
// table, its scope's value the node table frozen, the stack frozen into
// nothing. Each allocation has its release.
const deadBuildSrc = "export fn f(n ∈ 0..100) (Int) {\n" +
	"    var stk := array { 0 : _ ∈ 0..31 }\n" +
	"    stk[n % 32] := n\n" +
	"    stk[(n + 1) % 32]\n" +
	"}\n"

const nestedBuildSrc = "export fn f(n ∈ 0..100) (Int) {\n" +
	"    t = {\n" +
	"        var nodes := array { 0 : _ ∈ 0..9 }\n" +
	"        var stk := array { 0 : _ ∈ 0..3 }\n" +
	"        stk[n % 4] := n % 10\n" +
	"        nodes[n % 10] := stk[n % 4]\n" +
	"        nodes\n" +
	"    }\n" +
	"    t[n % 10]\n" +
	"}\n"

// A BUILD'S BUFFER NOT FROZEN OUT DIES AT THE BUILD'S END (gauntlet-2026-11-16):
// the windows JSON tree leaked its stack and its worklist, 18 KiB a call,
// because no table value carried their storage out of their builds. THE
// PLANTED FAULT releases every build's storage, the node table's too, which is
// frozen into the outer build's value and read after: W11 refuses it.
func TestABuildsBufferNotFrozenOutIsReleased(t *testing.T) {
	for _, c := range []struct{ name, src string }{{"an integer scope", deadBuildSrc}, {"a stack inside a node table's build", nestedBuildSrc}} {
		allocs, frees, err := releaseCounts(t, c.src)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if allocs == 0 || frees != allocs {
			t.Errorf("%s: %d allocation(s) and %d release(s), want one release each", c.name, allocs, frees)
		}
	}
	PlantReleaseFrozenBuild = true
	defer func() { PlantReleaseFrozenBuild = false }()
	// the evaluator's buffer is linear, so its storage taken after its freeze is W7's before it is W11's release
	if _, _, err := releaseCounts(t, nestedBuildSrc); err == nil || !strings.Contains(err.Error(), "W11") && !strings.Contains(err.Error(), "W7") {
		t.Errorf("with a frozen build's storage released: %v; want W11's refusal, or W7's", err)
	}
}

// coerceSrc computes a table, makes it a string by ρ⁻¹ (ASCII's, which needs no
// obligation), and uses the string after: the table is the string's storage.
const coerceSrc = "use io\n" +
	"use llvm/str as str\n" +
	"export fn f(n ∈ 0..100) (Int) {\n" +
	"    b = alloc(array { 104 + k % 2 : k ∈ 0..n })\n" +
	"    s = str.text_ascii(b)\n" +
	"    io.print_line(s ++ s)\n" +
	"    n\n" +
	"}\n"

// AN IDENTITY COERCION MOVES ITS TABLE (strings-2026-11-16): llvm/str.text is
// the identity on the representation, so the string is the table's storage
// and the table must not be released while the string lives. THE PLANTED
// FAULT reads the coercion as a borrow in the pass: the table is then released
// under its string, and W11, which reads the coercion as derived (a renaming,
// containment-research), refuses it.
func TestAnIdentityCoercionMovesItsTable(t *testing.T) {
	if _, _, err := releaseCounts(t, coerceSrc); err != nil {
		t.Fatal(err)
	}
	PlantCoercionBorrows = true
	defer func() { PlantCoercionBorrows = false }()
	_, _, err := releaseCounts(t, coerceSrc)
	if err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("the coercion read as a borrow: want W11's refusal, got %v", err)
	}
}

// mapSrc counts a table's values in a map: the map's realization (ADR 0120) stores into its table inside the probe's loop and
// leaves it by `break`, once a call.
const mapSrc = "export fn count(src ∈ Array(0..127)) (0..2^40) where len(src) <= 2^20 {\n" +
	"    n = len(src)\n" +
	"    var m := map(1024)\n" +
	"    loop i = 0 {\n" +
	"        i < 0 || i >= n || len(m) >= 1024 -> ()\n" +
	"        else -> { m[src[i]] := (case m[src[i]] { 'some(k) -> k; 'none -> 0 }) + 1; again(i + 1) }\n" +
	"    }\n" +
	"    len(m)\n" +
	"}\n"

// A MOVE A LOOP LEAVES AFTER IS ONE AN ENTRY OF IT (g4win-2026-12-07): the map's table, stored into inside the probe's loop
// and left by its break, is released at its death, W11 accepting it. THE PLANTED FAULT refuses every move under a loop, as
// before, and nothing is released: the map's whole storage leaked each call.
func TestAMoveTheLoopLeavesIsReleased(t *testing.T) {
	frees, err := releaseEntry(t, mapSrc)
	if err != nil {
		t.Fatal(err)
	}
	if frees == 0 {
		t.Errorf("the map's table: want a release, got none")
	}
	// (the grow term gives the old table back itself, ADR 0215: its frees are no release of the pass's)
	PlantMoveInLoopRefused = true
	old, err := releaseEntry(t, mapSrc)
	PlantMoveInLoopRefused = false
	if err != nil || old >= frees {
		t.Errorf("under the old rule: want fewer frees than %d, got %d, %v", frees, old, err)
	}
}

// wordSrc drops a word made each iteration after comparing it, and wordKeySrc keeps each new word as a map's key, the
// address in the map's cell.
const wordSrc = "export fn count(src ∈ Array(0..127)) (0..2^20) where len(src) <= 2^20 {\n" +
	"    n = len(src)\n" +
	"    loop i = 0, c = 0 {\n" +
	"        i < 0 || i >= n -> c\n" +
	"        src[i] == 32 -> again(i + 1, c)\n" +
	"        else -> {\n" +
	"            e = loop j = i + 1 { j >= n || src[j] == 32 -> j; else -> again(j + 1) }\n" +
	"            w = ascii(src, i, e - i)\n" +
	"            again(e, if w == \"the\" { c + 1 } else { c })\n" +
	"        }\n" +
	"    }\n}\n"

const wordKeySrc = "export fn count(src ∈ Array(0..127)) (0..2^20) where len(src) <= 2^20 {\n" +
	"    n = len(src)\n" +
	"    var m := map(1024)\n" +
	"    loop i = 0 {\n" +
	"        i < 0 || i >= n || len(m) >= 1024 -> ()\n" +
	"        src[i] == 32 -> again(i + 1)\n" +
	"        else -> {\n" +
	"            e = loop j = i + 1 { j >= n || src[j] == 32 -> j; else -> again(j + 1) }\n" +
	"            w = ascii(src, i, e - i)\n" +
	"            m[w] := (case m[w] { 'some(k) -> k; 'none -> 0 }) + 1\n" +
	"            again(e)\n" +
	"        }\n" +
	"    }\n" +
	"    len(m)\n}\n"

// A WORD IS RELEASED AT ITS DEATH (containment-research §5 step 1): `ascii`'s String is a birth, its coercions renamings,
// and it is released through its bytes, W11 accepting it. THE PLANTED FAULTS: a String no table (as before: nothing
// released), an address read as a borrow (a map's key released under the map) and a program function's String read as a
// birth (a returned literal released from static data), the last two refused by W11.
func TestAWordIsReleasedAtItsDeath(t *testing.T) {
	// the word kept a copy made where it is made, its subject (copysink.go would read it through its text, nothing to release)
	PlantWordCopiesKept = true
	defer func() { PlantWordCopiesKept = false }()
	frees, err := releaseEntry(t, wordSrc)
	if err != nil {
		t.Fatal(err)
	}
	if frees == 0 {
		t.Errorf("a word dropped each iteration: want a release, got none")
	}
	PlantStringEscapes = true
	frees, err = releaseEntry(t, wordSrc)
	PlantStringEscapes = false
	if err != nil || frees != 0 {
		t.Errorf("with a String no table: want no release, got %d, %v", frees, err)
	}
	// a map's key: its address in the cell, so it escapes, and the map's table alone is released
	if _, err := releaseEntry(t, wordKeySrc); err != nil {
		t.Errorf("a word kept as a map's key: %v", err)
	}
	PlantAddressBorrows = true
	_, err = releaseEntry(t, wordKeySrc)
	PlantAddressBorrows = false
	if err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("an address read as a borrow: want W11's refusal, got %v", err)
	}
}

// addressSrc takes a word's address and computes with it: the address escapes, stored nowhere.
const addressSrc = "use llvm/str as str\n" +
	"export fn f(src ∈ Array(0..127)) (Int) where len(src) <= 2^20 {\n" +
	"    w = ascii(src, 0, if len(src) > 0 { 1 } else { 0 })\n" +
	"    a = str.address(w)\n" +
	"    if a > 0 { 1 } else { 0 }\n" +
	"}\n"

// AN ESCAPE IS NO OWNER'S: W11 refuses the release of a word whose address escapes, by reading the escape. THE PLANTED
// FAULT, W11 as it was, accepts it.
func TestW11ReadsAnEscape(t *testing.T) {
	if _, err := releaseEntry(t, addressSrc); err != nil {
		t.Fatal(err)
	}
	PlantAddressBorrows = true
	_, err := releaseEntry(t, addressSrc)
	if err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("an escaping address read as a borrow: want W11's refusal, got %v", err)
	}
	PlantW11EscapeUnread = true
	_, err = releaseEntry(t, addressSrc)
	PlantAddressBorrows, PlantW11EscapeUnread = false, false
	if err != nil {
		t.Errorf("W11 reading no escape: want the release accepted, got %v", err)
	}
}

// keysSrc counts words in a map keyed by strings and reads keys(m) after the counting, the map dead before the keys'
// last use. literalKeySrc inserts a literal key, which is static data.
const keysSrc = "export fn count(src ∈ Array(0..127)) (0..2^40) where len(src) <= 2^20 {\n" +
	"    n = len(src)\n" +
	"    var m := map(1024)\n" +
	"    loop i = 0 {\n" +
	"        i < 0 || i >= n || len(m) >= 1024 -> ()\n" +
	"        src[i] == 32 -> again(i + 1)\n" +
	"        else -> {\n" +
	"            e = loop j = i + 1 { j >= n || src[j] == 32 -> j; else -> again(j + 1) }\n" +
	"            w = ascii(src, i, e - i)\n" +
	"            m[w] := (case m[w] { 'some(k) -> k; 'none -> 0 }) + 1\n" +
	"            again(e)\n" +
	"        }\n" +
	"    }\n" +
	"    ks = keys(m)\n" +
	"    loop k = 0, s = 0 { k >= len(ks) -> s; else -> again(k + 1, s + (if ks[k] == \"the\" { 1 } else { 0 })) }\n" +
	"}\n"

const callersKeySrc = "export fn count(src ∈ Array(0..127), k ∈ String) (0..2^40) where len(src) <= 2^20 {\n" +
	"    var m := map(8)\n" +
	"    m[k] := len(src)\n" +
	"    m[ascii(src, 0, if len(src) > 0 { 1 } else { 0 })] := 1\n" +
	"    len(m)\n" +
	"}\n"

// A MAP'S KEYS ARE RELEASED WITH IT (containment-research §5 step 2): a word found in the map dies on the probe's exit
// that found it, a new one is moved into its cell, and the map's drop glue releases its keys; the keys read out are
// borrows the map outlives. THE PLANTED FAULTS that leak each count fewer frees: the address an escape (no key moved),
// no release at the probe's other exits, the slot's span lost (no drop glue), a π registered late (keys(m)'s table
// escaped), a map's growth read as any call answering a table (the map escapes). Those that would free a live key are refused by W11: a drop glue over a caller's key that was given no share, the key read out as
// no one's (the map released before the keys' last use), a release at the probe's exit that moved the word.
func TestAMapsKeysAreReleasedWithIt(t *testing.T) {
	// the word copied where it is made, so that it meets the probe's exits (copysink.go makes the copy only where it is
	// kept, and the rule for a value moved on some exits has no word to read there)
	PlantWordCopiesKept = true
	defer func() { PlantWordCopiesKept = false }()
	frees, err := releaseEntry(t, keysSrc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := releaseEntry(t, callersKeySrc); err != nil {
		t.Fatalf("a caller's key, without the fault: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name  string
		plant *bool
	}{
		{"the key's address an escape", &PlantKeyNotMoved},
		{"no release at the probe's other exits", &PlantLoopExitUnreleased},
		{"the slot's span lost", &PlantKeyStrideLost},
		{"a π registered late", &PlantPiLate},
		{"a map's growth an escape", &PlantGrowEscapes},
	} {
		*c.plant = true
		n, err := releaseEntry(t, keysSrc)
		*c.plant = false
		if err != nil || n >= frees {
			t.Errorf("%s: want fewer frees than %d and no refusal, got %d, %v", c.name, frees, n, err)
		}
	}
	for _, c := range []struct {
		name  string
		plant *bool
		src   string
	}{
		{"a drop glue over a caller's key", &PlantDropAnyMap, callersKeySrc},
		{"a key read out as no one's", &PlantKeyReadUnborrowed, keysSrc},
		{"a release at the exit that moved the word", &PlantLoopExitAnyRelease, keysSrc},
	} {
		*c.plant = true
		PlantNoShareOfKeys = c.src == callersKeySrc
		_, err := releaseEntry(t, c.src)
		*c.plant, PlantNoShareOfKeys = false, false
		if err == nil || !strings.Contains(err.Error(), "W11") {
			t.Errorf("%s: want W11's refusal, got %v", c.name, err)
		}
	}
}

// A CLASS IS NAMED BY ITS LEAST MEMBER (classes): two calls name one class alike, so a mark one makes (a table of Strings
// owning its words) is found by the other (its drop glue), whatever order the edges map is walked in. THE PLANTED FAULT
// roots a class by the order its edges are met, and 5 → 3 is named 5.
func TestAClassIsNamedByItsLeastMember(t *testing.T) {
	c := &relCtx{edges: map[V][]V{5: {3}, 9: {5}, 7: {8}}}
	for _, k := range []struct{ v, want V }{{3, 3}, {5, 3}, {9, 3}, {7, 7}, {8, 7}} {
		if got := c.classes()(k.v); got != k.want {
			t.Errorf("the class of %d: named %d, want %d", k.v, got, k.want)
		}
	}
	PlantClassRootByOrder = true
	got := c.classes()(5)
	PlantClassRootByOrder = false
	if got == 3 {
		t.Error("with a class rooted by order, 5's class should not be named 3, so the witness can fail")
	}
}

// loopsAsCode leaves every closed loop as code for the test (ADR 0250's run off): a witness over constants whose subject is a
// later pass would otherwise see its loop computed while compiling.
func loopsAsCode(t *testing.T) {
	t.Helper()
	ClosedLoopsRun = false
	t.Cleanup(func() { ClosedLoopsRun = true })
}
