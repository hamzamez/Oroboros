package main

import "testing"

// A CHAPTER IS A FILE OF THE BOOK, with a number in its name or without: one the step does not see is a chapter nobody runs.
func TestAChapterIsAFileOfTheBook(t *testing.T) {
	for p, want := range map[string]bool{
		"docs/book/13-loop.md": true, "docs/book/loop.md": true,
		"docs/book/README.md": false, "docs/book/site/index.md": false, "docs/book/code/loop/a.oro": false, "docs/book/check.go": false, "docs/spec/j.md": false,
	} {
		if got := isChapter(p); got != want {
			t.Errorf("%s: a chapter is %v, want %v", p, got, want)
		}
	}
}
