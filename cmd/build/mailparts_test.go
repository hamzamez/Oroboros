package build

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"mime"
	"mime/multipart"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
)

// partsOf is what parts writes of a message, by Go's own recursion.
func partsOf(place string, h textproto.MIMEHeader, r io.Reader, out *strings.Builder) error {
	part, _ := r.(*multipart.Part)
	t, params := "text/plain", map[string]string(nil)
	if s := h.Get("Content-Type"); s != "" {
		if t, params, _ = mime.ParseMediaType(s); t == "" {
			t = "?"
		}
	}
	if b := params["boundary"]; b != "" && strings.HasPrefix(t, "multipart/") {
		if place != "" {
			fmt.Fprintf(out, "%s\t%s\n", place, t)
			place += "."
		}
		mr := multipart.NewReader(r, b)
		for i := 1; ; i++ {
			p, err := mr.NextPart()
			if err == io.EOF {
				return nil
			} else if err != nil {
				return err
			}
			if err := partsOf(fmt.Sprint(place, i), p.Header, p, out); err != nil {
				return err
			}
		}
	}
	if strings.EqualFold(h.Get("Content-Transfer-Encoding"), "base64") {
		r = base64.NewDecoder(base64.StdEncoding, r)
	}
	n, err := io.Copy(io.Discard, r)
	name := ""
	if part != nil {
		name = part.FileName()
	}
	if place == "" {
		place = "1"
	}
	fmt.Fprintf(out, "%s\t%s\t%d\t%s\n", place, t, n, name)
	return err
}

// examples/mail/parts.oro READS A MESSAGE'S TREE OF PARTS with a stack of its readers and no recursion (golib-text-2026-12-22): the lines are those of Go's
// recursion, and a message cut inside a part, a bad base64 and a nest too deep are said.
func TestPartsReadsAMessagesTree(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "mail/parts.oro")
	tree := "MIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=\"a b\"\r\n\r\npreamble\r\n--a b\r\nContent-Type: Multipart/Alternative; BOUNDARY=c\r\n\r\n" +
		"--c\r\n\r\nplain\r\n--c\r\nContent-Type: text/html\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n<b>=C3=A9</b>=\r\nx\r\n--c--\r\nafter\r\n" +
		"--a b\r\nContent-Type: image/png; name=x\r\nContent-Transfer-Encoding: BASE64\r\nContent-Disposition: attachment; filename=\"dir/p.png\"\r\n\r\naGVs\r\nbG8=\r\n--a b\r\nContent-Type: ;\r\n\r\n\r\n--a b--\r\n"
	head := func(b string) string { return "Content-Type: multipart/mixed; boundary=" + b + "\r\n\r\n" }
	deep := "" // each message's only part is the next
	for i := range 40 {
		deep += head(fmt.Sprint("b", i)) + fmt.Sprintf("--b%d\r\n", i)
	}
	for _, c := range []struct {
		in, says string
	}{
		{tree, ""},
		{"Subject: none\r\n\r\nthe text\r\n", ""},
		{"Content-Transfer-Encoding: base64\r\n\r\naGVsbG8=\r\n", ""},
		{head("x") + "--x--\r\n", ""},
		{head("x") + "--x\r\n\r\ncut", "unexpected EOF"},
		{"Content-Transfer-Encoding: base64\r\n\r\naGVs*bG8=\r\n", "illegal base64"},
	} {
		m, err := mail.ReadMessage(strings.NewReader(c.in))
		if err != nil {
			t.Fatal(err)
		}
		var want strings.Builder
		err = partsOf("", textproto.MIMEHeader(m.Header), m.Body, &want)
		status := 0
		if err != nil {
			status = 1
		}
		if out, says, code := ranOver(t, exe, c.in); out != want.String() || code != status || !strings.Contains(says, c.says) || (says == "") != (c.says == "") {
			t.Errorf("%.80q: status %d, %q, want %d, %q (%v)\n%s\nwant\n%s", c.in, code, says, status, c.says, err, out, want.String())
		}
	}
	if out, says, code := ranOver(t, exe, deep); code != 1 || !strings.Contains(says, "nested too deep") || strings.Count(out, "\n") != 32 {
		t.Errorf("40 messages in one another: status %d, %q, %d lines", code, says, strings.Count(out, "\n"))
	}
	if _, says, code := ranOver(t, exe, "no header"); code != 1 || says == "" {
		t.Errorf("no message: status %d, %q", code, says)
	}
}

// examples/mail/attach.oro WRITES A MESSAGE GO READS BACK: the text and every file's bytes, the names, the addresses and the subject; every line ASCII and short.
func TestAttachWritesAMessageGoReads(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "mail/attach.oro")
	r := rand.New(rand.NewPCG(1, 2))
	files := map[string][]byte{"empty": nil, "57.bin": nil, "tablé \"x\".csv": []byte("a,b\r\n--boundary\r\n"), "big.bin": nil}
	files["57.bin"], files["big.bin"] = make([]byte, 57), make([]byte, 100001)
	for _, n := range []string{"57.bin", "big.bin"} {
		for i := range files[n] {
			files[n][i] = byte(r.Uint32())
		}
	}
	names := []string{"empty", "57.bin", "big.bin"} // a quote is no character of a Windows name, so the fourth is written without
	files["tablé x.csv"] = files["tablé \"x\".csv"]
	names = append(names, "tablé x.csv")
	args := []string{"Ana Ruiz <a@x.org>", "\"é, B\" <b@y.org>", "The plâns\r\nBcc: c@z.org"}
	for _, n := range names {
		args = append(args, fileOf(t, n, string(files[n])))
	}
	text := "a = b é\n.\nFrom here\n" + strings.Repeat("long ", 300) + "\n"
	out, says, code := ranOver(t, exe, text, args...)
	if code != 0 || says != "" {
		t.Fatalf("status %d, %q", code, says)
	}
	for i, l := range strings.SplitAfter(out, "\r\n") {
		if len(l) > 200 || strings.IndexFunc(l, func(r rune) bool { return r > 126 }) >= 0 {
			t.Errorf("line %d is long or not ASCII: %.90q", i+1, l)
		}
	}
	m, err := mail.ReadMessage(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Header) != 6 || m.Header.Get("Bcc") != "" {
		t.Errorf("the header is %v, want six fields and none of the subject's lines", m.Header)
	}
	if s, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject")); s != args[2] || err != nil {
		t.Errorf("the subject is %q (%v), want %q", s, err, args[2])
	}
	if to, err := m.Header.AddressList("To"); err != nil || len(to) != 1 || to[0].Name != "é, B" || to[0].Address != "b@y.org" {
		t.Errorf("to %v (%v)", to, err)
	}
	if _, err := m.Header.Date(); err != nil {
		t.Error(err)
	}
	_, params, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	mr := multipart.NewReader(m.Body, params["boundary"])
	for i := range len(names) + 1 {
		p, err := mr.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		var body io.Reader = p
		want, name := []byte(strings.ReplaceAll(text, "\n", "\r\n")), ""
		if i > 0 {
			body, want, name = base64.NewDecoder(base64.StdEncoding, p), files[names[i-1]], names[i-1]
		}
		got, err := io.ReadAll(body)
		if err != nil || !bytes.Equal(got, want) || p.FileName() != name {
			t.Errorf("part %d: %d bytes named %q (%v), want %d named %q", i+1, len(got), p.FileName(), err, len(want), name)
		}
	}
	if _, err := mr.NextPart(); !errors.Is(err, io.EOF) {
		t.Errorf("after the last part: %v", err)
	}
	if out, says, code := ranOver(t, exe, "x", "nobody", "b@y.org", "s"); out != "" || code != 1 || !strings.Contains(says, "mail:") {
		t.Errorf("an address that is none: status %d, %q, wrote %q", code, says, out)
	}
	if _, says, code := ranOver(t, exe, "x", "a@x.org", "b@y.org", "s", args[3]+".none"); code != 1 || says == "" {
		t.Errorf("a file that is not there: status %d, %q", code, says)
	}
}
