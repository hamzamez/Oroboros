package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type kept struct {
	bytes.Buffer
	n int // how much it takes
}

func (k *kept) Write(b []byte) (int, error) {
	if k.Len()+len(b) > k.n {
		return 0, io.ErrClosedPipe
	}
	return k.Buffer.Write(b)
}
func (k *kept) Close() error { return nil }

// EACH READER OF A TAPE HAS IT FROM ITS BEGINNING, the one that stopped early and the one after it.
func TestATapeIsPlayedFromItsBeginning(t *testing.T) {
	t.Parallel()
	said := bytes.Repeat([]byte("0123456789"), 40000)
	tp := newTape(io.MultiReader(bytes.NewReader(said[:7]), bytes.NewReader(said[7:])))
	tp.play(&kept{n: 7})
	for i := 0; i < 3; i++ {
		k := &kept{n: len(said)}
		if tp.play(k); !bytes.Equal(k.Bytes(), said) {
			t.Fatalf("reader %d had %d bytes of %d", i, k.Len(), len(said))
		}
	}
}

// A STANDARD INPUT THAT NEVER ENDS IS WAITED FOR BY NOBODY WHO DOES NOT READ IT (the book's finding 391): a harness's pipe whose other end stays open.
func TestOrdersWaitForNoInputTheProgramDoesNotRead(t *testing.T) {
	src := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(src, []byte("use io\nfn p() () { io.print_line(\"a\") }\nexport fn main() { ignore(start(p())); io.print_line(\"main\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	in, out := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = r, null
	ended := make(chan error, 1)
	go func() { c := find("run"); ended <- c.run(c, []string{"-root=../..", "-orders=3", src}) }()
	select {
	case err = <-ended:
	case <-time.After(3 * time.Minute):
		err = errors.New("it waits for an input that nobody ends")
	}
	os.Stdin, os.Stdout = in, out
	w.Close()
	if x := (*exitError)(nil); err != nil && !errors.As(err, &x) {
		t.Error(err)
	}
}
