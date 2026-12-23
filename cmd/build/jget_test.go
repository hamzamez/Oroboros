package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// jget (examples/json/jget.oro) CHOOSES WHERE THE STEPS ARE THE PATH'S: random documents of a fresh seed, keys repeated and steps of every kind among them, against the same choice made on a tree built here; each value the file's own text, so a number of forty digits and an
// escape stay as they are. A text that is no JSON is said, after what came before it, and -r writes a string's text.
func TestJgetChoosesByItsPath(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "jget.exe")
	if err := run("../../targets", "../../examples/json/jget.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(args ...string) (string, string, int) {
		c := program(exe, args...)
		c.Dir = dir
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	type node struct {
		text string // a scalar's, in the file's own letters
		keys []string
		kids []*node
		open byte // '{', '[' or 0
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	names := []string{"a", "b", "0", "1", "*", "é", "a b", ""}
	var make func(d int) *node
	make = func(d int) *node {
		k := r.Intn(9)
		if d == 0 {
			k = r.Intn(6)
		}
		switch k {
		case 0:
			return &node{text: "null"}
		case 1:
			return &node{text: []string{"true", "false"}[r.Intn(2)]}
		case 2:
			return &node{text: []string{"0", "-1.50", "1e3", strings.Repeat("7", 40)}[r.Intn(4)]}
		case 3, 4, 5:
			return &node{text: []string{`"x"`, `"\u00e9\n"`, `"a:,{[]}"`, `""`}[r.Intn(4)]}
		}
		n := &node{open: []byte{'{', '[', '{'}[k-6]}
		for i := r.Intn(5); i > 0; i-- {
			n.keys = append(n.keys, names[r.Intn(len(names))])
			n.kids = append(n.kids, make(d-1))
		}
		return n
	}
	space := func() string { return []string{"", " ", "\n\t", "  \r\n"}[r.Intn(4)] }
	var show func(n *node, loose bool) string
	show = func(n *node, loose bool) string {
		sp := func() string {
			if loose {
				return space()
			}
			return ""
		}
		if n.open == 0 {
			return n.text
		}
		var b strings.Builder
		b.WriteByte(n.open)
		for i, k := range n.kids {
			if i > 0 {
				b.WriteString(sp() + ",")
			}
			b.WriteString(sp())
			if n.open == '{' {
				q, _ := json.Marshal(n.keys[i])
				b.WriteString(string(q) + sp() + ":" + sp())
			}
			b.WriteString(show(k, loose))
		}
		b.WriteString(sp() + string(n.open+2))
		return b.String()
	}
	var choose func(n *node, steps []string, out *[]string)
	choose = func(n *node, steps []string, out *[]string) {
		if len(steps) == 0 {
			*out = append(*out, show(n, false))
			return
		}
		for i, k := range n.kids {
			name := strconv.Itoa(i)
			if n.open == '{' {
				name = n.keys[i]
			}
			if steps[0] == "*" || steps[0] == name {
				choose(k, steps[1:], out)
			}
		}
	}
	found := 0
	for k := 0; k < 60; k++ {
		doc := make(4)
		if err := os.WriteFile(filepath.Join(dir, "d.json"), []byte(space()+show(doc, true)+space()), 0o644); err != nil {
			t.Fatal(err)
		}
		var steps, want []string
		for i := r.Intn(4); i > 0; i-- {
			steps = append(steps, append(names, "*", "*", "2")[r.Intn(len(names)+3)])
		}
		choose(doc, steps, &want)
		code := 1
		if len(want) > 0 {
			code, found = 0, found+1
		}
		got, said, c := ask(append([]string{"d.json"}, steps...)...)
		if text := strings.Join(append(want, ""), "\n"); got != text || said != "" || c != code {
			t.Fatalf("seed %d, %q of %s:\n%s\nwant\n%s\n%d %s", seed, steps, show(doc, false), got, text, c, said)
		}
	}
	if found == 0 {
		t.Error("no path led anywhere: the test sees nothing")
	}
	if err := os.WriteFile(filepath.Join(dir, "s.json"), []byte(`{"a":["\u00e9 \"q\"", 2], "b":[1,`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := ask("-r", "s.json", "a", "*"); got != "é \"q\"\n2\n" {
		t.Errorf("-r: %q", got)
	}
	if got, said, code := ask("s.json", "b", "0"); got != "1\n" || code != 2 || !strings.HasPrefix(said, "jget: s.json: ") {
		t.Errorf("a text that ends too soon: %q %q %d", got, said, code)
	}
	var deep []string
	for i := 0; i < 65; i++ {
		deep = append(deep, fmt.Sprint(i))
	}
	for _, args := range [][]string{{}, {"-r"}, {"none.json", "a"}, append([]string{"s.json"}, deep...)} {
		if got, said, code := ask(args...); got != "" || said == "" || code != 2 {
			t.Errorf("%.40q: %q %q %d, want status 2 and a word of why", args, got, said, code)
		}
	}
}
