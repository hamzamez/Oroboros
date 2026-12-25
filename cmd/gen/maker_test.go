package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// sinks is a program of slog's with one definition of a handler, h, whose methods but Enabled and the two that answer handlers are the same.
func sinks(h, main string) string {
	return "use go/bufio\nuse go/bufio/Writer\nuse go/log/slog\nuse go/os\nuse io\nuse result\n" + h + "\nexport fn main() { " + main + " }\n"
}

// AN OBJECT'S METHOD ANSWERS ANOTHER OF ITS KIND (ADR 0289): the definition that makes one is a function of the program, called with the next one's state from inside itself, and from nowhere else in itself; what it is
// made with it owes as any call does, and holds.
func TestAnObjectAnswersAnother(t *testing.T) {
	planted.Beside(t)
	const rest = "Handle : fn(c, r) { result.'ok(()) }, "
	const made = "slog.SetDefault(slog.New(h(1)))"
	type one struct {
		name, h, main string
		wants         []string // in the text, or in the refusal after "!"
	}
	cases := []one{
		{"its next", "fn h(n ∈ 0..9) (slog.Handler) { record { Enabled : fn(c, l) { n == 0 }, " + rest + "WithAttrs : fn(as) { h(if n < 9 { n + 1 } else { n }) }, WithGroup : fn(m) { h(0) } } }",
			made, []string{"func GenH(", "= (GenH(0))", "= (GenH(1))", "slog.New(v"}},
		{"each other's", "fn h(n ∈ 0..9) (slog.Handler) { record { Enabled : fn(c, l) { true }, " + rest + "WithAttrs : fn(as) { g(n) }, WithGroup : fn(m) { h(n) } } }\n" +
			"fn g(n ∈ 0..9) (slog.Handler) { record { Enabled : fn(c, l) { false }, " + rest + "WithAttrs : fn(as) { h(n) }, WithGroup : fn(m) { g(0) } } }",
			made, []string{"func GenH(", "func GenG(", "= (GenG(v0))", "= (GenH(v0))"}},
		{"an arm's", "fn h(n ∈ 0..9) (slog.Handler) { if n == 0 { slog.DiscardHandler() } else { record { Enabled : fn(c, l) { true }, " + rest + "WithAttrs : fn(as) { h(0) }, WithGroup : fn(m) { h(n) } } } }",
			made, []string{"slog.DiscardHandler", "= (GenH(0))"}},
		{"where it runs", "fn h(n ∈ 0..9) (slog.Handler) { if n == 0 { h(1) } else { record { Enabled : fn(c, l) { true }, " + rest + "WithAttrs : fn(as) { h(n) }, WithGroup : fn(m) { h(n) } } } }",
			made, []string{"!h answers an object, and names itself where it runs, which has no end"}},
		{"a cell of its own", "fn h(n ∈ 0..9) (slog.Handler) { var k := 0\n record { Enabled : fn(c, l) { true }, " + rest + "WithAttrs : fn(as) { h(k) }, WithGroup : fn(m) { h(n) } } }",
			made, []string{"!h answers an object that answers others of its kind, and has a `var` of its own"}},
		{"what is owed inside", "fn h(n ∈ 0..9) (slog.Handler) { record { Enabled : fn(c, l) { true }, " + rest + "WithAttrs : fn(as) { h(n + 1) }, WithGroup : fn(m) { h(n) } } }",
			made, []string{"!h's parameter n is in 0..9, which is not proven here"}},
		{"what is owed outside", "fn h(n ∈ 0..9) (slog.Handler) { record { Enabled : fn(c, l) { true }, " + rest + "WithAttrs : fn(as) { h(n) }, WithGroup : fn(m) { h(n) } } }",
			"slog.SetDefault(slog.New(h(12)))", []string{"!h's parameter n is declared in 0..9, and a call passes 12"}},
		{"what it holds", "fn h(a ∈ Array(0..9)) (slog.Handler) { record { Enabled : fn(c, l) { if 0 < len(a) { a[0] == 1 } else { false } }, " + rest + "WithAttrs : fn(as) { h(a) }, WithGroup : fn(m) { h(a) } } }",
			"var b := array { 1, 2 }; slog.SetDefault(slog.New(h(b))); b[0] := 5; ignore(io.print_int(b[0]))",
			[]string{"!a buffer is kept here as it was before a later store into it"}},
		{"what may not be shared", "fn h(w ∈ bufio.Writer) (slog.Handler) { record { Enabled : fn(c, l) { true }, Handle : fn(c, r) { ignore(Writer.WriteString(w, \"x\")); result.'ok(()) }, WithAttrs : fn(as) { h(w) }, WithGroup : fn(m) { h(w) } } }",
			"slog.SetDefault(slog.New(h(bufio.NewWriter(os.Stdout()))))", []string{"!its host may run two calls of it at once"}},
		{"a function it is made with", "fn h(f ∈ fn(k ∈ 0..9) (Bool)) (slog.Handler) { record { Enabled : fn(c, l) { f(1) }, " + rest + "WithAttrs : fn(as) { h(f) }, WithGroup : fn(m) { h(f) } } }",
			"slog.SetDefault(slog.New(h(fn(k) { k == 1 })))", []string{"!so it is a function of the program: its parameter f states the set of its values"}},
		{"a method left out", "fn h(n ∈ 0..9) (slog.Handler) { record { Enabled : fn(c, l) { true }, " + rest + "WithGroup : fn(m) { h(n) } } }",
			made, []string{"!h answers a record with no WithAttrs"}},
	}
	holds := func(c one) string {
		got, err := onGo(t, sinks(c.h, c.main))
		for _, w := range c.wants {
			said, refused := strings.CutPrefix(w, "!")
			switch {
			case refused && (err == nil || !strings.Contains(err.Error(), said)):
				return "wanted the refusal " + said + ", and got " + text(err)
			case !refused && err != nil:
				return "refused: " + err.Error()
			case !refused && !strings.Contains(got, w):
				return "no " + w + " in\n" + got
			}
		}
		return ""
	}
	for _, c := range cases {
		if why := holds(c); why != "" {
			t.Errorf("%s: %s", c.name, why)
		}
	}
	if !planted.Due(t) {
		return
	}
	faults := map[string]*bool{"where it runs": &core.PlantMakerAnywhere, "a cell of its own": &core.PlantMakersCell, "what is owed inside": &eval.PlantMakerOwesNothing}
	for _, c := range cases {
		plant := faults[c.name]
		if plant == nil {
			continue
		}
		*plant = true
		why := holds(c)
		*plant = false
		if why == "" {
			t.Errorf("%s: its fault planted, it is refused still", c.name)
		}
		delete(faults, c.name)
	}
	if len(faults) > 0 {
		t.Errorf("faults of no case: %v", faults)
	}
}

// WHAT A FUNCTION ANSWERS WHERE THE HOST WANTS AN OBJECT may be the program's own, of any interface (ADR 0289): a picture's model of colours, the visitor in an Option.
func TestAnObjectAnswersAnothersObject(t *testing.T) {
	planted.Beside(t)
	picture := func(model string) string {
		return "use go/image\nuse go/image/color\nuse go/image/color/Gray\nuse go/image/png\nuse go/os\nuse result\nexport fn main() { ignore(png.Encode(os.Stdout(), record { ColorModel : fn() { " + model + " }, Bounds : fn() { image.Rect(0, 0, 9, 9) }, At : fn(x, y) { Gray.new(0) } })) }\n"
	}
	made := func(src, want string) string {
		got, err := onGo(t, src)
		if err != nil {
			return "refused: " + err.Error()
		}
		if !strings.Contains(got, want) {
			return "no " + want + " in\n" + got
		}
		return ""
	}
	colour := picture("record { Convert : fn(c) { c } }")
	const kept = "&oroGenImageColorModelKept{"
	if why := made(colour, kept); why != "" {
		t.Error(why)
	}
	visitor := "use go/go/ast\nfn at(d ∈ 0..9) (ast.Visitor) { record { Visit : fn(n) { case n { 'none -> 'none; 'some(m) -> if d < 9 { 'some(at(d + 1)) } else { 'none } } } } }\n" +
		"export fn walk(n ∈ ast.Node) () { ast.Walk(at(0), n) }\n"
	if why := made(visitor, "= (GenAt((v0 + 1)))"); why != "" {
		t.Error(why)
	}
	if _, err := onGo(t, picture("record { Convert : fn(c) { c }, Name : fn() { 3 } }")); err == nil || !strings.Contains(err.Error(), "has no such method") {
		t.Errorf("a model with a method of no model's is %s", text(err))
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantAnswerIsNoObject = true
	defer func() { emit.PlantAnswerIsNoObject = false }()
	if made(colour, kept) == "" {
		t.Error("no object made of a record it answers, a picture's model is one still")
	}
}

func text(err error) string {
	if err == nil {
		return "none"
	}
	return err.Error()
}

// A MAKER'S CALL IS PRINTED FROM THE TEXT as the compiler printed it (ADR 0038), though its function's text calls itself.
func TestAMakersTextIsPrintedAgain(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	src, out, irf := filepath.Join("..", "..", "examples", "os", "orders.oro"), filepath.Join(dir, "orders.go"), filepath.Join(dir, "orders.ir")
	if err := compile(Options{Targets: "../../targets", Src: src, Target: "go", Out: out, Path: "../../lib", IR: irf, Package: "orders"}, func() {}); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(irf)
	if err != nil {
		t.Fatal(err)
	}
	again := func() string {
		p, err := ir.Read(string(b))
		if err != nil {
			t.Fatal(err)
		}
		tg, err := emit.LoadTarget("../../targets/go")
		if err != nil {
			t.Fatal(err)
		}
		if err := tg.Instances(p.Calls()); err != nil {
			return err.Error()
		}
		ir.RegisterProgram(tg, p)
		if err := ir.Verify(tg, p); err != nil {
			return err.Error()
		}
		tg.Printed().GoUnit = emit.GoUnitOf("")
		all := ""
		for _, f := range p.Funcs {
			c, err := golang.Func(tg, f)
			if err != nil {
				return err.Error()
			}
			all += c
		}
		return all
	}
	same := func() bool {
		i := strings.Index(string(want), "func GenHandler(")
		got := again()
		return i > 0 && strings.Contains(got, strings.TrimSpace(string(want[i:strings.Index(string(want), "func GenMain(")])))
	}
	if !same() {
		t.Errorf("printed from its text it is\n%s\nand was\n%s", again(), want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantMakerCalledAsLLVMs = true
	defer func() { ir.PlantMakerCalledAsLLVMs = false }()
	if same() {
		t.Error("its call spelled as LLVM's, it is printed the same still")
	}
}
