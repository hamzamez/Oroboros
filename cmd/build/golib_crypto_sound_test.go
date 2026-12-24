package build

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"hash"
	"testing"
)

// WHAT A DECLARATION OF GO'S SAYS OF ITS CALL IS SO: two names filled from one share nothing, a call that fails gives an error and no number, one object is one object, a file that overlaps
// another is refused and not a crash, an index read again leaves the table it was made of, and a digest of a line outlives the line.
func TestWhatGosCryptoAndToolsDeclarationsSayIsSo(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-crypto/sound.oro")("one two\nthree\n")
	d := []byte("one two")
	want := "A B C\nA B C FIRST\nA B C SECOND\n" +
		"no signature\ntrue\nno key\ntrue\n" +
		"no order\nPackageVar\n" +
		"true\nfalse\n511\n" +
		"2\nbanana\n" +
		fmt.Sprintf("%x %x %x %x\n", md5.Sum(d), sha1.Sum(d), sha256.Sum256(d), sha512.Sum512(d))
	for _, h := range []func() hash.Hash{sha512.New, sha512.New384} {
		m := hmac.New(h, []byte("key"))
		m.Write([]byte("text"))
		want += fmt.Sprintf("%x\n", m.Sum(nil))
	}
	sameLines(t, got, want)
}
