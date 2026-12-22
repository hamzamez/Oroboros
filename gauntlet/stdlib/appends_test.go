package stdlib

import (
	"go/version"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// An append of the host's to a table: `append(x, …)` or a function named Append… given it.
var appends = regexp.MustCompile(`(?:\bappend|\.Append\w*|\.append\w*)\(([^)]*)`)

// appendsToAFrozen is the parameter a declaration has the host append to though it takes it as a value, "" where none.
// AN APPEND MAY WRITE PAST ITS TABLE'S END, in the room the host left there, so two appends to one table are written over each other: Time.AppendText, declared pure over an ordinary table, made two days equal (purewindow-2026-12-22). The buffer is `linear`.
func appendsToAFrozen(p emit.Prim) string {
	m := appends.FindStringSubmatch(p.Form)
	if m == nil {
		return ""
	}
	for i, n := range p.Names {
		if i < len(p.Args) && strings.HasPrefix(p.Args[i], "array ") && strings.HasPrefix(strings.TrimSpace(m[1]), "${"+n+"}") {
			return n
		}
	}
	return ""
}

func TestAnAppendTakesItsBuffer(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for name, p := range tg.Prims.All() {
		if appends.MatchString(p.Form) {
			seen++
		}
		if n := appendsToAFrozen(p); n != "" {
			t.Errorf("%s appends to %s, which it takes as a value: %s. Take it `linear`", name, n, p.Form)
		}
	}
	if seen < 20 {
		t.Errorf("%d declarations append, and strconv alone has ten: the check reads nothing", seen)
	}
	// the fault, as it was, and an append to a table of its own
	was := emit.Prim{Names: []string{"self", "b"}, Args: []string{"go/time.Time", "array int 0 255"}, Form: "${self}.AppendText(${b})"}
	if appendsToAFrozen(was) != "b" {
		t.Error("Time.AppendText as it was is not found: the check cannot fail")
	}
	was.Form = "append([]byte(nil), ${b}...)"
	if n := appendsToAFrozen(was); n != "" {
		t.Errorf("a copy made by an append is no append to %s", n)
	}
}

// THE `go` LINE OF A PROGRAM IS THE GO ITS DECLARATIONS ARE CHECKED AGAINST (emit/goversion.go): a new toolchain measured is a new line.
func TestTheGoLineIsTheDeclarationsGo(t *testing.T) {
	if on := version.Lang(measuredOn["go"][1]); on != emit.DeclaredGo {
		t.Errorf("the declarations are checked against %s, and a program says %s", on, emit.DeclaredGo)
	}
}
