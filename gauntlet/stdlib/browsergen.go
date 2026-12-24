//go:build ignore

// browsergen writes the first draft of the browser's declarations off the web's standards, and the evidence they are checked against. A draft claims the least: what a call takes and answers, that it is an
// effect, that a function given to it is kept and called in no order. What the prose alone says, that a call throws, is pure, calls a function before it answers, is written by whoever reads it, by hand.
//
//	go run gauntlet/stdlib/browsergen.go -data DIR -out DIR        every file, into a folder of its own, to be compared with what is written
//	go run gauntlet/stdlib/browsergen.go -data DIR -rows DIR       the evidence, gauntlet/stdlib/browser/
//
// DIR of -data holds webref-idl-3.88.0 and types-web-0.0.367, two archives of the npm registry (gauntlet/stdlib/browser/README.md).
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/gauntlet/stdlib/webidl"
)

func main() {
	data := flag.String("data", "../oroboros-data", "the folder of the two archives")
	out := flag.String("out", "", "write the declarations into this folder")
	rows := flag.String("rows", "", "write the evidence into this folder")
	flag.Parse()
	var pg webidl.Page
	fs, _ := filepath.Glob(filepath.Join(*data, "webref-idl-3.88.0", "package", "*.idl"))
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			log.Fatal(err)
		}
		if err := pg.Read(strings.TrimSuffix(filepath.Base(f), ".idl"), string(b)); err != nil {
			log.Fatal(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(*data, "types-web-0.0.367", "package", "index.d.ts"))
	if err != nil {
		log.Fatal(err)
	}
	pg.TS = webidl.ReadTS(string(b))
	files, evidence, walls, names, members := pg.Draft()
	fmt.Printf("%d names, %d members, %d files; walls:\n", names, members, len(files))
	var ws []string
	for w := range walls {
		ws = append(ws, w)
	}
	sort.Slice(ws, func(i, j int) bool { return walls[ws[i]] > walls[ws[j]] })
	for _, w := range ws {
		fmt.Printf("  %d %s\n", walls[w], w)
	}
	for n, why := range pg.Disagree {
		fmt.Println("?", n+": "+why)
	}
	write := func(dir, end string, files map[string]string) {
		if dir == "" {
			return
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
		for f, s := range files {
			if err := os.WriteFile(filepath.Join(dir, f+end), []byte(s), 0o644); err != nil {
				log.Fatal(err)
			}
		}
	}
	write(*out, ".oro", files)
	write(*rows, ".tsv", evidence)
}
