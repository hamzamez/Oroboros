//go:build go1.27

package build

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// retimed is a value of JSON as logtime writes it: the walk over the tree which that program leaves to json/v2.
func retimed(t *testing.T, x any, layout string) any {
	switch v := x.(type) {
	case string:
		if at, err := time.Parse(time.RFC3339, v); err == nil {
			return at.Format(layout)
		}
	case []any:
		for i := range v {
			v[i] = retimed(t, v[i], layout)
		}
	case map[string]any:
		for k := range v {
			v[k] = retimed(t, v[k], layout)
		}
	}
	return x
}

// examples/json/logtime.oro: A LOG WITH ITS TIMES IN A LAYOUT, against a walk of the tree encoding/json gives with UseNumber. Its two functions are given to json/v2 at Go's types,
// a decoder at `any` and an encoder at time.Time (MarshalFunc, UnmarshalFromFunc; golib3-enc-2026-12-23).
func TestLogtimeWritesTimesInALayout(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "logtime.exe")
	if err := run("../../targets", "../../examples/json/logtime.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	log := `{"level":"INFO","took":1500000,"time":"2026-12-23T10:00:00.5Z","id":12345678901234567890}
{"time":"2026-01-01T00:00:00+02:00","a":[true,null,"x",{"t":"2026-01-01T00:00:00Z","msg":"at 2026-01-01T00:00:00Z"}],"n":-1.50e3,"é\n":{}}
 "2026-12-23T10:00:00Z"   7 [] "" "2026-13-01T00:00:00Z"`
	for _, layout := range []string{"15:04:05", "Jan 2, \"06\" <\t>", "", time.RFC3339Nano} {
		var want strings.Builder
		d := json.NewDecoder(strings.NewReader(log))
		d.UseNumber()
		for d.More() {
			var x any
			if err := d.Decode(&x); err != nil {
				t.Fatal(err)
			}
			w := json.NewEncoder(&want)
			w.SetEscapeHTML(false)
			if err := w.Encode(retimed(t, x, layout)); err != nil {
				t.Fatal(err)
			}
		}
		if got := output(t, exe, log, layout); got != want.String() {
			t.Errorf("layout %q printed\n%s\nwant\n%s", layout, got, want.String())
		}
	}
	for _, c := range []struct {
		in, out, says string
		args          []string
		status        int
	}{
		{"1 {\"a\":}", "1\n", "logtime: jsontext: ", []string{"x"}, 1},
		{"[1", "", "logtime: jsontext: unexpected EOF", []string{"x"}, 1},
		{"", "", "", []string{"x"}, 0},
		{"1", "", "use: logtime LAYOUT < LOG\n", nil, 2},
	} {
		cmd := program(exe, c.args...)
		var out, errs bytes.Buffer
		cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(c.in), &out, &errs
		cmd.Run()
		if got := cmd.ProcessState.ExitCode(); got != c.status || out.String() != c.out || !strings.HasPrefix(errs.String(), c.says) || (c.says == "") != (errs.Len() == 0) {
			t.Errorf("%q: status %d, printed %q, said %q; want %d, %q, %q", c.in, got, out.String(), errs.String(), c.status, c.out, c.says)
		}
	}
}
