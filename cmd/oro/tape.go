package main

import (
	"io"
	"sync"
)

// A tape is a reader given to several, each from its beginning: what has come of it is kept, and it is read on only where one of them has reached the end of that.
//
// Its reader may never end, a pipe that nobody closes, and none who does not read waits for it (the book's finding 391: `oro run -orders=N` read all of its standard input before the first run).
type tape struct {
	mu   sync.Mutex
	more *sync.Cond
	from io.Reader // read by one at a time, outside mu
	got  []byte
	busy bool
	err  error
}

func newTape(from io.Reader) *tape {
	t := &tape{from: from}
	t.more = sync.NewCond(&t.mu)
	return t
}

// at is what stands from i on, and the error, io.EOF where the reader has ended, once nothing does. It waits for more.
func (t *tape) at(i int) ([]byte, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i == len(t.got) && t.err == nil {
		if t.busy {
			t.more.Wait()
			continue
		}
		t.busy = true
		t.mu.Unlock()
		b := make([]byte, 1<<16)
		n, err := t.from.Read(b)
		t.mu.Lock()
		t.got, t.err, t.busy = append(t.got, b[:n]...), err, false
		t.more.Broadcast()
	}
	if i < len(t.got) {
		return t.got[i:], nil
	}
	return nil, t.err
}

// play writes the tape from its beginning into w, until either ends.
func (t *tape) play(w io.WriteCloser) {
	defer w.Close()
	for i := 0; ; {
		b, err := t.at(i)
		if err != nil {
			return
		}
		n, err := w.Write(b)
		if i += n; err != nil {
			return
		}
	}
}
