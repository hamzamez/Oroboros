package build

import (
	"strings"
	"testing"
)

// THE SURVEY'S C, F AND J, DECLARED (surveyc-2026-12-21): bufio's windows, ADR 0191's, ReadLine on the Reader and the ReadWriter and the
// ReadWriter's Peek and ReadSlice, each read before the next call, as Peek's; AvailableBuffer's empty window; io.CopyBuffer through a
// scratch of 3 bytes, which the host overwrites and keeps nothing of; and a file's descriptor, an integer.
func TestTheSurveysCFAndJDeclared(t *testing.T) {
	t.Parallel()
	const src = `use go
use go/os as gos
use go/os/File
use go/io
use go/bufio
use go/bufio/Reader
use go/bufio/ReadWriter
use go/bufio/Writer
use go/strings
use go/bytes
use go/bytes/Buffer
use go/fmt
use result

export fn main() () {
    r = bufio.NewReader(strings.NewReader("first line\nsecond\nthird"))
    (l1, p1, e1) = Reader.ReadLine(r)
    ignore(e1)
    ignore(fmt.Println(len(l1), p1))
    rw = bufio.NewReadWriter(bufio.NewReader(strings.NewReader("ab;cd\nef")), bufio.NewWriter(gos.Stdout()))
    (k, ek) = ReadWriter.Peek(rw, 2)
    ignore(ek)
    ignore(fmt.Println(len(k)))
    (s, es) = ReadWriter.ReadSlice(rw, 59)
    ignore(es)
    ignore(fmt.Println(len(s)))
    (l2, p2, e2) = ReadWriter.ReadLine(rw)
    ignore(e2)
    ignore(fmt.Println(len(l2), p2))
    ignore(fmt.Println(len(Writer.AvailableBuffer(bufio.NewWriter(gos.Stdout())))))
    out = bytes.NewBufferString("")
    var buf := array { 0 : _ ∈ 0..2 }
    (n, ec) = io.CopyBuffer(out, strings.NewReader("copied through three"), buf)
    ignore(ec)
    ignore(fmt.Println(n, Buffer.Len(out)))
    ignore(fmt.Println(File.Fd(gos.Stdout()) > 0))
}
`
	got, err := runOnMayFail(t, src, "go")
	if want := "10 false 2 3 2 false 0 20 20 true"; err != nil || got != want {
		t.Fatalf("%q, %v; want %q", got, err, want)
	}
	// a line is a window: read after the next ReadLine it is refused, as Go's "valid only until the next read" says
	const kept = `use go/bufio
use go/bufio/Reader
use go/strings
use go/fmt

export fn main() () {
    r = bufio.NewReader(strings.NewReader("first\nsecond\n"))
    (l1, p1, e1) = Reader.ReadLine(r)
    (l2, p2, e2) = Reader.ReadLine(r)
    ignore(p1)
    ignore(e1)
    ignore(p2)
    ignore(e2)
    ignore(fmt.Println(len(l2), l1[0]))
}
`
	if _, err := runOnMayFail(t, kept, "go"); err == nil || !strings.Contains(err.Error(), "is a window into the host's memory") {
		t.Errorf("a line read after the next ReadLine: %v", err)
	}
}
