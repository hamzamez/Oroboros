package stdlib

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"os"
	"os/exec"
	"sync"

	"github.com/hamzamez/oroboros/emit"
)

// THREE FORMS OF THE HOST THE CHECK OF HAND DECLARATIONS READS (golib-encoding-2026-12-22), each a function of its own, called by one line of the reader it completes.

// A METHOD THAT ANSWERS A SEQUENCE, `func (p Pointer) Tokens() iter.Seq[string]`, is the method applied to its receiver and arguments and then to the yield, as a function's is
// (seqs_test.go): its template is `${self}.Tokens()(${yield})`. The manifest's line `method (Pointer) Tokens() iter.Seq[string]` is the host's account of it.
//
// PlantMethodSeqUnchecked accepts any declaration of one.
var PlantMethodSeqUnchecked bool

type methodSeq struct {
	recv string // "Pointer", "*T"
	goSig
}

var (
	methodSeqOnce sync.Once
	methodSeqAll  map[string]methodSeq // "encoding/json/jsontext/Pointer.Tokens"
)

func methodSeqs() map[string]methodSeq {
	methodSeqOnce.Do(func() {
		methodSeqAll = map[string]methodSeq{}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			return
		}
		files, _ := filepath.Glob(filepath.Join(strings.TrimSpace(string(out)), "api", "go1*.txt"))
		line := regexp.MustCompile(`(?m)^pkg ([^, ]+), method \((\*?)(\w+)\) (\w+)(\(.*?\) iter\.Seq\[[^\]]*\])( #\d+)?\r?$`)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, m := range line.FindAllStringSubmatch(string(b), -1) {
				args, res := splitSig(m[5])
				methodSeqAll[m[1]+"/"+m[3]+"."+m[4]] = methodSeq{m[2] + m[3], goSig{args, res}}
			}
		}
	})
	return methodSeqAll
}

// agreeMethodSeq checks a method's sequence, module its type's ("go/encoding/json/jsontext/Pointer"); the second result is whether the host has such a method.
func agreeMethodSeq(module, name string, h emit.Prim, hres func(string) string) (error, bool) {
	at := strings.TrimPrefix(module, "go/")
	sig, ok := methodSeqs()[at+"."+name]
	if !ok {
		return nil, false
	}
	if PlantMethodSeqUnchecked {
		return nil, true
	}
	base := goName(strings.TrimSuffix(at, "/"+pathBase(at)))
	params := []string{goToHandIn(base, sig.recv)}
	for _, a := range topList(sig.args) {
		params = append(params, goToHandIn(base, a))
	}
	if len(h.Args) != len(params)+1 {
		return fmt.Errorf("%s takes %d argument(s) and a yield by hand, and %d on the host", name, len(h.Args)-1, len(params)), true
	}
	var holes []string
	for i, want := range params {
		if hres(h.Args[i]) != want {
			return fmt.Errorf("%s: argument %d is %q by hand and %q on the host", name, i+1, h.Args[i], want), true
		}
		if i > 0 {
			holes = append(holes, fmt.Sprintf("%%%d", i+1))
		}
	}
	if want := fmt.Sprintf("%%1.%s(%s)(%%%d)", name, strings.Join(holes, ", "), len(h.Args)); numbered(h.Form) != want {
		return fmt.Errorf("%s: the template %q is not %s", name, h.Form, want), true
	}
	if h.Kind != "stmt" {
		return fmt.Errorf("%s: a sequence's application has no result, and is declared %s", name, h.Kind), true
	}
	want := goToHandIn(base, strings.TrimSuffix(strings.TrimPrefix(sig.results, "iter.Seq["), "]"))
	q := strings.TrimPrefix(h.Args[len(h.Args)-1], emit.CallbackPrefix)
	d, c, ok := goHand.CallbackDecl(q)
	if !ok || len(d.Params) != 1 || hres(d.Params[0]) != want || d.Result != "bool" || !c.Ordered {
		return fmt.Errorf("%s: the yield's claim %s is not (v ∈ %s) (Bool) ordered", name, q, want), true
	}
	return nil, true
}

func TestAMethodsSequenceIsItsApplication(t *testing.T) {
	manifestSigs()
	id := realization(goHand)
	const module = "go/encoding/json/jsontext/Pointer"
	yield := goHand.Prims.At("go/strings.Lines").Args[1]
	good := emit.Prim{Kind: "stmt", Form: "%s.Tokens()(%s)", Args: []string{"jsontext.Pointer", yield}}
	refused := func(change func(p *emit.Prim)) bool {
		p := good
		p.Args = append([]string(nil), good.Args...)
		change(&p)
		err, is := agreeMethodSeq(module, "Tokens", p, id)
		return !is || err != nil
	}
	if refused(func(p *emit.Prim) {}) {
		t.Fatalf("Pointer.Tokens as declared is refused: %+v", good)
	}
	if _, is := agreeMethodSeq(module, "Parent", good, id); is {
		t.Error("Pointer.Parent, which answers no sequence, is read as one")
	}
	another := map[string]func(p *emit.Prim){
		"a yield of another element":     func(p *emit.Prim) { p.Args[1] = goHand.Prims.At("go/bytes.Lines").Args[1] },
		"another method":                 func(p *emit.Prim) { p.Form = strings.ReplaceAll(p.Form, "Tokens", "Parts") },
		"another receiver":               func(p *emit.Prim) { p.Args[0] = "string" },
		"a sequence declared as a value": func(p *emit.Prim) { p.Kind = "expr" },
	}
	for what, change := range another {
		if !refused(change) {
			t.Errorf("%s was accepted", what)
		}
	}
	PlantMethodSeqUnchecked = true
	defer func() { PlantMethodSeqUnchecked = false }()
	for what, change := range another {
		if refused(change) {
			t.Errorf("unchecked, %s is still refused: the test cannot see the fault", what)
		}
	}
}

// A POINTER TO ANOTHER PACKAGE'S TYPE, `*jsontext.Encoder` in v2.MarshalEncode, is that type's name as the manifest writes it, as the type itself is (goToHand). It was "unreadable", so no hand
// declaration of a function that takes one agreed.
//
// PlantForeignPointerAny reads every such pointer as one.
var PlantForeignPointerAny bool

var reForeignPointer = regexp.MustCompile(`^\*\w+\.\w+$`)

func foreignPointer(t string) (string, bool) {
	if !reForeignPointer.MatchString(t) {
		return "", false
	}
	if PlantForeignPointerAny {
		return "*bytes.Buffer", true
	}
	return t, true
}

func TestAPointerToAnotherPackagesTypeIsRead(t *testing.T) {
	manifestSigs()
	same := func(s string) string { return s }
	taken := func(ptr string) bool {
		host := emit.Prim{Form: "p.F(", Args: []string{goToHandIn("p", "*jsontext.Encoder"), "any", "array jsonopts.Options"}, Result: "error"}
		hand := emit.Prim{Form: "p.F(%s, %s, %s...)", Args: []string{ptr, "any", "array jsontext.Options"}, Result: "error"}
		return agreeOne(goHand.Word, "F", hand, host, same, same, nil) == nil
	}
	if !taken("*jsontext.Encoder") {
		t.Error("*jsontext.Encoder is refused for itself")
	}
	if taken("*jsontext.Decoder") || taken("jsontext.Encoder") || taken("*bytes.Buffer") {
		t.Error("a third type is taken for *jsontext.Encoder")
	}
	PlantForeignPointerAny = true
	defer func() { PlantForeignPointerAny = false }()
	if !taken("*bytes.Buffer") {
		t.Error("with every pointer read as one, a third type is still refused: the test cannot see the fault")
	}
}
