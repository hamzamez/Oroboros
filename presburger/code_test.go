package presburger

import (
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// AN ANSWER STORED IS OF THE PROCEDURES' WHOLE TEXT (code.go): each file of the package is of it, and what they import is Go's own library but for two packages that no answer is of. A file left out, edited, would leave the answers of
// the one before it standing.
func TestTheCodeOfAnAnswerIsAllOfIt(t *testing.T) {
	t.Parallel()
	ents, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || n == "plants_gen.go" {
			continue
		}
		seen++
		if _, err := source.ReadFile(n); err != nil {
			t.Errorf("%s is no part of what an answer is keyed by: name it in code.go", n)
		}
		f, err := parser.ParseFile(token.NewFileSet(), n, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range f.Imports {
			p, _ := strconv.Unquote(i.Path.Value)
			if strings.Contains(p, ".") && p != "github.com/hamzamez/oroboros/tally" {
				t.Errorf("%s imports %s, whose code an answer would be of and is not keyed by", n, p)
			}
		}
	}
	if seen < 8 {
		t.Errorf("%d files seen", seen)
	}
}
