package main

import (
	"bytes"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A TEST QUOTES WHAT THE COMPILER SAYS. Where a branch changes a sentence, the test that quotes the old one fails an hour into the check, each time: of the first runs of two batches, nearly every failure
// was such a quote (assessment-2026-12-24b §4, assessment-2026-12-25 §4). It can be read off the text before anything is compiled: a string of a test's that a string of the program's held at main and none
// holds now. A quote that spans a hole of the sentence, `%s`, is not found, nor one of a number.
//
// A test that asks that the old sentence is gone says so on its line, `// gone`.

// verbs are the holes of a format, at which a sentence is cut; and `|`, which parts a test's alternatives.
var verbs = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z]|\||\x00`)

// words are two of them, one after the other: what a sentence has and a set or a call written out, `(String, String)`, has not.
var words = regexp.MustCompile(`\pL \pL`)

// shortest is the length from which a piece of text is a sentence's and not a word that stands in many.
const shortest = 16

type quote struct {
	text string
	line int
	gone bool // its line says it asks for a text that is gone
}

// quotesOf are the pieces of src's strings, each long enough and with two words of a sentence.
func quotesOf(src []byte) []quote {
	var out []quote
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	lines := bytes.Split(src, []byte("\n"))
	var s scanner.Scanner
	s.Init(file, src, func(token.Position, string) {}, 0)
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}
		if tok != token.STRING {
			continue
		}
		text, err := strconv.Unquote(lit)
		if err != nil {
			continue
		}
		at := file.Line(pos)
		for _, p := range verbs.Split(strings.ReplaceAll(text, "%%", "%"), -1) {
			if p = strings.TrimSpace(p); len(p) >= shortest && words.MatchString(p) {
				out = append(out, quote{p, at, strings.Contains(string(lines[at-1]), "// gone")})
			}
		}
	}
}

// staleQuotes are the pieces of the tests' strings that the program's strings held in old and hold nowhere in now, each as FILE:LINE and the piece.
func staleQuotes(old, now, tests map[string][]byte) []string {
	const apart = "\n\x00\n"
	stands := map[string]bool{}
	var is, was strings.Builder // what is held now, and what was held and is no piece of it: a few sentences, so that most of the tests' are asked of those alone
	for _, src := range now {
		for _, q := range quotesOf(src) {
			if !stands[q.text] {
				stands[q.text] = true
				is.WriteString(q.text + apart)
			}
		}
	}
	for _, src := range old {
		for _, q := range quotesOf(src) {
			if !stands[q.text] {
				was.WriteString(q.text + apart)
			}
		}
	}
	var out []string
	for path, src := range tests {
		for _, q := range quotesOf(src) {
			if !q.gone && strings.Contains(was.String(), q.text) && !strings.Contains(is.String(), q.text) {
				out = append(out, fmt.Sprintf("%s:%d: %q", path, q.line, q.text))
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// goneQuotes is staleQuotes of root's tree against main's: what the branch took away of the files it changed. On main itself, and where there is no main, it is nothing.
func goneQuotes(root string) ([]string, error) {
	git := func(args ...string) (string, error) {
		out, err := exec.Command("git", append([]string{"-C", root, "-c", "core.quotepath=off"}, args...)...).Output()
		return string(out), err
	}
	base, err := git("merge-base", "HEAD", "main")
	if err != nil {
		return nil, nil
	}
	base = strings.TrimSpace(base)
	changed, err := git("diff", "--name-only", base, "--", "*.go")
	if err != nil {
		return nil, err
	}
	var asked []string
	for _, p := range strings.Fields(changed) {
		if !strings.HasSuffix(p, "_test.go") {
			asked = append(asked, p)
		}
	}
	old, err := filesAt(root, base, asked)
	if err != nil {
		return nil, err
	}
	if len(old) == 0 {
		return nil, nil
	}
	list, err := git("ls-files", "*.go")
	if err != nil {
		return nil, err
	}
	now, tests := map[string][]byte{}, map[string][]byte{}
	for _, p := range strings.Fields(list) {
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			continue // deleted in the working tree
		}
		if strings.HasSuffix(p, "_test.go") {
			tests[p] = src
		} else {
			now[p] = src
		}
	}
	return staleQuotes(old, now, tests), nil
}

// filesAt are the files of paths as commit has them, those it has, asked of one process.
func filesAt(root, commit string, paths []string) (map[string][]byte, error) {
	out := map[string][]byte{}
	if len(paths) == 0 {
		return out, nil
	}
	cmd := exec.Command("git", "-C", root, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(commit + ":" + strings.Join(paths, "\n"+commit+":") + "\n")
	b, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	for _, p := range paths { // each `OID blob SIZE`, the bytes and a line's end, or `NAME missing`
		head, rest, _ := bytes.Cut(b, []byte("\n"))
		b = rest
		if bytes.HasSuffix(head, []byte(" missing")) {
			continue
		}
		f := strings.Fields(string(head))
		n, err := strconv.Atoi(f[len(f)-1])
		if err != nil || n+1 > len(b) {
			return nil, fmt.Errorf("git cat-file says %q of %s", head, p)
		}
		out[p], b = b[:n], b[n+1:]
	}
	return out, nil
}
