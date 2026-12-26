package gen

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A STORAGE TERM THAT ITERATES IS A FUNCTION, DECIDED ONCE (storagecall-2026-12-07): a map's growth and the drop glue of its
// keys are d's identity, placed after the program was decided, so windows' word count calls each, defined once in its
// module, where it had inlined them and decided their loops again in every decision after. THE PLANTED FAULT inlines them
// as before: the module then defines neither.
func TestAStorageTermIsDecidedOnce(t *testing.T) {
	src, err := os.ReadFile("../../examples/native/wordcount-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	ll, err := genWin(t, string(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, fn := range []string{"term.lang.maps_grow", "term.lang.maps_drop"} {
		n := 0
		for _, line := range strings.Split(ll, "\n") {
			if strings.HasPrefix(line, "define internal ") && strings.Contains(line, "@"+fn+"(") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s defined %d times, want once", fn, n)
		}
		if !strings.Contains(ll, "call ") || !strings.Contains(ll, "@"+fn+"(ptr %") {
			t.Errorf("%s not called", fn)
		}
	}
	ir.PlantStorageInlined = true
	defer func() { ir.PlantStorageInlined = false }()
	inl, err := genWin(t, string(src))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(inl, "@term.lang.") {
		t.Errorf("with the storage terms inlined, the module still calls one")
	}
}

// AN ALLOCATION IS A CALL (arms-2026-12-26): a program that makes and gives back four tables calls the allocator's term and the release's, each defined once. THE PLANTED FAULT writes
// each where it is used, as before, and the module is half as long again.
func TestAnAllocationIsACall(t *testing.T) {
	const src = `
export fn f(n ∈ 1..1000, k ∈ 0..999) (0..8000) {
  a = alloc(array { (j * j + k) mod 1000 : j ∈ 0..n-1 })
  b = alloc(array { (a[j] * k) mod 1000 : j ∈ 0..n-1 })
  c = alloc(array { (b[j] + j) mod 70000 : j ∈ 0..n-1 })
  d = alloc(array { (c[j] * 3 + a[j]) mod 1000 : j ∈ 0..n-1 })
  a[k mod n] + b[(k + 1) mod n] + c[(k + 2) mod n] mod 1000 + d[(k + 3) mod n]
}
`
	defines := func(ll, fn string) int {
		return strings.Count(ll, "@"+fn+"(") - strings.Count(ll, "call ptr @"+fn+"(") - strings.Count(ll, "call i1 @"+fn+"(")
	}
	ll, err := genWin(t, src)
	if err != nil {
		t.Fatal(err)
	}
	for _, fn := range []string{"term.lang.allocate_raw", "term.lang.release"} {
		if n, calls := defines(ll, fn), strings.Count(ll, " @"+fn+"(")-1; n != 1 || calls < 2 {
			t.Errorf("%s: defined %d times and called %d", fn, n, calls)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantAllocatorInlined = true
	defer func() { ir.PlantAllocatorInlined = false }()
	inl, err := genWin(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(inl, "@term.lang.") || 2*len(inl) < 3*len(ll) {
		t.Errorf("written where they are used: %d bytes against %d", len(inl), len(ll))
	}
}

var allocatorsOwn = regexp.MustCompile(`(?ms)^define [^\n]*@term\.lang\.(allocate|allocate_raw|release)\(.*?^}`)
var makingsRead = regexp.MustCompile(`call ptr @(HeapAlloc|term\.lang\.allocate|term\.lang\.allocate_raw)\(`)
var releasesRead = regexp.MustCompile(`call \w+ @(HeapFree|term\.lang\.release)\(`)

// makingsIn and releasesIn are the places a windows module makes a table at and gives one back at: a call of the host's, or of the target's term, whose own body is not one.
func makingsIn(ll string) int {
	return len(makingsRead.FindAllString(allocatorsOwn.ReplaceAllString(ll, ""), -1))
}
func releasesIn(ll string) int {
	return len(releasesRead.FindAllString(allocatorsOwn.ReplaceAllString(ll, ""), -1))
}
