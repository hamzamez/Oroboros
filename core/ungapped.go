package core

import (
	"fmt"
	"strings"
)

// A SOURCE BY ITS TOKENS. A comment is a gap and never a token (ADR 0024), and so is
// whitespace: the lexer's image of a source, each token with its kind, its text and the
// line and column it starts at, is all of the source that anything after the lexer can
// read. Two sources with one image are one input to the parser, the evaluator and every
// message they print, which names a line. cmd/check keys the steps that read a program
// only through the compiler on this image (keys.go), so a comment's edit, which leaves it,
// reruns none of them (checkkeys-2026-12-17).
//
// The column is the token's byte offset from its line's start: a comment ends its line,
// so no token follows one on the same line and none moves when a comment changes. A
// source the lexer refuses has no image.
func Ungapped(src string) (string, error) {
	toks, err := lex(src)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, t := range toks {
		col := t.pos - (strings.LastIndexByte(src[:t.pos], '\n') + 1)
		switch {
		case PlantUngappedByOffset:
			col = t.pos
		case t.kind == tEOF: // the end follows the last line, a comment's included: its line alone
			col = 0
		}
		fmt.Fprintf(&b, "%d:%d %d %q\n", t.line, col, t.kind, t.text)
	}
	return b.String(), nil
}

// PlantUngappedByOffset places a token by its offset in the file, as the lexer holds it: a
// comment's edit then moves every token after it, and the image keys nothing apart
// (TestACommentLeavesTheImage).
var PlantUngappedByOffset bool
