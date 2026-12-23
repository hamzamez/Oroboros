package gen

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// WHAT IS NOT BUILT IS A CLAIM, AND IS ASKED (assessment-2026-12-12 §3.4): a list of what is missing was read for a plan, and an item twelve days done came back as
// work to do. Each thing a program can show has its program in gauntlet/notbuilt.txt, with the refusal it meets.

type notBuilt struct{ name, target, what, refused, src string }

func readNotBuilt(text string) (cs []notBuilt, err error) {
	for _, part := range strings.Split("\n"+text, "\n## ")[1:] {
		ls := strings.SplitN(part, "\n", 4)
		if len(ls) < 4 || !strings.HasPrefix(ls[2], "refused: ") {
			return nil, fmt.Errorf("%q: a case is its name and target, what is missing, `refused: \"…\"` and a program", ls[0])
		}
		h := strings.Fields(ls[0])
		want, err := strconv.Unquote(strings.TrimPrefix(ls[2], "refused: "))
		if len(h) != 2 || err != nil || len(want) < 10 {
			return nil, fmt.Errorf("%q: %v", ls[0], err)
		}
		cs = append(cs, notBuilt{h[0], h[1], ls[1], want, ls[3]})
	}
	return cs, nil
}

// stale is why a case is no longer true, "" where it is.
func (c notBuilt) stale(t *testing.T) string {
	_, err := surfaceGen(t, c.target, map[string]string{"p.oro": c.src})
	switch {
	case err == nil:
		return fmt.Sprintf("%s compiles, so it is built: %s Strike it in docs/decisions/not-built.md, and move its program to the thing's own test", c.name, c.what)
	case !strings.Contains(err.Error(), c.refused):
		return fmt.Sprintf("%s is refused for another reason: want %q, got %v", c.name, c.refused, err)
	}
	return ""
}

func TestWhatIsNotBuiltIsNot(t *testing.T) {
	t.Parallel()
	text, err := os.ReadFile("../../gauntlet/notbuilt.txt")
	if err != nil {
		t.Fatal(err)
	}
	cs, err := readNotBuilt(strings.ReplaceAll(string(text), "\r\n", "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) < 25 {
		t.Errorf("%d cases read: the file is not read whole", len(cs))
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if seen[c.name] {
			t.Errorf("%s is there twice", c.name)
		}
		seen[c.name] = true
		if why := c.stale(t); why != "" {
			t.Error(why)
		}
	}
	// the check refuses a false entry, both ways
	for _, c := range []struct {
		notBuilt
		want string
	}{
		{notBuilt{"sum", "go", "Addition.", "is not built yet", "export fn f(n ∈ 0..9) (Int) { n + 1 }\n"}, "compiles, so it is built"},
		{notBuilt{"typo", "go", "Addition.", "is not built yet", "export fn f(n ∈ 0..9) (Int) { m + 1 }\n"}, "refused for another reason"},
	} {
		if why := c.stale(t); !strings.Contains(why, c.want) {
			t.Errorf("a false entry, %s: want %q, got %q", c.name, c.want, why)
		}
	}
}
