package main

import (
	"strconv"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/eval"
)

// A HOST'S STRING IS A TABLE OF BYTES (ADR 0190 item 3, emit/hostlaw.go): B* ≅
// Array(0..255), stated on the two conversions, so `where` over a string's
// bytes is one over a table. base64's alphabet, 64 distinct ASCII bytes, none
// '\n', '\r' or '=', is decided of a literal, of a table's string and of a rule's
// by evaluation, whose first false instance is the refusal's reason; a
// parameter's is its own `where`; and a string nothing is known of is refused.
// THE FAULTS: no law read, no formula evaluated, no rule read.
func TestAHostStringIsATableOfBytes(t *testing.T) {
	const ok = "./ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	prog := func(bind, arg string) string {
		return "use go\nuse go/fmt\nuse go/encoding/base64\nuse go/encoding/base64/Encoding\n\nexport fn main() {\n" + bind +
			"    fmt.Println(Encoding.EncodeToString(base64.NewEncoding(" + arg + "), alloc(array { 1, 2, 3 })))\n}\n"
	}
	lit := func(s string) string { return prog("", "\""+s+"\"") }
	const rule = "    a = alloc(array { E : k ∈ 0..63 })\n"
	accepted := []struct{ name, src, want string }{
		{"a literal", lit(ok), ".OGB"},
		{"a literal let-bound", prog("    s = \""+ok+"\"\n", "s"), ".OGB"},
		{"a table's string", prog(strings.Replace(rule, "E", "64 + k", 1), "go.string_of_bytes(a)"), "@PHC"},
		{"a table's string let-bound", prog(strings.Replace(rule, "E", "64 + k", 1)+"    s = go.string_of_bytes(a)\n", "s"), "@PHC"},
		{"a rule downwards", prog(strings.Replace(rule, "E", "127 - k", 1), "go.string_of_bytes(a)"), "\x7fow|"},
	}
	for _, c := range accepted {
		if out, err := runOn(t, c.src, "go"); err != nil || out != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, out, err, c.want)
		}
	}
	refused := []struct{ name, src, says string }{
		{"a byte twice", lit(strings.Replace(ok, "./", "..", 1)), "(0) != bytes_of_string(encoder)(1), which is false"},
		{"a byte twice, far apart", lit(strings.Replace(ok, "9", "/", 1)), "(1) != bytes_of_string(encoder)(63), which is false"},
		{"the padding", lit(strings.Replace(ok, "9", "=", 1)), "(63) != 61, which is false"},
		{"one short", lit(ok[:63]), "len(bytes_of_string(encoder)) == 64, which is false"},
		{"64 scalars, 65 bytes", lit(strings.Replace(ok, "9", "é", 1)), "len(bytes_of_string(encoder)) == 64, which is false"},
		{"64 bytes, past ASCII", lit(strings.Replace(ok, "89", "é", 1)), "(62) < 128, which is false"},
		{"a rule that repeats", prog(strings.Replace(rule, "E", "64 + k % 60", 1), "go.string_of_bytes(a)"), "(0) != bytes_of_string(encoder)(60), which is false"},
		{"a rule over '='", prog(strings.Replace(rule, "E", "60 + k", 1), "go.string_of_bytes(a)"), "(1) != 61, which is false"},
		{"a string nothing is known of", prog("", "fmt.Sprint(1)"), "does not follow"},
	}
	for _, c := range refused {
		why := c.says
		if useEval && strings.HasPrefix(c.name, "a rule") {
			// a rule's table does not fold at evaluation, and the decision does not search its instances: refused as not
			// following, its false instance unnamed (owed: the instance search where the evaluation leaves a ∀ open)
			why += "|NewEncoding requires len(bytes_of_string(go.string_of_bytes("
		}
		if _, err := buildAndRunNoExec(t, c.src, "go"); !says(err, why) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.name, c.says, err)
		}
	}
	// A DEFINITION'S OWN where is the alphabet's, and at a call it is owed
	const mk = `use go
use go/fmt
use go/encoding/base64
use go/encoding/base64/Encoding
fn mk(a ∈ Array(0..255)) (base64.Encoding)
    where len(a) == 64 && (∀ i ∈ 0..63 : a[i] < 128 && a[i] != 10 && a[i] != 13 && a[i] != 61) &&
        (∀ i ∈ 0..63 : ∀ j ∈ 0..i-1 : a[j] != a[i]) {
    base64.NewEncoding(go.string_of_bytes(a))
}
export fn main() {
    fmt.Println(Encoding.EncodeToString(mk(ARG), alloc(array { 1, 2, 3 })))
}
`
	bytes := make([]string, 64)
	for k := range bytes {
		bytes[k] = strconv.Itoa(64 + k)
	}
	if out, err := runOn(t, strings.Replace(mk, "ARG", "array { "+strings.Join(bytes, ", ")+" }", 1), "go"); err != nil || out != "@PHC" {
		t.Errorf("a definition's where: %q, %v; want @PHC", out, err)
	}
	bytes[5] = bytes[4]
	if _, err := buildAndRunNoExec(t, strings.Replace(mk, "ARG", "array { "+strings.Join(bytes, ", ")+" }", 1), "go"); err == nil {
		t.Error("a definition's where over a repeated byte should be refused at its call")
	}
	// THE LAWS THEMSELVES, on the host: b ∘ s = id over every byte, and b is
	// UTF-8 on a string of one, two, three and four bytes a scalar
	const laws = `use go
use go/fmt
export fn main() {
    a = alloc(array { k : k ∈ 0..255 })
    b = go.bytes_of_string(go.string_of_bytes(a))
    s = string_of(65) ++ string_of(233) ++ string_of(8364) ++ string_of(128578)
    u = go.bytes_of_string(s)
    fmt.Println(a == b, u == utf8_encode(s), len(u))
}
`
	if out, err := runOn(t, laws, "go"); err != nil || out != "true true 10" {
		t.Errorf("the isomorphism's laws: %q, %v; want true true 10", out, err)
	}

	func() { // the evaluator's: a false `where` said whole, its false instance unnamed
		defer newPath()()
		eval.PlantInstanceUnsaid = true
		defer func() { eval.PlantInstanceUnsaid = false }()
		if _, err := buildAndRunNoExec(t, refused[0].src, "go"); err == nil || strings.Contains(err.Error(), refused[0].says) {
			t.Errorf("eval.PlantInstanceUnsaid: want the call refused without its instance, got %v", err)
		}
	}()
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, fault := range []struct {
		name string
		on   *bool
		src  string
	}{
		{"no law read", &emit.PlantHostLawUnread, accepted[0].src},
		{"no formula evaluated", &core.PlantFormulaUnevaluated, accepted[2].src}, // a literal is the logic's too
		{"no rule read", &emit.PlantRuleOpaque, accepted[2].src},
	} {
		*fault.on = true
		_, err := buildAndRunNoExec(t, fault.src, "go")
		*fault.on = false
		if err == nil || !strings.Contains(err.Error(), "does not follow") {
			t.Errorf("%s: the fault seen is a correct alphabet refused, got %v", fault.name, err)
		}
	}
}
