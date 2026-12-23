package build

import (
	"bufio"
	"fmt"
	"net"
	"net/textproto"
	"strings"
	"sync"
	"testing"
)

// dictServer is a DICT server (RFC 2229) on 127.0.0.1 over one dictionary, by net/textproto as the client is: the address, and the commands it was sent once done.
func dictServer(t *testing.T, defs map[string][]string, banner, end string) (string, func() []string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	var sent []string
	var done sync.WaitGroup
	done.Go(func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		tc := textproto.NewConn(c)
		defer tc.Close()
		tc.PrintfLine("%s", banner)
		for {
			line, err := tc.ReadLine()
			if err != nil {
				return
			}
			sent = append(sent, line)
			if line == "QUIT" {
				tc.PrintfLine("221 bye")
				return
			}
			var db, word string
			if n, _ := fmt.Sscanf(line, "DEFINE %q %q", &db, &word); n != 2 {
				tc.PrintfLine("501 syntax error")
			} else if db != "wn" {
				tc.PrintfLine("550 invalid database")
			} else if ds := defs[word]; ds == nil {
				tc.PrintfLine("552 no match")
			} else {
				tc.PrintfLine("150 %d definitions retrieved", len(ds))
				for i, d := range ds {
					tc.PrintfLine("151 %q wn \"book %d\"", word, i)
					w := tc.DotWriter()
					fmt.Fprint(w, d)
					w.Close()
				}
				tc.PrintfLine("%s", end)
			}
		}
	})
	return l.Addr().String(), func() []string { l.Close(); done.Wait(); return sent }
}

// examples/text/dict.oro IS A CLIENT OF RFC 2229 over Go's net/textproto (golib-text-2026-12-22), against a server made here: a text whose lines begin with dots comes back as it
// was, a word is quoted as one string, and no answer the exchange is not at is read as a text.
func TestDictAsksADictionaryServer(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "text/dict.oro")
	long := strings.Repeat("word ", 20000)
	defs := map[string][]string{
		"kelp":        {"kelp\n  n : large brown seaweeds\n", ".\n..\n.a line of dots\n\nafter an empty one"},
		`say "a\b"`:   {long},
		"nothing set": {},
	}
	const banner, end = "220 a server <auth.mime> <1@x>", "250 ok"
	shown := func(words ...string) (out string) {
		for _, w := range words {
			for i, d := range defs[w] {
				out += fmt.Sprintf("%q wn \"book %d\"\n\n%s\n\n", w, i, strings.TrimSuffix(d, "\n"))
			}
		}
		return
	}
	for _, c := range []struct {
		banner, end, db string
		words           []string
		out, says       string
		status          int
		commands        int
	}{
		{banner, end, "wn", []string{"kelp", `say "a\b"`, "nothing set"}, shown("kelp", `say "a\b"`), "", 0, 4},
		{banner, end, "wn", []string{"none", "kelp"}, shown("kelp"), "dict: none: no definition", 1, 3},
		{banner, end, "other", []string{"kelp"}, "", `550 "invalid database"`, 2, 1},
		{"530 access denied", end, "wn", []string{"kelp"}, "", `530 "access denied"`, 2, 0},
		{"hello", end, "wn", []string{"kelp"}, "", "response", 2, 0},
		{banner, "421 going down", "wn", []string{"kelp", "kelp"}, shown("kelp"), `421 "going down"`, 2, 1},
	} {
		addr, sent := dictServer(t, defs, c.banner, c.end)
		out, says, status := ranOver(t, exe, "", append([]string{addr, c.db}, c.words...)...)
		if out != c.out || status != c.status || !strings.Contains(says, c.says) || (says == "") != (c.says == "") {
			t.Errorf("%q in %s: status %d, %q, want %d, %q\n%.300q\nwant\n%.300q", c.words, c.db, status, says, c.status, c.says, out, c.out)
		}
		if got := sent(); len(got) != c.commands {
			t.Errorf("%q in %s: %d commands sent, %q, want %d", c.words, c.db, len(got), got, c.commands)
		}
	}
	if _, _, status := ranOver(t, exe, "", "127.0.0.1:1", "wn", "a\r\nQUIT"); status != 2 {
		t.Errorf("a word of two lines: status %d, want 2", status)
	}
}

// what the program relies on of the package, asked of Go: a dot-encoding is read back whole.
func TestADotEncodingIsReadBack(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"", ".", "..\n", "a\n.\nb", "\n\n", "a\rb\n"} {
		var b strings.Builder
		w := textproto.NewWriter(bufio.NewWriter(&b)).DotWriter()
		fmt.Fprint(w, s)
		w.Close()
		got, err := textproto.NewReader(bufio.NewReader(strings.NewReader(b.String()))).ReadDotBytes()
		if want := strings.TrimSuffix(s, "\n") + "\n"; err != nil || string(got) != want {
			t.Errorf("%q is read back as %q (%v), want %q", s, got, err, want)
		}
	}
}
