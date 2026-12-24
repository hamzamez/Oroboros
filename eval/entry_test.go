package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// AN ENTRY OF A HOST'S TABLE IS ONE VALUE OF ITS ELEMENT TYPE (claim.go, ADR 0046, 0190 item 4, ADR 0045): a tuple is several
// values and enters no host type, and a scalar enters the host's empty interface and otherwise only a host type that holds
// it. `fmt.Println((n, n))` had printed the pair's components as two arguments, and `io.MultiWriter(7)` had printed
// `[]io.Writer{7}`, which Go refuses. And a list's entries of mixed kinds, a table beside a literal, are one atom each (join.go):
// `fmt.Println(true, strs.Fields(s))` had been refused as a choice of a table and a truth value. PLANTED: PlantEntryAnyValue
// lets the tuple through and PlantHostsOwnUnsaid the integer; PlantMixedEntriesRefused refuses the mixed list again.
func TestAnEntryIsOneValueOfItsHostsType(t *testing.T) {
	dir := t.TempDir()
	gen := func(body string) error {
		path := filepath.Join(dir, "p.oro")
		src := "use go\nuse go/fmt as fmt\nuse go/io as gio\nuse go/strings as strs\n" +
			"export fn f(n ∈ 0..100, s ∈ go.bytestring) (Int) {\n    " + body + "\n    0\n}\n"
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return compileNoting("go", path, false, nil)
	}
	const tuple, writer, mixed = "fmt.Println((n, n))", "gio.MultiWriter(7)", "fmt.Println(true, strs.Fields(s), n)"
	for _, c := range []struct{ body, says string }{
		{tuple, "a tuple is several values"},
		{writer, "an integer literal is Int, but `go/io`.Writer is required here"},
	} {
		if err := gen(c.body); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want it refused saying %q, got %v", c.body, c.says, err)
		}
	}
	if err := gen(mixed); err != nil {
		t.Errorf("%s: a list of one value each is refused: %v", mixed, err)
	}
	for body, plant := range map[string]*bool{tuple: &eval.PlantEntryAnyValue, writer: &eval.PlantHostsOwnUnsaid} {
		*plant = true
		err := gen(body)
		*plant = false
		if err != nil && (strings.Contains(err.Error(), "several values") || strings.Contains(err.Error(), "is required here")) {
			t.Errorf("%s: with any value let into an entry it should pass the rule, so the test can see it: %v", body, err)
		}
	}
	eval.PlantMixedEntriesRefused = true
	defer func() { eval.PlantMixedEntriesRefused = false }()
	if err := gen(mixed); err == nil {
		t.Errorf("%s: with mixed entries refused it should be refused again, so the test can see the rule", mixed)
	}
}
