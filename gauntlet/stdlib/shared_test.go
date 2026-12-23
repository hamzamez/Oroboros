package stdlib

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A TYPE SAID TO BE SHARED IS SO BY ITS HOST'S SENTENCE (ADR 0267 item 2). `axiom T ⊆ Shared` is believed where every other axiom is asked of the host's compiler, so its evidence is the
// document's sentence, kept in shared-go.txt and checked both ways; and a type an inclusion makes shared, a TCPConn a Conn, is one of a type that is.
func TestEverySharedTypeIsItsHostsSentence(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "gauntlet", "stdlib", "shared-go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	rows := string(b)
	for _, e := range checkSharedTypes(tg, rows) {
		t.Error(e)
	}
	for what, bad := range map[string]string{
		"a sentence no document says": strings.Replace(rows, "Values of string type are immutable.", "Values of string type are shared.", 1),
		"a row left out":              strings.Replace(rows, "go/log.Logger\t", "# go/log.Logger\t", 1),
		"a type nobody declares":      rows + "go/bytes.Buffer\tA Buffer is a variable-sized buffer of bytes\tbytes.Buffer\n",
	} {
		if len(checkSharedTypes(tg, bad)) == 0 {
			t.Errorf("%s was accepted: the check cannot fail", what)
		}
	}
}

func checkSharedTypes(tg *emit.Target, rows string) (errs []string) {
	said := map[string]bool{}
	for _, line := range strings.Split(rows, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			errs = append(errs, fmt.Sprintf("a row has the set, the sentence and where: %q", line))
			continue
		}
		said[f[0]] = true
		if !tg.IsShared(f[0]) {
			errs = append(errs, fmt.Sprintf("%s has a row, and targets/go does not say that it is shared", f[0]))
		}
		if text, err := goDoc(f[2]); err != nil {
			errs = append(errs, err.Error())
		} else if !strings.Contains(text, f[1]) {
			errs = append(errs, fmt.Sprintf("%s: the sentence %q is not in go doc %s", f[0], f[1], f[2]))
		}
	}
	var types []string
	for ty := range tg.Implements {
		types = append(types, ty)
	}
	sort.Strings(types)
	for _, ty := range types {
		if !tg.IsShared(ty) || said[ty] || !strings.Contains(ty, ".") { // a language's sort, which cmp's sets are said of, is no host's type
			continue
		}
		by := false
		for _, up := range tg.Implements[ty] {
			by = by || said[up]
		}
		if !by {
			errs = append(errs, fmt.Sprintf("%s is declared in `Shared`, and shared-go.txt gives no sentence of its documents", ty))
		}
	}
	return errs
}
