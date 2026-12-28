package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// whenWrong says what is wrong with gauntlet/check/when.txt's text, a line each: a row is a package, a test of it, when it is asked, and the files it is about, each there; the rows in order, each once.
func whenWrong(root, text string) (wrong []string) {
	tests := map[string]string{} // a package's test files together
	last := ""
	for _, l := range strings.Split(text, "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		say := func(s string) { wrong = append(wrong, l+": "+s) }
		if len(f) < 3 || f[2] != "merge" && len(f) < 4 {
			say("want PACKAGE TEST merge, or own or night and the files it is about")
			continue
		}
		if f[2] != "merge" && f[2] != "own" && f[2] != "night" {
			say("asked neither in each merge, nor for its own files, nor at night")
		}
		if at := f[0] + " " + f[1]; at <= last {
			say("not after " + last)
		} else {
			last = at
		}
		held, read := tests[f[0]]
		if !read {
			files, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(f[0]), "*_test.go"))
			for _, p := range files {
				b, _ := os.ReadFile(p)
				held += "\n" + string(b)
			}
			tests[f[0]] = held
		}
		if !strings.HasPrefix(f[1], "Test") || !strings.Contains(held, "\nfunc "+f[1]+"(") {
			say("no such test")
		}
		for _, p := range f[3:] {
			if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
				say(p + " is not there")
			} else if info.IsDir() != strings.HasSuffix(p, "/") {
				say(p + ": a folder ends in /, and a file does not")
			} else if strings.HasSuffix(p, "_test.go") {
				say(p + ": a test's own file is seen without being named")
			}
		}
	}
	return wrong
}

// EVERY ROW OF when.txt NAMES A TEST THAT IS THERE AND FILES THAT ARE THERE: a file renamed would leave its test asked for by nothing, and a test renamed its row about nothing. The rows are asked, and then
// rows with each fault planted, every one of which is to be seen.
func TestEveryRowOfWhenNamesWhatIsThere(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "gauntlet", "check", "when.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), "\n") < 100 {
		t.Errorf("when.txt has %d lines: it asks nothing", strings.Count(string(b), "\n"))
	}
	for _, w := range whenWrong(root, string(b)) {
		t.Error(w)
	}
	const good = "cmd/check TestEveryRowOfWhenNamesWhatIsThere own cmd/check/main.go ir/\n"
	if w := whenWrong(root, "# a comment\n\n"+good); len(w) != 0 {
		t.Errorf("a true row is refused: %v", w)
	}
	for bad, why := range map[string]string{
		"cmd/check TestEveryRowOfWhenNamesWhatIsNot own ir/": "no such test",
		"ir TestEveryRowOfWhenNamesWhatIsThere own ir/":      "no such test",
		"cmd/check whenWrong own ir/":                        "no such test",
		"cmd/check TestZ own ir/gone.go":                     "ir/gone.go is not there",
		"cmd/check TestZ own ir":                             "a folder ends in /",
		"cmd/check TestZ own cmd/check/when_test.go":         "seen without being named",
		"cmd/check TestZ own":                                "want PACKAGE TEST",
		"cmd/check TestZ night":                              "want PACKAGE TEST",
		"cmd/check TestZ sometimes ir/":                      "asked neither",
		good + good:                                          "not after",
	} {
		if w := strings.Join(whenWrong(root, bad), "\n"); !strings.Contains(w, why) {
			t.Errorf("%q: it says %q, want %q", bad, w, why)
		}
	}
}
