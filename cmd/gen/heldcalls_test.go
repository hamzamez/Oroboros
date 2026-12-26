package gen

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// EVERY DECLARATION OF A BLOCK WINDOWS MADE IS CALLED BY A PROGRAM THAT COMPILES (winseven-2026-12-26). A declaration that is only a host call is held to its header by clang; these have a body, over held.oro's, which nothing
// reads until a program names them. So each module that has them is one program, an entry point a declaration, with its own parameters and its own `where`.

var (
	reSetLine  = regexp.MustCompile(`(?m)^ *(?:pub )?set (\w+) = ([^\n/]*)`)
	reReprLine = regexp.MustCompile(`(?m)^ *repr (\w+) c\(([^)]*)\)`)
	reUseLine  = regexp.MustCompile(`(?m)^    use (windows/\S+)`)
	reDotted   = regexp.MustCompile(`[\w.]+`)
)

type winSets struct{ is, laid map[string]string }

// cut divides a list at its commas, but for those inside brackets.
func cutList(s string) (out []string) {
	depth, from := 0, 0
	for i, c := range s + "," {
		switch {
		case strings.ContainsRune("([{", c):
			depth++
		case strings.ContainsRune(")]}", c):
			depth--
		case c == ',' && depth == 0:
			if x := strings.TrimSpace((s + ",")[from:i]); x != "" {
				out = append(out, x)
			}
			from = i + 1
		}
	}
	return out
}

// means is the set a name of module mod stands for, and its last name.
func (w winSets) means(name, mod string) (string, string) {
	k := strings.TrimSpace(name)
	if !regexp.MustCompile(`^[A-Za-z]\w*\.\w+$`).MatchString(k) {
		k = mod + "." + k
	}
	for range 20 {
		b := w.is[k]
		switch {
		case regexp.MustCompile(`^[A-Za-z_]\w*$`).MatchString(b):
			k = k[:strings.Index(k, ".")+1] + b
		case regexp.MustCompile(`^[A-Za-z]\w*\.\w+$`).MatchString(b):
			k = b
		default:
			return k, b
		}
	}
	return k, w.is[k]
}

// value is a record of a set, each number 0.
func (w winSets) value(t *testing.T, k string) string {
	mod, _, _ := strings.Cut(k, ".")
	var fs []string
	for _, f := range cutList(strings.TrimSuffix(strings.TrimPrefix(w.is[k], "record { "), " }")) {
		n, set, _ := strings.Cut(f, " ∈ ")
		if set == "Array(0..255)" {
			g := regexp.MustCompile(`\b` + regexp.QuoteMeta(n) + `\[(\d+)\]`).FindStringSubmatch(w.laid[k])
			if g == nil {
				t.Fatalf("%s.%s: how long?", k, n)
			}
			fs = append(fs, fmt.Sprintf("%s : array { 0 : _ ∈ 0..%s - 1 }", n, g[1]))
			continue
		}
		v := "0"
		if strings.HasPrefix(set, "Option(") {
			v = "'none"
		} else if k2, b := w.means(set, mod); strings.HasPrefix(b, "record") {
			v = w.value(t, k2)
		}
		fs = append(fs, n+" : "+v)
	}
	return "record { " + strings.Join(fs, ", ") + " }"
}

// heldCalls is the program that calls each declaration of a block of one module, and how many it has.
func heldCalls(t *testing.T, w winSets, mod, text string) (string, int) {
	own := map[string]bool{}
	for _, g := range reSetLine.FindAllStringSubmatch(text, -1) {
		own[g[1]] = true
	}
	named := func(s string) string {
		return reDotted.ReplaceAllStringFunc(s, func(x string) string {
			if own[x] {
				return mod + "." + x
			}
			return x
		})
	}
	src := "use windows/" + mod + "\nuse windows/stringapiset\n"
	for _, g := range reUseLine.FindAllStringSubmatch(text, -1) {
		if g[1] != "windows/"+mod && g[1] != "windows/stringapiset" {
			src += "use " + g[1] + "\n"
		}
	}
	src += "fn more(n) { if n < 1000 { n + 1 } else { n } }\n"
	n := 0
	for l := range strings.Lines(text) {
		rest, ok := strings.CutPrefix(l, "    pub fn ")
		if !ok || !strings.Contains(l, "held.") || !strings.Contains(l, "_made(") {
			continue
		}
		name, rest, _ := strings.Cut(rest, "(")
		depth, end := 1, 0
		for i, c := range rest {
			if c == '(' {
				depth++
			} else if c == ')' {
				if depth--; depth == 0 {
					end = i
					break
				}
			}
		}
		ps, body := cutList(rest[:end]), rest[end+1:]
		where := ""
		if i, b := strings.Index(body, " where "), strings.Index(body, " { "); i >= 0 && i < b {
			where = body[i:b]
		}
		fold := len(ps) > 1 && slices.Equal(ps[len(ps)-2:], []string{"z", "step"})
		if fold {
			ps = ps[:len(ps)-2]
		}
		var head, args []string
		pre := ""
		for _, p := range ps {
			x, set, _ := strings.Cut(p, " ∈ ")
			_, b := w.means(strings.TrimSuffix(set, " inout"), mod)
			k, _ := w.means(set, mod)
			switch {
			case strings.HasPrefix(set, "Option("):
				args = append(args, "'none")
				continue
			case strings.HasSuffix(set, " inout"):
				pre += "    var " + x + " := " + x + "_0\n"
				where = regexp.MustCompile(`\b`+x+`\b`).ReplaceAllString(where, x+"_0")
				head = append(head, x+"_0 ∈ "+b)
			case set == "Array(0..255)" && strings.Contains(where, x+"[len("+x+")-2] == 0"): // a text in UTF-16, made for this call alone, since the function may keep it, and of a text no compile knows
				head, args = append(head, x+" ∈ String"), append(args, "stringapiset.wide("+x+")")
				var rest []string
				for _, c := range strings.Split(strings.TrimPrefix(where, " where "), " && ") {
					if !strings.Contains(c, x) {
						rest = append(rest, c)
					}
				}
				where = " where " + strings.Join(append(rest, "nulfree("+x+")"), " && ")
				continue
			case strings.HasPrefix(b, "record"):
				pre += "    " + x + " = " + w.value(t, k) + "\n"
			case b != "" && strings.ContainsAny(b[:1], "-0123456789("):
				head = append(head, x+" ∈ "+b)
			case w.is[mod+"."+set] != "" || w.is[set] != "": // the last name of an alias: ir's W5 has the alias for another at an entry point
				head = append(head, x+" ∈ "+k)
			default:
				head = append(head, x+" ∈ "+named(set))
			}
			args = append(args, x)
		}
		if fold {
			args = append(args, "0", "fn(n, _) { more(n) }")
		}
		src += fmt.Sprintf("export fn t%d(%s) (Int)%s {\n%s    r = %s.%s(%s)\n    ignore(r)\n    0\n}\n", n, strings.Join(head, ", "), where, pre, mod, name, strings.Join(args, ", "))
		n++
	}
	return src, n
}

func TestEveryBlockIsDeclaredSoItCompiles(t *testing.T) {
	if testing.Short() {
		t.Skip("every module of a block's declarations is compiled")
	}
	t.Parallel()
	targets := filepath.Join("..", "..", "targets")
	all, dir := 0, t.TempDir()
	for _, target := range []string{"windows", "windows32"} {
		w := winSets{map[string]string{}, map[string]string{}}
		texts := map[string]string{}
		for _, in := range []string{"win32", target} {
			fs, _ := filepath.Glob(filepath.Join(targets, in, "*.oro"))
			for _, f := range fs {
				b, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				mod := strings.TrimSuffix(filepath.Base(f), ".oro")
				if in != "win32" {
					if g := regexp.MustCompile(`(?m)^module windows/(\w+)`).FindSubmatch(b); g != nil {
						mod = string(g[1])
					}
				} else if strings.Contains(string(b), "_made(") {
					texts[mod] = string(b)
				}
				for _, g := range reSetLine.FindAllStringSubmatch(string(b), -1) {
					w.is[mod+"."+g[1]] = strings.TrimSpace(g[2])
				}
				for _, g := range reReprLine.FindAllStringSubmatch(string(b), -1) {
					w.laid[mod+"."+g[1]] = g[2]
				}
			}
		}
		n := 0
		for _, mod := range slices.Sorted(func(yield func(string) bool) {
			for m := range texts {
				if !yield(m) {
					return
				}
			}
		}) {
			src, k := heldCalls(t, w, mod, texts[mod])
			n += k
			p := filepath.Join(dir, target+"_"+mod+".oro")
			if err := os.WriteFile(p, []byte(src), 0o666); err != nil {
				t.Fatal(err)
			}
			if err := Run(Options{Targets: targets, Path: filepath.Join("..", "..", "lib"), Src: p, Target: target, Out: p + ".ll", Name: "h", Package: "p"}); err != nil {
				t.Errorf("%s: %s, %d declarations: %v", target, mod, k, err)
			}
			os.Remove(p + ".ll")
		}
		all += n
		t.Logf("%s: %d declarations of blocks in %d modules", target, n, len(texts))
	}
	if all < 1000 {
		t.Errorf("%d declarations of blocks, fewer than there are", all)
	}
}
