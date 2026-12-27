package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hamzamez/oroboros/cmd/build"
	"github.com/hamzamez/oroboros/emit"
)

// `oro run -orders=N`: a program run as it always is and in N orders drawn from the seeds 1 to N (ir/orders.go), and what it answers compared. An answer is what it writes to standard output and the status it ends with.
// Two answers are shown by two runs that anyone may run again, `oro run -order=SEED`. That N orders give one says nothing of the others.

// runLimit is how long a run may take: a program that does not end has no answer to compare.
const runLimit = 10 * time.Second

type answer struct {
	out  string
	code int
	late bool
}

// order is one of the runs: seed 0 is the program as it is without an order.
type order struct {
	seed int
	answer
}

func (o order) name() string {
	if o.seed == 0 {
		return "without -order"
	}
	return "-order=" + strconv.Itoa(o.seed)
}

func tried(f *flags, o build.Options, words []string) error {
	usual := o.Out
	if err := build.Run(o); err != nil {
		return err
	}
	typed := newTape(bytes.NewReader(nil)) // each run reads the same
	if st, err := os.Stdin.Stat(); err == nil && st.Mode()&os.ModeCharDevice == 0 {
		typed = newTape(os.Stdin)
	}
	run := func(out string, seed int) (answer, error) {
		argv := f.argv(out)
		p := exec.Command(argv[0], append(argv[1:], words[1:]...)...)
		var said bytes.Buffer
		p.Stdout = &said
		p.Env = append(os.Environ(), "ORO_ORDER="+strconv.Itoa(seed))
		p.WaitDelay = time.Second
		in, err := p.StdinPipe()
		if err != nil {
			return answer{}, err
		}
		if err := p.Start(); err != nil {
			return answer{}, err
		}
		go typed.play(in) // which waits for what is typed, and nobody for it: a program that has ended took what it wanted
		late := time.AfterFunc(runLimit, func() { p.Process.Kill() })
		err = p.Wait()
		if !late.Stop() {
			return answer{late: true}, nil
		}
		var ended *exec.ExitError
		if err != nil && !errors.As(err, &ended) {
			return answer{}, err
		}
		return answer{out: said.String(), code: p.ProcessState.ExitCode()}, nil
	}
	name := filepath.Base(o.Src)
	first, err := run(usual, 0)
	if err != nil {
		return err
	}
	if first.late {
		return fmt.Errorf("%s had not ended after %v, so it has no answer to compare", name, runLimit)
	}
	o.Out, o.Orders = strings.TrimSuffix(usual, extension(f.target))+"-order"+extension(f.target), &emit.Orders{}
	if err := build.Run(o); err != nil {
		return err
	}
	if s := o.Orders.Said(); s != "" {
		fmt.Printf("%s: %s\n", name, s)
	}
	if !o.Orders.Processes {
		return nil
	}
	met := []order{{0, first}}
	many := []int{1}
	n := 0
	for lates := 0; n < f.orders && lates < 3; {
		n++
		a, err := run(o.Out, n)
		if err != nil {
			return err
		}
		if a.late {
			lates++
		}
		at := 0
		for at < len(met) && met[at].answer != a {
			at++
		}
		if at == len(met) {
			met, many = append(met, order{n, a}), append(many, 0)
		}
		many[at]++
	}
	many[0]--
	if len(met) == 1 {
		fmt.Printf("%s: one answer in %d orders\n", name, n)
		return nil
	}
	fmt.Printf("%s: %d answers in %d orders\n", name, len(met), n)
	for i, m := range met {
		if i == 8 {
			fmt.Println("        …")
			break
		}
		fmt.Printf("  %6d  %s\n", many[i], m.name())
	}
	a, b := met[0], met[1]
	fmt.Println(differ(a, b))
	if c, err := run(o.Out, b.seed); err != nil {
		return err
	} else if c != b.answer {
		fmt.Printf("%s gave another answer when it was run again, so what differs is not the order's alone: the clock, or the outside\n", b.name())
	}
	return &exitError{1}
}

// differ says where two answers do first.
func differ(a, b order) string {
	x, y := strings.SplitAfter(a.out, "\n"), strings.SplitAfter(b.out, "\n")
	i := 0
	for i < len(x) && i < len(y) && x[i] == y[i] {
		i++
	}
	line := func(o order, ls []string) string {
		s := "has ended"
		switch {
		case o.late:
			s = fmt.Sprintf("had not ended after %v", runLimit)
		case i < len(ls) && ls[i] != "":
			if s = strings.TrimRight(ls[i], "\r\n"); len(s) > 200 {
				s = s[:200] + "…"
			}
		case o.code != 0:
			s = fmt.Sprintf("has ended, with status %d", o.code)
		}
		return fmt.Sprintf("  %-16s %s", o.name(), s)
	}
	where := fmt.Sprintf("they differ first in line %d:", i+1)
	if a.out == b.out && !b.late {
		where = "they write the same and end otherwise:"
	}
	return where + "\n" + line(a, x) + "\n" + line(b, y)
}
