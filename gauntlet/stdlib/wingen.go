//go:build ignore

// wingen drafts targets/win32 off the Windows SDK's headers (gauntlet/stdlib/win32/README.md).
//
//	go run gauntlet/stdlib/wingen.go -sdk       reads the SDK: the evidence, gauntlet/stdlib/win32, and the declarations from it
//	go run gauntlet/stdlib/wingen.go            the declarations again, from the evidence and what a person wrote
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/gauntlet/stdlib/winhdr"
)

func main() {
	sdk := flag.Bool("sdk", false, "read the SDK's headers again")
	rows := flag.String("rows", "gauntlet/stdlib/win32", "the evidence")
	targets := flag.String("targets", "targets", "the declarations")
	flag.Parse()
	if err := run(*sdk, *rows, *targets); err != nil {
		fmt.Fprintln(os.Stderr, "wingen:", err)
		os.Exit(1)
	}
}

func run(sdk bool, dir, targets string) error {
	if sdk {
		if err := winhdr.WriteEvidence(dir, targets); err != nil {
			return err
		}
	}
	m, files, err := winhdr.DraftOf(dir, targets)
	if err != nil {
		return err
	}
	drafts := map[string]string{}
	for mod, text := range files {
		drafts[strings.TrimSuffix(winhdr.FileOf(mod), ".oro")] = text
	}
	old, _ := filepath.Glob(filepath.Join(targets, "win32", "*.oro"))
	for _, p := range old { // what was drafted for a header that has nothing now
		if mod := strings.TrimSuffix(filepath.Base(p), ".oro"); drafts[mod] == "" && winhdr.OnlyDraft(p) {
			if err := os.Remove(p); err != nil {
				return err
			}
		}
	}
	for mod, text := range files {
		p := filepath.Join(targets, "win32", winhdr.FileOf(mod))
		if err := os.WriteFile(p, []byte(winhdr.Merge(p, text)), 0o644); err != nil {
			return err
		}
	}
	count := map[string]int{}
	n, sets, recs := 0, 0, 0
	for _, fs := range m.Drafted() {
		n += len(fs)
	}
	for _, s := range m.Sets() {
		sets += len(s)
		for _, t := range s {
			if strings.Contains(t, "= record {") {
				recs++
			}
		}
	}
	for _, l := range m.Left() {
		for _, why := range l {
			count[winhdr.Reason(why)]++
		}
	}
	fmt.Printf("%d functions drafted, %d sets, %d of them records; %d held to the 32-bit libraries' byte counts\n", n, sets, recs, m.Checked86)
	for _, c := range m.Unused() {
		fmt.Printf("a claim nothing asked for: %s %s\n", c.Name, c.Says)
	}
	var ks []string
	for k := range count {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		return count[ks[i]] > count[ks[j]] || count[ks[i]] == count[ks[j]] && ks[i] < ks[j]
	})
	for _, k := range ks {
		fmt.Printf("%6d  %s\n", count[k], k)
	}
	return nil
}
