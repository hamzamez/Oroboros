package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

func TestOwedBy(t *testing.T) {
	os.Chdir("../..")
	targets := map[string]*emit.Target{}
	fs, _ := filepath.Glob("C:/d/oroboros-tmp/n1/owed/base/*.ir")
	for _, f := range fs {
		n := filepath.Base(f)
		o, _ := os.ReadFile(f)
		w, err := os.ReadFile("C:/d/oroboros-tmp/wt-bits/.check/ir/" + n)
		if err != nil || string(o) == string(w) {
			continue
		}
		count := func(b []byte) (int, map[string]int) {
			p, err := ir.Read(string(b))
			if err != nil {
				return -1, nil
			}
			tgt := p.Target
			_, seen, err := printText(targets, "examples/x.oro", tgt, p)
			if err != nil {
				return -2, nil
			}
			m := map[string]int{}
			for _, x := range seen.Owed {
				m[strings.TrimSpace(x.String())]++
			}
			return len(seen.Owed), m
		}
		a, _ := count(o)
		c, _ := count(w)
		if a != c {
			fmt.Println("OWED", n, a, c)
		}
	}
}
