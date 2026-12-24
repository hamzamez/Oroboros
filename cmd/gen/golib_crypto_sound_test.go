package gen

import (
	"strings"
	"testing"
)

// A CALL GO PANICS OF IS REFUSED, and beside it the one that is right, asked first where nothing proves it.
func TestACallGoPanicsOfIsRefused(t *testing.T) {
	t.Parallel()
	const use = `use go
use go/crypto/tls
use go/crypto/tls/ConnectionState as state
use go/go/doc/comment
use go/go/doc/comment/Printer
use go/go/token
use go/go/token/FileSet
use go/go/types/VarKind
use result

`
	const right = `export fn key(s ∈ tls.ConnectionState, label ∈ go.bytestring, n ∈ int64) (int64) {
    b = go.bytes_of_string(label)
    if state.HandshakeComplete(s) && 0 <= n && n <= 8160 && len(b) <= 249 {
        case state.keyingMaterial(s, label, utf8_encode(""), n) { result.'ok(k) -> len(k); result.'err(e) -> -1 }
    } else { -2 }
}
export fn file(base ∈ int64) (int64) {
    s = token.NewFileSet()
    if 1 <= base && base <= 2^62 { ignore(FileSet.AddFile(s, "f", base, 10)); FileSet.Base(s) } else { -1 }
}
export fn level(n ∈ 0..6) () { ignore(Printer.setHeadingLevel(comment.newPrinter(), n)) }
export fn kind(k ∈ 0..255) (go.bytestring) { VarKind.String(k) }
`
	if _, err := genGo(t, use+right); err != nil {
		t.Errorf("the right calls: %v", err)
	}
	for _, c := range []struct{ name, body, why string }{
		{"a length past 255 digests", `export fn f(s ∈ tls.ConnectionState) (Bool) {
    state.HandshakeComplete(s) && (case state.keyingMaterial(s, "label", utf8_encode(""), 100000) { result.'ok(k) -> true; result.'err(e) -> false })
}
`, "100000 <= 8160"},
		{"a label of any length", `export fn f(s ∈ tls.ConnectionState, label ∈ go.bytestring) (Bool) {
    state.HandshakeComplete(s) && (case state.keyingMaterial(s, label, utf8_encode(""), 32) { result.'ok(k) -> true; result.'err(e) -> false })
}
`, "len(go.bytes_of_string(label)) <= 249"},
		{"a base near the last", `export fn f(base ∈ int64) () { s = token.NewFileSet(); if 1 <= base { ignore(FileSet.AddFile(s, "f", base, 10)) } }
`, "base <= 4611686018427387904"},
		{"a heading of 2^62", `export fn f() () { ignore(Printer.setHeadingLevel(comment.newPrinter(), 2^62)) }
`, "x <= 1073741824"},
		{"a kind past a byte", `export fn f(k ∈ 0..256) (go.bytestring) { VarKind.String(k) }
`, "k <= 255"},
	} {
		if _, err := genGo(t, use+c.body); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v; want a refusal that says %q", c.name, err, c.why)
		}
	}
}
