package gen

import (
	"fmt"
	"maps"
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

// a declaration's answers, the function that made them and what it was given, and the term over them
var reMade = regexp.MustCompile(`\{ (\w+|\([\w, ]+\)) = (\w+_made)(\([^{}]*?\)); (.*) \}`)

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

// heldCall is one declaration's caller, and the modules it names. again, that what it does with the block was another's to ask.
type heldCall struct {
	name, src string
	uses      []string
	again     bool
}

// heldCalls are the callers of each declaration of a block of one module, and the module as they are to be asked of it.
//
// A FORM'S BODY IS ASKED ONCE. NetUserEnum_1, given a server's name, and NetUserEnum_null_1, given none, are a call each and then one term, `held.rows(bufptr, …)`, whose only names are what the calls answer. The term is asked where
// it first stands; the next form is asked its header, its `where` and its call, and answers what the call answers. Two are one only where the term, the sets of all it names and the kinds of tables the call may keep are the same:
// a table the host keeps and an address it answers are the compiler's business together (PowerImportPowerScheme), and one that is lent ends at the call.
func heldCalls(t *testing.T, w winSets, mod, text string) (out []heldCall, asks string) {
	seen := map[string]bool{}
	asks = text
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
	uses := []string{"windows/" + mod, "windows/stringapiset"}
	for _, g := range reUseLine.FindAllStringSubmatch(text, -1) {
		uses = append(uses, g[1])
	}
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
		does := reMade.FindStringSubmatch(body)
		if does == nil {
			t.Fatalf("%s.%s: what does it do with its block?", mod, name)
		}
		made := regexp.MustCompile(`(?m)^    fn ` + does[2] + `\(.*$`).FindString(text)
		answers := made[strings.Index(made, ") (")+2:]
		answers, _, _ = strings.Cut(answers, ") ")
		answers = regexp.MustCompile(`(, )?\w+' ↦ _`).ReplaceAllString(answers, "")
		key, kept := does[1]+" "+answers+" "+does[4], map[string]bool{}
		for _, p := range ps {
			x, set, _ := strings.Cut(p, " ∈ ")
			if regexp.MustCompile(`\b` + regexp.QuoteMeta(x) + `\b`).MatchString(does[4]) {
				key += " " + p
			}
			if (strings.Contains(set, "Array(") || strings.Contains(set, "String")) && !strings.Contains(made, x+"' ↦ _") { // it may be kept
				kept[strings.TrimSuffix(strings.TrimPrefix(set, "Option("), ")")] = true
			}
		}
		key += fmt.Sprint(" ", slices.Sorted(maps.Keys(kept)))
		again := seen[key]
		seen[key] = true
		where := ""
		if i, b := strings.Index(body, " where "), strings.Index(body, " { "); i >= 0 && i < b {
			where = body[i:b]
		}
		params, claimed := ps, where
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
		out = append(out, heldCall{mod + "." + name, fmt.Sprintf("(%s) (Int)%s {\n%s    r = %s.%s(%s)\n    ignore(r)\n    0\n}\n", strings.Join(head, ", "), where, pre, mod, name, strings.Join(args, ", ")), uses, again})
		if again {
			short := "    pub fn " + name + "(" + strings.Join(params, ", ") + ")" + claimed + " { " + does[1] + " = " + does[2] + does[3] + "; " + does[1] + " }\n"
			asks = strings.Replace(asks, l, short, 1)
		}
	}
	return out, asks
}

// how many callers a program has: of those whose term is asked, and of those asked for the call alone
const heldEach, heldAgain = 24, 400

// heldProgram compiles a program that calls some of them.
func heldProgram(t *testing.T, targets, target string, some []heldCall) error {
	uses, src := map[string]bool{}, "fn more(n) { if n < 1000 { n + 1 } else { n } }\n"
	for k, c := range some {
		src += fmt.Sprintf("export fn t%d", k) + c.src
		for _, u := range c.uses {
			uses[u] = true
		}
	}
	head := ""
	for _, u := range slices.Sorted(maps.Keys(uses)) {
		head += "use " + u + "\n"
	}
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(head+src), 0o666); err != nil {
		t.Fatal(err)
	}
	return Run(Options{Targets: targets, Path: filepath.Join("..", "..", "lib"), Src: p, Target: target, Out: p + ".ll", Name: "h", Package: "p"})
}

// Two forms are asked as one only where nothing is lost by it: each here differs from the first in one thing, and only the one given no name does the same with its block.
func TestAFormsTermIsAskedOnce(t *testing.T) {
	t.Parallel()
	form := func(name, params, args, lent, answers, term string) string {
		return "    fn " + name + "_made(" + params + ") (" + answers + lent + ") { host expr call Get" + " lib \"x\" }\n" +
			"    pub fn " + name + "(" + params + ") { (n, p, r) = " + name + "_made(" + args + "); (" + term + ", r) }\n"
	}
	const answers, term = "n ∈ minwindef.DWORD, p ∈ basetsd.ULONG_PTR, r ∈ minwindef.DWORD", "held.once(p, r == 0, false, A_read, fn(p) { ignore(Free(p)) })"
	text := form("First", "s ∈ Array(0..255)", "s", ", s' ↦ _", answers, term) +
		form("Null", "", "", "", answers, term) +
		form("Read", "", "", "", answers, strings.Replace(term, "A_read", "B_read", 1)) +
		form("Sets", "", "", "", strings.Replace(answers, "r ∈ minwindef.DWORD", "r ∈ winnt.HRESULT", 1), term) +
		form("Kept", "s ∈ Array(0..255)", "s", "", answers, term) +
		form("Named", "k ∈ 0..9", "k", "", answers, strings.Replace(term, "false", "k == 3", 1)) +
		form("Other", "k ∈ 0..7", "k", "", answers, strings.Replace(term, "false", "k == 3", 1))
	calls, asks := heldCalls(t, winSets{map[string]string{}, map[string]string{}}, "m", text)
	var again []string
	for _, c := range calls {
		if c.again {
			again = append(again, c.name)
		}
	}
	if len(calls) != 7 || !slices.Equal(again, []string{"m.Null"}) {
		t.Errorf("of %d forms, asked for the call alone: %q, want m.Null", len(calls), again)
	}
	if want := "    pub fn Null() { (n, p, r) = Null_made(); (n, p, r) }\n"; !strings.Contains(asks, want) || strings.Count(asks, "held.once") != 6 {
		t.Errorf("the module as it is asked has not\n%s\nor lost another's term:\n%s", want, asks)
	}
}

func TestEveryBlockIsDeclaredSoItCompiles(t *testing.T) {
	if testing.Short() {
		t.Skip("every module of a block's declarations is compiled")
	}
	t.Parallel()
	targets := filepath.Join("..", "..", "targets")
	asked := t.TempDir()
	for _, layer := range []string{"theory", "llvm", "win32", "windows", "windows32"} {
		if err := os.CopyFS(filepath.Join(asked, layer), os.DirFS(filepath.Join(targets, layer))); err != nil {
			t.Fatal(err)
		}
	}
	all := 0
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
		var whole, again []heldCall
		for _, mod := range slices.Sorted(maps.Keys(texts)) {
			calls, asks := heldCalls(t, w, mod, texts[mod])
			for _, c := range calls {
				if c.again {
					again = append(again, c)
				} else {
					whole = append(whole, c)
				}
			}
			if target == "windows" { // the family's base, which both load
				if err := os.WriteFile(filepath.Join(asked, "win32", mod+".oro"), []byte(asks), 0o666); err != nil {
					t.Fatal(err)
				}
			}
		}
		all += len(whole) + len(again)
		for _, g := range []struct {
			calls []heldCall
			each  int
		}{{whole, heldEach}, {again, heldAgain}} {
			for some := range slices.Chunk(g.calls, g.each) {
				t.Run(fmt.Sprintf("%s/%s", target, some[0].name), func(t *testing.T) {
					t.Parallel()
					if err := heldProgram(t, asked, target, some); err != nil {
						t.Errorf("of %s to %s: %v", some[0].name, some[len(some)-1].name, err)
					}
				})
			}
		}
		t.Logf("%s: %d declarations of blocks in %d modules, %d of them another's but for the call", target, len(whole)+len(again), len(texts), len(again))
	}
	if all < 1000 {
		t.Errorf("%d declarations of blocks, fewer than there are", all)
	}
}
