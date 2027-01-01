package winhdr

import (
	"bufio"
	"bytes"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// THE CONSTANTS: every object-like `#define` that is an integer constant and every enumerator, of the headers asked for. clang says which they are and what each is, on both triples: one C file a unit, a
// line a name, whose LLVM text is read. Nothing made of the SDK is run.

// asked says a macro may be a constant; clang decides.
func asked(m Macro) bool {
	if strings.HasPrefix(m.Name, "_") || words[m.Name] || strings.HasSuffix(m.Name, "_REQUIRED_RPCNDR_H_VERSION__") {
		return false
	}
	if m.Body == "" {
		return m.Enum
	}
	depth := 0
	for _, t := range Lex(nil, m.Body, 0, 0) {
		switch t.S {
		case "(":
			depth++
		case ")":
			if depth--; depth < 0 {
				return false
			}
		case "{", "}", ";", "=", "#", "##", "\\", "return", "do", "if":
			return false
		}
		if t.S[0] == '"' {
			return false
		}
	}
	return depth == 0
}

// line is a name's declarations: refused where it is no integer, or no constant.
func constLine(i int, n string) string {
	return fmt.Sprintf("_Static_assert(_Generic((%s), char:1, signed char:1, unsigned char:1, short:1, unsigned short:1, int:1, unsigned:1, long:1, unsigned long:1, long long:1, unsigned long long:1, default:0), \"\"); const long long v_%d = (long long)(%s); const char u_%d = (%s) > 0;", n, i, n, i, n)
}

var (
	reErrLine = regexp.MustCompile(`(?:consts|after)\.c:(\d+):\d+: (?:fatal )?error:`)
	reValue   = regexp.MustCompile(`^@([vu])_(\d+) = .*constant i\d+ (-?\d+)`)
)

// Constants are the constants of some headers, by unit, and how many names the headers define that are none.
func Constants(clang, sdk string, units []Unit, macros []Macro, want map[string]bool) ([]Row, int, error) {
	var out []Row
	not := 0
	for ui, u := range units {
		var ms []Macro
		for _, m := range macros {
			if m.Unit != ui || !want[m.Mod] || m.Name == "" {
				continue
			}
			if asked(m) {
				ms = append(ms, m)
			} else {
				not++
			}
		}
		if len(ms) == 0 {
			continue
		}
		vals, err := valuesOf(clang, u, ms)
		if err != nil {
			return nil, 0, err
		}
		for i, m := range ms {
			v, ok := vals[i]
			if !ok {
				not++
				continue
			}
			out = append(out, Row{Header: m.Mod, Kind: "const", Name: m.Name, Facts: map[string]string{"value": v}})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Header < out[j].Header })
	return out, not, nil
}

// valuesOf is each name's value where it is an integer constant and one on both triples.
func valuesOf(clang string, u Unit, ms []Macro) (map[int]string, error) {
	dir, err := os.MkdirTemp("", "winhdr")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "consts.c")
	head := u.Source()
	first := strings.Count(head, "\n") + 1
	bad := map[int]bool{}
	write := func() error {
		var b strings.Builder
		b.WriteString(head)
		for i, m := range ms {
			if !bad[i] {
				b.WriteString(constLine(i, m.Name))
			}
			b.WriteByte('\n')
		}
		return os.WriteFile(src, []byte(b.String()), 0o644)
	}
	run := func(triple string, args ...string) ([]byte, string, error) {
		var o, e bytes.Buffer
		c := exec.Command(clang, append([]string{"-w", "--target=" + triple}, append(args, src)...)...)
		c.Stdout, c.Stderr = &o, &e
		err := c.Run()
		return o.Bytes(), e.String(), err
	}
	for _, t := range []string{Triples["x64"], Triples["x86"]} {
		for round := 0; ; round++ {
			if err := write(); err != nil {
				return nil, err
			}
			_, e, err := run(t, "-fsyntax-only", "-ferror-limit=0", "-fno-caret-diagnostics")
			if err == nil {
				break
			}
			n := len(bad)
			for _, m := range reErrLine.FindAllStringSubmatch(e, -1) {
				if l, _ := strconv.Atoi(m[1]); l >= first && l-first < len(ms) {
					bad[l-first] = true
				}
			}
			if len(bad) == n || round > 8 {
				return nil, fmt.Errorf("%s: %s", u.Name, e[:min(len(e), 800)])
			}
		}
	}
	var got [2]map[int]string
	for k, t := range []string{Triples["x64"], Triples["x86"]} {
		o, e, err := run(t, "-S", "-emit-llvm", "-o", "-")
		if err != nil {
			return nil, fmt.Errorf("%s: %s", u.Name, e[:min(len(e), 800)])
		}
		v, pos := map[int]string{}, map[int]bool{}
		s := bufio.NewScanner(bytes.NewReader(o))
		s.Buffer(nil, 1<<26)
		for s.Scan() {
			if m := reValue.FindStringSubmatch(s.Text()); m != nil {
				i, _ := strconv.Atoi(m[2])
				if m[1] == "v" {
					v[i] = m[3]
				} else {
					pos[i] = m[3] != "0"
				}
			}
		}
		for i, x := range v {
			if x[0] == '-' && pos[i] {
				n, _ := new(big.Int).SetString(x, 10)
				v[i] = n.Add(n, new(big.Int).Lsh(big.NewInt(1), 64)).String()
			}
		}
		got[k] = v
	}
	out := map[int]string{}
	for i, x := range got[0] {
		if got[1][i] == x {
			out[i] = x
		}
	}
	return out, nil
}
