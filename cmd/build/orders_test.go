package build

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// plain is the handler of examples/os/orders.oro by hand.
type plain struct {
	w             io.Writer
	before, under string
}

func (h *plain) shown(a slog.Attr) string { return " " + h.under + a.Key + "=" + a.Value.String() }

func (h *plain) Enabled(_ context.Context, l slog.Level) bool { return l >= 0 }

func (h *plain) Handle(_ context.Context, r slog.Record) error {
	line := r.Level.String() + " " + r.Message + h.before
	r.Attrs(func(a slog.Attr) bool { line += h.shown(a); return true })
	_, err := io.WriteString(h.w, line+"\n")
	return err
}

func (h *plain) WithAttrs(as []slog.Attr) slog.Handler {
	n := *h
	for _, a := range as {
		n.before += h.shown(a)
	}
	return &n
}

func (h *plain) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	n := *h
	n.under += name + "."
	return &n
}

// A HANDLER OF THE PROGRAM'S OWN, EACH ANSWERING THE NEXT (ADR 0289), writes what Go's logger has the same one by hand write.
func TestAHandlerAnswersHandlers(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "os/orders.oro")
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var in strings.Builder
	for i := 0; i < 300; i++ {
		who := []string{"ann", "bob", "", "zoé", "a=b", "\"q\""}[r.Intn(6)]
		switch r.Intn(4) {
		case 0:
			fmt.Fprintln(&in, who)
		case 1:
			fmt.Fprintln(&in, who, "x"+strconv.Itoa(r.Intn(9)))
		default:
			fmt.Fprintln(&in, who, r.Intn(1<<40)-1<<39)
		}
	}
	var want bytes.Buffer
	log := slog.New(&plain{w: &want})
	s := bufio.NewScanner(strings.NewReader(in.String()))
	for n := 1; s.Scan(); n++ {
		who, count, _ := strings.Cut(s.Text(), " ")
		its := log.With("who", who).WithGroup("order").With("line", n)
		if k, err := strconv.Atoi(count); err == nil {
			its.Info("taken", "count", k)
		} else {
			its.Warn("no count", "given", count)
		}
	}
	c := exec.Command(exe)
	c.Stdin = strings.NewReader(in.String())
	got, err := c.Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want.String() {
		t.Errorf("it writes\n%.600s\nand the one by hand\n%.600s", got, want.String())
	}
}
