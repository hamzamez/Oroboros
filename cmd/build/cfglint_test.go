package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/scanner"
	"unicode"
)

// examples/text/cfglint.oro SAYS WHAT GO'S SCANNER DOES WITH THE SAME TWO FUNCTIONS (targets/go/text/scanner.oro, golib-hosted-2026-12-23): the characters of a name and the
// report of an error are the program's, kept by the scanner. The automaton over the tokens is written again here.
func TestCfglintIsGosScannerWithTheSameFunctions(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/cfglint.oro")
	dir := t.TempDir()
	texts := map[string]string{
		"good.cfg":  "listen-port = 8080;\nlog.level = \"debug\"; // dots\n/* and */ é1 = other.name;\n",
		"bad.cfg":   "bad = \"no end\n;\n9lives = 1;\nx = = 2; y = 0x; q = 'c; z = 1.5\n",
		"cut.cfg":   "a = 1; /* never ends",
		"empty.cfg": "",
	}
	wants := []string{"a name", "=", "a value", ";"}
	for name, text := range texts {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		var want strings.Builder
		var s scanner.Scanner
		s.Init(strings.NewReader(text))
		s.Filename = file
		s.IsIdentRune = func(ch rune, i int) bool {
			return unicode.IsLetter(ch) || ch == '_' || i > 0 && (unicode.IsDigit(ch) || ch == '-' || ch == '.')
		}
		s.Error = func(s *scanner.Scanner, msg string) { fmt.Fprintf(&want, "%s: %s\n", s.Pos(), msg) }
		state := 0
		for tok := s.Scan(); tok != scanner.EOF; tok = s.Scan() {
			fits := false
			switch state {
			case 0:
				fits = tok == scanner.Ident
			case 1:
				fits = tok == '='
			case 2:
				fits = tok == scanner.Ident || tok == scanner.Int || tok == scanner.Float || tok == scanner.String || tok == scanner.RawString
			case 3:
				fits = tok == ';'
			}
			switch {
			case fits:
				state = (state + 1) % 4
				continue
			case state != 4:
				fmt.Fprintf(&want, "%s: %s where %s was to be\n", s.Position, s.TokenText(), wants[state])
			}
			state = 4
			if tok == ';' {
				state = 0
			}
		}
		if state != 0 && state != 4 {
			fmt.Fprintf(&want, "%s: the file ends where %s was to be\n", s.Pos(), wants[state])
		}
		status := 0
		if want.Len() > 0 {
			status = 1
		}
		if out, errs, got := ranFor(t, exe, "", file); out != want.String() || errs != "" || got != status {
			t.Errorf("%s: status %d, %q\n%s\nwant %d\n%s", name, got, errs, out, status, want.String())
		}
	}
	if out, errs, status := ranFor(t, exe, "", filepath.Join(dir, "none.cfg")); out != "" || !strings.HasPrefix(errs, "cfglint: open ") || status != 2 {
		t.Errorf("no such file: status %d, %q and %q", status, out, errs)
	}
}
