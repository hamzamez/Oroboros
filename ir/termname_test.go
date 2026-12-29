package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
	"github.com/hamzamez/oroboros/presburger"
)

// A LONG TERM IS SAID BY ITS DIGEST IN ANOTHER'S NAME (termName), a short one by itself; the same term by the same name, and another by another.
func TestALongTermIsNamedByItsDigest(t *testing.T) {
	short, long := presburger.Var("q"), presburger.Var("q"+strings.Repeat("(x)", longestName))
	if got := termName(short); got != short.String() {
		t.Errorf("a short term is itself: %q", got)
	}
	a, b := termName(long), termName(long.Add(presburger.Const(1), 1))
	if len(a) > longestName || a != termName(long) || a == b {
		t.Errorf("a long term's name is short, its own, and no other's: %d bytes, %q and %q", len(a), a[:20], b[:20])
	}
	if !planted.Due(t) {
		return
	}
	PlantNamesWrittenOut = true
	got := termName(long)
	PlantNamesWrittenOut = false
	if len(got) <= longestName {
		t.Error("with the fault it is written out, so the test can see it")
	}
}
