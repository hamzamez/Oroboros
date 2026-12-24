//go:build ignore

// The answers a program of processes may give: its runs as docs/spec/processes.md §4 has them, one thing at a time and any of those that can happen, N of them; and the one its lowering gives.
//
//	go run experiments/concurrency/turns/orders.go PROGRAM.oro N
//
// Of what it prints, the numbers alone are shown: the interpreter of the IR says no text.
package main

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	path := os.Args[1]
	n, err := strconv.Atoi(os.Args[2])
	must(err)
	src, err := os.ReadFile(path)
	must(err)
	eval.NoSchedule = true
	layers, err := emit.SearchPath(path, "targets")
	must(err)
	libs := []string{filepath.Dir(path), "lib"}
	tg, err := emit.LoadTargetLayers("go", layers, libs)
	must(err)
	forms, err := core.ReadModule(string(src), path, core.ModulePath(path, []string{"lib"}))
	must(err)
	r, err := core.LoadResolved(forms, core.SearchPath(libs), tg)
	must(err)
	_, err = eval.Compile(tg, r, "t", false, nil)
	var u *eval.Unlowered
	if !errors.As(err, &u) {
		must(fmt.Errorf("no program of processes: %v", err))
	}
	fs := map[string]*ir.Func{}
	for _, x := range u.Units {
		fs[x.Def()] = x.Func
	}
	say := func(to *[]string) func(string, []*big.Int) {
		return func(_ string, args []*big.Int) { *to = append(*to, strings.Trim(fmt.Sprint(args), "[]")) }
	}
	runs := map[string]int{}
	for seed := range n {
		var said []string
		w := &ir.Processes{Funcs: fs, Main: "main", Pick: rand.New(rand.NewSource(int64(seed))).Intn, Limit: 200000, Say: say(&said)}
		if err := w.Run(); err != nil {
			said = append(said, err.Error())
		}
		runs[strings.Join(said, "; ")]++
	}
	var keys []string
	for k := range runs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return runs[keys[i]] > runs[keys[j]] })
	fmt.Printf("%d orders, %d answers\n", n, len(keys))
	for i, k := range keys {
		if i == 8 {
			fmt.Println("  …")
			break
		}
		fmt.Printf("  %6d  %s\n", runs[k], k)
	}
	must(u.ToP(tg))
	f, err := ir.Schedule(tg, fs, "main")
	must(err)
	var said []string
	if err := ir.RunOne(f, 1<<24, say(&said)); err != nil {
		said = append(said, err.Error())
	}
	fmt.Println("the lowering's:", strings.Join(said, "; "))
}
