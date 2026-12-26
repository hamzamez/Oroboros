package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A PROGRAM IS RUN IN AN ORDER DRAWN, AND IN MANY (ADR 0301 item 4): one seed is one order on every target, two answers are said with the two orders that show them and where they part, and a program with one order is said to have one.
// That each order drawn is one the meaning allows is ir/staged's TestAnOrderDrawnIsOneTheMeaningAllows.
func TestAProgramIsRunInAnotherOrder(t *testing.T) {
	dir := t.TempDir()
	oro := func(prog string, flags ...string) (string, int) {
		t.Helper()
		src := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(src, []byte("use io\n\n"+prog), 0o644); err != nil {
			t.Fatal(err)
		}
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		was, code := os.Stdout, 0
		os.Stdout = w
		read := make(chan string)
		go func() { b, _ := io.ReadAll(r); read <- string(b) }()
		c := find("run")
		err = c.run(c, append(append([]string{"-root=../.."}, flags...), src))
		os.Stdout = was
		w.Close()
		var ended *exitError
		if errors.As(err, &ended) {
			code = ended.code
		} else if err != nil {
			t.Fatalf("%v\n%s", err, prog)
		}
		return strings.ReplaceAll(<-read, "\r\n", "\n"), code
	}
	// two processes that print, and main ends with either's word not said
	const two = `fn p() () { io.print_line("a"); ignore(io.print_line("b")) }
export fn main() { ignore(start(p())); io.print_line("main") }
`
	targets := []string{"go"}
	if _, err := exec.LookPath("node"); err == nil {
		targets = append(targets, "browser")
	}
	said := map[string]string{}
	for _, tg := range targets {
		out, code := oro(two, "-target="+tg, "-orders=40")
		if code != 1 {
			t.Errorf("%s: a program of several answers is to end with 1, and ended with %d", tg, code)
		}
		if said[tg] = out; out != said["go"] {
			t.Errorf("one seed is two orders, for go and for %s:\n%s\n%s", tg, said["go"], out)
		}
	}
	for _, w := range []string{"p.oro: 6 answers in 40 orders\n", "without -order", "they differ first in line 1:\n  without -order   main\n  -order="} {
		if !strings.Contains(said["go"], w) {
			t.Errorf("want %q said, got\n%s", w, said["go"])
		}
	}
	// the seed said shows it
	_, seed, _ := strings.Cut(said["go"], "line 1:\n  without -order   main\n  ")
	seed, _, _ = strings.Cut(seed, " ")
	usual, _ := oro(two)
	first, _ := oro(two, seed)
	again, _ := oro(two, seed)
	if usual != "main\n" || first == usual || first != again {
		t.Errorf("%s: %q, then %q, and %q without it", seed, first, again, usual)
	}
	if out, code := oro(`fn p(to ∈ Address(0..9)) () receive 0..9 { receive { n -> send(to, n) } }
export fn main() () receive 0..9 { x = start(p(self)); send(x, 4); receive { n -> ignore(io.print_int(n)) } }
`, "-orders=10"); out != "p.oro: one answer in 10 orders\n" || code != 0 {
		t.Errorf("a program of one answer: %q, %d", out, code)
	}
	if out, code := oro("export fn main() { io.print_line(\"x\") }\n", "-orders=3"); out != "p.oro: the program starts no process, so it has one order\n" || code != 0 {
		t.Errorf("a program of no process: %q, %d", out, code)
	}
	c := find("run")
	for _, bad := range [][]string{{"-order=-1"}, {"-order=2147483646"}, {"-orders=0"}, {"-orders=3", "-order=1"}} {
		var asked *usageError
		if err := c.run(c, append([]string{"-root=../..", filepath.Join(dir, "p.oro")}, bad...)); !errors.As(err, &asked) {
			t.Errorf("%v: want it refused as a command line, got %v", bad, err)
		}
	}
}
