package ir

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A NAME THE IR'S PASSES CALL BY IS HIDDEN FROM THE PROGRAM (ADR 0161). A pass that
// writes or reads an OCall by a new name, with the name left out of
// core.CompilerOps, would let a program's kept definition of that spelling be read
// as the operator. The scan fails if the pattern stops matching.
func TestTheCompilersCallsAreListed(t *testing.T) {
	t.Parallel()
	written := regexp.MustCompile(`Op: OCall, Name: "([^"]+)"`)
	line := regexp.MustCompile(`Op [!=]= OCall.*`)
	read := regexp.MustCompile(`Name [!=]= "([^"]+)"`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	check := func(f, n string) {
		seen++
		if strings.HasPrefix(n, "#") || strings.Contains(n, ".") || core.LanguageSignature[n] || core.CompilerOps[n] {
			return
		}
		t.Errorf("%s calls %q, which is not in core.CompilerOps: a program could define it", f, n)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range written.FindAllStringSubmatch(string(b), -1) {
			check(f, m[1])
		}
		for _, l := range line.FindAllString(string(b), -1) {
			for _, m := range read.FindAllStringSubmatch(l, -1) {
				check(f, m[1])
			}
		}
		if f == "words.go" { // the rows' signatures and conversions (intRows, rowConv), named by no literal at their use
			for _, row := range intRows {
				for _, table := range []map[Op]string{row.ops, row.bits} {
					for _, n := range table {
						check(f, n)
					}
				}
			}
			for _, n := range rowConv {
				check(f, n)
			}
		}
	}
	if seen < 20 {
		t.Errorf("only %d calls found: the scan no longer reads the passes", seen)
	}
}
