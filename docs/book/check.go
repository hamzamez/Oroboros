//go:build ignore

// check re-runs a chapter's examples against the compiler and compares them
// with what the chapter prints.
//
//	go run docs/book/check.go docs/book/01-tour.md      (from the repository's root)
//
// A fenced block is checked when the line before its fence is a directive, an
// HTML comment, which a rendered page does not show:
//
//	<!-- file PATH -->                 the block is the file, byte for byte
//	<!-- part PATH -->                 the block is a run of the file's lines
//	<!-- gen TARGET PATH [-checked] -->  the block is a run of lines of what `gen`
//	                                   printed, or of the file it emitted
//	<!-- oro TARGET PATH -->           the block is a run of lines of what `oro -j`
//	                                   printed: each export reduced, in J
//	<!-- core TARGET PATH -->          the same, as `oro` alone prints it: core terms
//	<!-- ir TARGET PATH -->            the block is a run of lines of the IR's text,
//	                                   what `gen -ir` writes for the backend
//	<!-- intervals TARGET PATH -->     the block is a run of lines of `intervals -v`
//	<!-- build TARGET PATH -->         the block is a run of lines of what `build`
//	                                   printed: a program it refuses to build
//	<!-- run TARGET PATH [-checked] --> the block is what the built program printed
//	<!-- portable PATH -->             the block is a run of lines of `portable`
//
// In a `part`, `gen`, `oro`, `core`, `ir`, `intervals`, `run` or `portable` block a line holding only `…` stands for
// lines left out: the pieces around it must appear in that order. Tabs compare
// as four spaces and trailing blanks are dropped; nothing else is forgiven.
//
// A block with no directive is not checked, and the last line says how many
// were and were not, so an unchecked block is a count and not a silence.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var directive = regexp.MustCompile(`^<!--\s+(file|part|gen|oro|core|ir|intervals|build|run|portable)\s+(.*?)\s*-->$`)

func norm(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(strings.ReplaceAll(l, "\t", "    "), " ")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// pieces splits a block at its elision lines.
func pieces(block string) []string {
	var out []string
	var cur []string
	for _, l := range strings.Split(block, "\n") {
		if strings.TrimSpace(l) == "…" {
			out = append(out, strings.Join(cur, "\n"))
			cur = nil
			continue
		}
		cur = append(cur, l)
	}
	return append(out, strings.Join(cur, "\n"))
}

// within reports whether the block's pieces are runs of whole lines of text,
// in order.
func within(block, text string) bool {
	text = "\n" + text + "\n"
	at := 0
	for _, p := range pieces(block) {
		if strings.Trim(p, "\n") == "" {
			continue
		}
		k := strings.Index(text[at:], "\n"+strings.Trim(p, "\n")+"\n")
		if k < 0 {
			return false
		}
		at += k + len(p) + 1
	}
	return true
}

func run(name string, args ...string) string {
	var buf bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = &buf, &buf
	cmd.Run() // a refusal is an exit code, and its text is what is compared
	return buf.String()
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run docs/book/check.go CHAPTER.md   (from the repository's root)")
		os.Exit(2)
	}
	text, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	tmp, err := os.MkdirTemp("", "book")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	// os.Exit runs no deferred call, so every way out removes the folder itself: a chapter
	// that does not hold left its five tools behind, 53 MB
	exit := func(code int) {
		os.RemoveAll(tmp)
		os.Exit(code)
	}
	// THE TOOLS, taken from ORO_BOOK_TOOLS when the check's book step built them once for every chapter
	// (cmd/check/book.go), or built here, each when a block first needs it: a chapter of quoted files needs
	// none, and building all five for it was most of cmd/check's TestABookBlockIsChecked (130 s, checktrim-2026-12-18)
	tool := map[string]string{}
	prebuilt := os.Getenv("ORO_BOOK_TOOLS")
	toolOf := func(t string) string {
		if p, ok := tool[t]; ok {
			return p
		}
		if prebuilt != "" {
			tool[t] = filepath.Join(prebuilt, t+".exe")
			if _, err := os.Stat(tool[t]); err != nil {
				tool[t] = filepath.Join(prebuilt, t)
			}
			return tool[t]
		}
		tool[t] = filepath.Join(tmp, t+".exe")
		if out := run("go", "build", "-o", tool[t], "./cmd/"+t); out != "" {
			fmt.Fprint(os.Stderr, out)
			exit(2)
		}
		return tool[t]
	}

	lines := strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")
	checked, unchecked, failed := 0, 0, 0
	for i := 0; i < len(lines); i++ {
		// A FENCE MAY BE INDENTED, as in a list item: read with its body's
		// indentation taken off. Read only at the margin, an indented block was
		// neither checked nor counted, a silence the count exists to prevent.
		indent := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
		if !strings.HasPrefix(lines[i][indent:], "```") {
			continue
		}
		open := i
		var body []string
		for i++; i < len(lines) && !strings.HasPrefix(strings.TrimLeft(lines[i], " "), "```"); i++ {
			line := lines[i]
			if len(line)-len(strings.TrimLeft(line, " ")) >= indent {
				line = line[indent:]
			}
			body = append(body, line)
		}
		block := norm(strings.Join(body, "\n"))
		m := []string(nil)
		if open > 0 {
			m = directive.FindStringSubmatch(strings.TrimSpace(lines[open-1]))
		}
		if m == nil {
			unchecked++
			continue
		}
		checked++
		args := strings.Fields(m[2])
		var got string
		ok := false
		switch m[1] {
		case "file", "part":
			src, err := os.ReadFile(args[0])
			got = norm(string(src))
			if err != nil {
				got = err.Error()
			} else if m[1] == "file" {
				ok = block == got
			} else {
				ok = within(block, got)
			}
		case "gen":
			out := filepath.Join(tmp, "out.txt")
			os.Remove(out)
			// The chapter's own command: `-name` is the source's directory,
			// `tour` or `fn`, and it prefixes each emitted function's name.
			a := []string{"-name", filepath.Base(filepath.Dir(args[1]))}
			if len(args) > 2 {
				a = append(a, args[2:]...)
			}
			said := run(toolOf("gen"), append(a, args[1], args[0], out)...)
			said = strings.ReplaceAll(said, filepath.ToSlash(out), "OUT")
			emitted, _ := os.ReadFile(out)
			got = norm(said) + "\n" + norm(string(emitted))
			ok = within(block, got)
		case "oro":
			got = norm(run(toolOf("oro"), "-j", "-target="+args[0], args[1]))
			ok = within(block, got)
		case "core":
			got = norm(run(toolOf("oro"), "-target="+args[0], args[1]))
			ok = within(block, got)
		case "ir":
			// the IR's text, written beside the emitted file by `gen -ir`
			irFile, out := filepath.Join(tmp, "out.ir"), filepath.Join(tmp, "out.txt")
			os.Remove(irFile)
			said := run(toolOf("gen"), "-name", filepath.Base(filepath.Dir(args[1])), "-ir", irFile, args[1], args[0], out)
			text, err := os.ReadFile(irFile)
			if err != nil {
				got = norm(said)
			} else {
				got = norm(string(text))
			}
			ok = within(block, got)
		case "intervals":
			got = norm(run(toolOf("intervals"), "-v", args[1], args[0]))
			ok = within(block, got)
		case "build":
			exe := filepath.Join(tmp, "refused.exe")
			os.Remove(exe)
			got = norm(run(toolOf("build"), "-target="+args[0], "-o", exe, args[1]))
			ok = within(block, got)
		case "run":
			var exe string
			switch args[0] {
			case "go", "windows", "windows32":
				exe = filepath.Join(tmp, "prog.exe")
			case "browser", "js", "node":
				exe = filepath.Join(tmp, "prog.mjs")
			case "java":
				exe = filepath.Join(tmp, "prog-classes") // the build writes a class directory
				os.RemoveAll(exe)
			default:
				fmt.Fprintf(os.Stderr, "line %d: run on %s is not something this checker does\n", open, args[0])
				exit(2)
			}
			os.Remove(exe)
			// What follows the path is `build`'s own flags, `-checked`. A block with
			// an elision is a run of the output's lines, which a trap's trace needs.
			said := run(toolOf("build"), append(append([]string{}, args[2:]...), "-target="+args[0], "-o", exe, args[1])...)
			loose := strings.Contains(block, "…")
			if _, err := os.Stat(exe); err != nil {
				got = norm(said)
			} else if strings.HasSuffix(exe, ".mjs") {
				got = norm(run("node", exe))
				ok = block == got || loose && within(block, got)
			} else if args[0] == "java" {
				got = norm(run("java", "-cp", exe, "Main"))
				ok = block == got || loose && within(block, got)
			} else {
				got = norm(run(exe))
				ok = block == got || loose && within(block, got)
			}
		case "portable":
			got = norm(run(toolOf("portable"), args[0]))
			ok = within(block, got)
		}
		if !ok {
			failed++
			fmt.Printf("%s:%d: <!-- %s %s --> does not hold.\n--- the chapter prints\n%s\n--- the compiler gives\n%s\n\n",
				os.Args[1], open+1, m[1], m[2], block, got)
		}
	}
	fmt.Printf("%s: %d block(s) checked, %d failed; %d block(s) carry no directive and were not checked\n",
		os.Args[1], checked, failed, unchecked)
	if failed > 0 {
		exit(1)
	}
	exit(0)
}
