// Command pubmark is the migration to ADR 0078's rule for target modules (set-aside-2026-12-07 item 1): it writes `pub`
// before every declaration a program may name in every target file and fragment, where the target's parser finds one
// (core.TargetItemStarts), so that after it every name a program names today is in its module's interface. A
// declaration meant to be the target's own is then unmarked by hand.
//
//	go run ./cmd/pubmark [-n] [ROOT]
//
// -n lists what it would mark and writes nothing.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hamzamez/Oroboros/core"
)

func main() {
	dry := flag.Bool("n", false, "list what would be marked, and write nothing")
	flag.Parse()
	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}
	var files []string
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".check", "node_modules", "experiments":
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".oro") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	total, nfiles := 0, 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		src := string(b)
		rel := filepath.ToSlash(f)
		target := ""
		switch {
		case strings.HasPrefix(rel, "targets/"):
			target = strings.SplitN(strings.TrimPrefix(rel, "targets/"), "/", 2)[0]
		case core.IsFragment(src):
		default:
			continue
		}
		dir := filepath.Dir(f)
		starts, err := core.TargetItemStarts(src, target, dir, core.Root(dir))
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", rel, err)
			os.Exit(1)
		}
		if len(starts) == 0 {
			continue
		}
		total += len(starts)
		nfiles++
		if *dry {
			fmt.Printf("%s: %d\n", rel, len(starts))
			continue
		}
		sort.Sort(sort.Reverse(sort.IntSlice(starts)))
		for _, at := range starts {
			src = src[:at] + "pub " + src[at:]
		}
		if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Printf("%d declarations in %d files\n", total, nfiles)
}
