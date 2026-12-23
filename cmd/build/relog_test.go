package build

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// examples/os/relog.oro WRITES WHAT GO'S HANDLER DOES WITH THE SAME ReplaceAttr, and counts what it hid (golib-hosted-2026-12-23): the function is the program's, kept
// by slog's handler and called at each attribute (targets/go/log/slog.oro).
func TestRelogIsGosHandlerWithTheSameFunction(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "os/relog.oro")
	const in = "WARN login failed user=ann password=hunter2 tries=3\nDEBUG a=1 low\nplain line without a level\nerror+2 \"quoted\" token=abc msg=<m> time=now level=x =\n\n" +
		"INFO password=1 password=2 of=password\n"
	for _, c := range []struct {
		args  []string
		level string
		hide  []string
	}{
		{nil, "INFO", []string{"password", "token", "secret"}},
		{[]string{"-level", "DEBUG", "-hide", "user"}, "DEBUG", []string{"user"}},
		{[]string{"-level=warn+1", "-hide="}, "WARN+1", []string{""}},
	} {
		var least slog.Level
		if err := least.UnmarshalText([]byte(c.level)); err != nil {
			t.Fatal(err)
		}
		var want bytes.Buffer
		hidden := 0
		log := slog.New(slog.NewJSONHandler(&want, &slog.HandlerOptions{Level: least, ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 {
				if a.Key == "time" {
					return slog.Attr{}
				}
				return a
			}
			for _, h := range c.hide {
				if a.Key == h {
					hidden++
					return slog.String(a.Key, "hidden")
				}
			}
			return a
		}})).WithGroup("line")
		for _, line := range strings.Split(strings.TrimSuffix(in, "\n"), "\n") {
			word, rest, _ := strings.Cut(line, " ")
			var l slog.Level
			if l.UnmarshalText([]byte(word)) != nil {
				rest = line
			}
			if !log.Enabled(context.Background(), l) {
				continue
			}
			var msg []string
			var attrs []any
			for _, w := range strings.Fields(rest) {
				k, v, pair := strings.Cut(w, "=")
				if !pair && attrs == nil {
					msg = append(msg, w)
				} else {
					attrs = append(attrs, slog.String(k, v))
				}
			}
			log.With(attrs...).Log(context.Background(), l, strings.Join(msg, " "))
		}
		out, errs, status := ranFor(t, exe, in, c.args...)
		if said := fmt.Sprintf("relog: %d hidden\n", hidden); out != want.String() || errs != said || status != 0 {
			t.Errorf("%q: status %d, %q\n%s\nwant %q\n%s", c.args, status, errs, out, said, want.String())
		}
	}
	usage := "usage: relog [-level LEVEL] [-hide KEY,KEY...] < LOG\n"
	if out, errs, status := ranFor(t, exe, in, "-nothing"); out != "" || errs != "flag provided but not defined: -nothing\n"+usage || status != 2 {
		t.Errorf("a flag nobody has: status %d, %q and %q", status, out, errs)
	}
	if out, errs, status := ranFor(t, exe, in, "-level", "loud"); out != "" || !strings.HasPrefix(errs, "relog: slog: level string \"loud\"") || status != 2 {
		t.Errorf("a level that is none: status %d, %q and %q", status, out, errs)
	}
}
