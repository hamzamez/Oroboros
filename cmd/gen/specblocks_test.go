package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"oroboros/core"
)

// THE SPECIFICATION IS IN THE LANGUAGE IT SPECIFIES (plan item 7, specj-2026-12-12). A block of docs/spec marked `oro` is J, read by
// the compiler's reader as what it is, a file, a target's file, or a block's items; one with an entry point and nothing elided is
// compiled for Go. A file may hold a block of the notation J replaced only where it is a RECORD, whose text is what was run, or
// where it is still to be moved, a list that may only shrink; ir.md's are core terms, the IR's own text (ADR 0038).
var (
	// specRecords say **Record** in their status: the document of a layer since deleted, an experiment, or research since decided.
	specRecords = []string{"arithmetic", "bitwise", "booleans", "build", "construction", "core-0", "data-model", "loops", "match", "pcf", "postconditions", "q5-do-we-need-rules",
		"q5b-filter", "q5c-representation-choice", "refinements", "target-native", "types", "values", "windows-target"}
	// specToMove are live and still show the old notation.
	specToMove = []string{"abstract", "callbacks", "data", "def", "effects", "errors", "integers", "local",
		"modules", "tables", "target-files", "target-system", "theories", "typevalues"}
	specCore = []string{"ir"}
)

// specBlock is a fenced block: its file, its line, its tag and its text.
type specBlock struct {
	file string
	line int
	tag  string
	text string
}

func specBlocks(t *testing.T, path string) (status string, out []specBlock) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cur *specBlock
	for i, l := range strings.Split(string(b), "\n") {
		if cur == nil && strings.HasPrefix(l, "```") {
			cur = &specBlock{file: filepath.Base(path), line: i + 1, tag: strings.TrimPrefix(l, "```")}
			continue
		}
		if cur != nil && strings.HasPrefix(l, "```") {
			out = append(out, *cur)
			cur = nil
			continue
		}
		if cur != nil {
			cur.text += l + "\n"
		}
	}
	return string(b), out
}

// readsAsJ reads a block as a file, as a target's file, or as the items of a block, and answers why it is none of them. `{ … }` is
// any block, and is read as one; a line holding any other `…` is left out, what it leaves out not being written.
func readsAsJ(text string) error {
	var kept []string
	for _, l := range strings.Split(text, "\n") {
		// a module's body holds declarations, any other block ends in a value
		if strings.HasPrefix(strings.TrimSpace(l), "module ") {
			l = strings.ReplaceAll(l, "{ … }", "{ }")
		}
		l = strings.ReplaceAll(l, "{ … }", "{ 0 }")
		if !strings.Contains(l, "…") {
			kept = append(kept, l)
		}
	}
	text = strings.Join(kept, "\n")
	_, file := core.ReadEntry(text, "spec.oro")
	if file == nil {
		return nil
	}
	_, target := core.ReadTargetSource(text, "spec.oro", "go")
	if target == nil {
		return nil
	}
	_, items := core.ReadEntry("fn spec() {\n"+text+"\n0\n}\n", "spec.oro")
	if items == nil {
		return nil
	}
	return fmt.Errorf("as a file: %v; as a target's: %v; as a block's items: %v", file, target, items)
}

func TestTheSpecificationsBlocksAreJ(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "docs", "spec", "*.md"))
	if err != nil || len(files) < 40 {
		t.Fatalf("docs/spec: %d files, %v", len(files), err)
	}
	class := map[string]string{}
	for c, names := range map[string][]string{"record": specRecords, "to move": specToMove, "core": specCore} {
		for _, n := range names {
			if class[n] != "" {
				t.Errorf("%s.md is listed twice", n)
			}
			class[n] = c
		}
	}
	read, compiled := 0, 0
	seen := map[string]bool{}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".md")
		seen[name] = true
		text, blocks := specBlocks(t, f)
		lisp := 0
		for _, b := range blocks {
			if b.tag == "lisp" {
				lisp++
			}
			if b.tag != "oro" {
				continue
			}
			if err := readsAsJ(b.text); err != nil {
				t.Errorf("docs/spec/%s:%d: %v", b.file, b.line, err)
				continue
			}
			read++
			if strings.Contains(b.text, "export fn") && !strings.Contains(b.text, "…") {
				if _, err := surfaceGen(t, "go", map[string]string{"p.oro": b.text}); err != nil {
					t.Errorf("docs/spec/%s:%d compiles for Go in the specification, and is refused: %v", b.file, b.line, err)
				}
				compiled++
			}
		}
		switch c := class[name]; {
		case lisp > 0 && c == "":
			t.Errorf("%s.md has %d block(s) in the notation J replaced, and is no record", name, lisp)
		case lisp == 0 && (c == "to move" || c == "core"):
			t.Errorf("%s.md has no block left in the old notation: take it off the list", name)
		case c == "record" && !strings.Contains(text[:min(len(text), 900)], "**Record"):
			t.Errorf("%s.md is listed a record, and its status does not say **Record", name)
		}
	}
	for n := range class {
		if !seen[n] {
			t.Errorf("docs/spec/%s.md is listed and does not exist", n)
		}
	}
	if compiled < 4 {
		t.Errorf("%d blocks compiled: the test says nothing", compiled)
	}
	sort.Strings(specToMove)
	t.Logf("%d blocks read in J, %d of them compiled; %d files to move: %s", read, compiled, len(specToMove), strings.Join(specToMove, ", "))
	// the check can fail: the notation J replaced, and a program refused
	if readsAsJ("(let x e b)\n(def f (fn (x) x))\n") == nil {
		t.Error("the old notation reads as J: the check cannot fail")
	}
}
