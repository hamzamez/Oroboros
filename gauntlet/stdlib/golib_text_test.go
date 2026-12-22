package stdlib

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A GO MAP'S TYPE IS READ AS GO SPELLS IT (golib-text-2026-12-22): a hand set over one, `set Trees = host "map[string]*parse.Tree"`, is compared with the
// manifest's `map[string]*Tree`, read inside its package. The faults: another element, another key, and the name of the type in another package, each refused.
func TestAGoMapIsReadAsGoSpellsIt(t *testing.T) {
	for _, c := range []struct{ base, in, want string }{
		{"parse", "map[string]*Tree", "map[string]*parse.Tree"},
		{"parse", "map[string]interface{}", "map[string]any"},
		{"parse", "[]map[string]interface{}", "array map[string]any"},
		{"textproto", "map[string][]string", "map[string][]string"},
		{"unicode", "map[string]*RangeTable", "map[string]*unicode.RangeTable"},
		{"x", "map[string]map[int32][]uint8", "map[string]map[int32][]uint8"},
		{"x", "map[string]http.Header", "map[string]http.Header"},
		// where the key or the element is not read, nothing is
		{"x", "map[string]func(int) bool", "unreadable map[string]func(int) bool"},
		{"x", "map[string]*http.Header", "unreadable map[string]*http.Header"}, // a pointer to another package's type, read nowhere before this either
		{"x", "map[chan int]string", "unreadable map[chan int]string"},
		{"x", "map[string]map[string]<-chan int", "unreadable map[string]map[string]<-chan int"},
	} {
		if got := goToHandIn(c.base, c.in); got != c.want {
			t.Errorf("inside %s, %s is read as %q, want %q", c.base, c.in, got, c.want)
		}
	}
	same := func(s string) string { return s }
	declared := func(ty string) error {
		h := emit.Prim{Form: "parse.F(%s)", Args: []string{ty}, Result: "bool"}
		g := emit.Prim{Form: "parse.F(", Args: []string{goToHandIn("parse", "map[string]*Tree")}, Result: "bool"}
		return agreeOne(core.Word{}, "F", h, g, same, same, nil)
	}
	if err := declared("map[string]*parse.Tree"); err != nil {
		t.Errorf("the host's own map is refused: %v", err)
	}
	for what, ty := range map[string]string{
		"a wrong element":              "map[string]*parse.Node",
		"a wrong key":                  "map[int]*parse.Tree",
		"another package's type":       "map[string]*template.Tree",
		"the element and no pointer":   "map[string]parse.Tree",
		"a table of the map's element": "array *parse.Tree",
	} {
		if err := declared(ty); err == nil || !strings.Contains(err.Error(), "argument 1") {
			t.Errorf("%s, %s, was accepted (%v)", what, ty, err)
		}
	}
}

// GO'S uint IS READ 0..2^64-1, as the survey spells it, in a variadic's results that the manifest alone gives (textproto's Conn.Cmd). The faults: a set that holds what no uint
// is, one past its end or one below 0, and no integer. A set INSIDE the host's is accepted, for a uint as for every integer: agreeOne's rule lets a hand narrow a result
// it read the source for (math/bits' carry in 0..1), so a wrong narrowing is not this check's to find.
func TestAGoUintIsReadAsTheSurveySpellsIt(t *testing.T) {
	if got := goToHandIn("textproto", "uint"); got != "int 0 18446744073709551615" {
		t.Fatalf("uint is read as %q", got)
	}
	same := func(s string) string { return s }
	declared := func(result string) error {
		h := emit.Prim{Form: "p.F(%s)", Args: []string{"string"}, Results: []string{result, "error"}}
		g := emit.Prim{Form: "p.F(", Args: []string{"string"}, Results: []string{goToHand("uint"), "error"}}
		return agreeOne(core.Word{Lo: -1 << 63, Hi: 1<<63 - 1}, "F", h, g, same, same, nil)
	}
	for _, ok := range []string{"int 0 18446744073709551615", "int 0 9223372036854775807"} {
		if err := declared(ok); err != nil {
			t.Errorf("%s is refused: %v", ok, err)
		}
	}
	for _, bad := range []string{"int 0 18446744073709551616", "int -1 18446744073709551615", "string"} {
		if err := declared(bad); err == nil || !strings.Contains(err.Error(), "result 1") {
			t.Errorf("%s was accepted (%v)", bad, err)
		}
	}
}
