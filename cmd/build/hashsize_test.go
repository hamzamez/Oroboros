package build

import (
	"strings"
	"testing"
)

// A HASH'S SIZE IS A SPEC OF IT (ADR 0256 item 4): Sum appends size(h) bytes, Size answers it, and each constructor states it of what it
// makes, an HMAC its hash's. Size is of the object's name, not of its state, so a Write or a Sum between leaves it known: totp's
// check that an HMAC-SHA1 answers 20 bytes is a proof. The last byte of each digest is proven a read, and the one after refused.
func TestADigestsSizeIsItsConstructors(t *testing.T) {
	t.Parallel()
	const src = "use go\nuse go/hash/Hash as h\nuse go/crypto/hmac\nuse go/crypto/sha1\nuse go/crypto/sha512\nuse go/crypto/md5\nuse io\n\n" +
		"export fn main() {\n    a = hmac.New(sha1.NewFunc(), utf8_encode(\"key\"))\n    b = sha512.New384()\n    c = md5.New()\n" +
		"    ignore(h.Write(a, utf8_encode(\"abc\")))\n" +
		"    x = { var p := utf8_encode(\"\"); h.Sum(a, p); p }\n    y = { var p := utf8_encode(\"\"); h.Sum(b, p); p }\n" +
		"    z = { var p := utf8_encode(\"\"); h.Sum(c, p); p }\n    io.print_int(x[LAST] + y[47] + z[15])\n}\n"
	if _, err := buildOnly(t, strings.Replace(src, "LAST", "19", 1), "go"); err != nil {
		t.Errorf("each digest read at its last byte: %v", err)
	}
	const want = "x[20] is an indexing, and 20 < len(x) is false here"
	if _, err := buildOnly(t, strings.Replace(src, "LAST", "20", 1), "go"); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("an HMAC-SHA1 read at byte 20: %v; want %q", err, want)
	}
}
