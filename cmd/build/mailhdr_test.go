package build

import (
	"bytes"
	"fmt"
	"math/rand"
	"mime"
	"net/mail"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// mailhdr (examples/mail/mailhdr.oro) WRITES A HEADER IN ONE FORM: random messages of a fresh seed, each address written one of
// several ways (a quoted name, a bare one, a name in an encoded word, an addr-spec alone), the subject plain or an encoded word, the
// date in some zone, against what Go's net/mail and mime make of them; and its addresses read again are written as they are,
// String ∘ Parse idempotent. An address that is none is said, the status 1.
func TestMailhdrWritesAHeaderInOneForm(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "mailhdr.exe")
	if err := run("../../targets", "../../examples/mail/mailhdr.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	do := func(in string) (string, string, int) {
		c := exec.Command(exe)
		c.Stdin = strings.NewReader(in)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	pick := func(xs ...string) string { return xs[r.Intn(len(xs))] }
	address := func() string {
		user := pick("ann", "bob", "c.d", "e+f")
		at := user + "@" + pick("x.org", "y.example", "z.net")
		switch r.Intn(4) {
		case 0:
			return at
		case 1:
			return pick("Ann", "Bob Lee") + " <" + at + ">"
		case 2:
			return `"` + pick("Lee, Bob", "A. B.", "Ann") + `" <` + at + ">"
		}
		return mime.QEncoding.Encode("utf-8", pick("Café", "Jürgen", "Zoë")) + " <" + at + ">"
	}
	list := func() string {
		var xs []string
		for i := 0; i <= r.Intn(3); i++ {
			xs = append(xs, address())
		}
		return strings.Join(xs, ", ")
	}
	for round := 0; round < 12; round++ {
		var msg, want strings.Builder
		for _, key := range []string{"From", "To", "Cc"} {
			if key != "From" && r.Intn(3) == 0 {
				continue
			}
			l := list()
			fmt.Fprintf(&msg, "%s: %s\r\n", key, l)
			as, err := mail.ParseAddressList(l)
			if err != nil {
				t.Fatalf("seed %d: the test wrote no address list: %q: %v", seed, l, err)
			}
			var ss []string
			for _, a := range as {
				ss = append(ss, a.String())
			}
			fmt.Fprintf(&want, "%s: %s\n", key, strings.Join(ss, ", "))
		}
		subject := pick("plain words", "Grüße", "a, b; c")
		written := subject
		if r.Intn(2) == 0 {
			written = mime.QEncoding.Encode("utf-8", subject)
		}
		fmt.Fprintf(&msg, "Subject: %s\r\n", written)
		fmt.Fprintf(&want, "Subject: %s\n", subject)
		when := time.Date(2026, time.Month(1+r.Intn(12)), 1+r.Intn(28), r.Intn(24), r.Intn(60), 0, 0, time.FixedZone("", 3600*(r.Intn(25)-12)))
		fmt.Fprintf(&msg, "Date: %s\r\n\r\n", when.Format(time.RFC1123Z))
		fmt.Fprintf(&want, "Date: %s\n", when.UTC().Format(time.RFC3339))
		body := strings.Repeat("x", r.Intn(40))
		msg.WriteString(body)
		fmt.Fprintf(&want, "Body: %d bytes\n", len(body))
		got, said, status := do(msg.String())
		if got != want.String() || status != 0 {
			t.Fatalf("seed %d: %q gives %q (status %d, %q); want %q", seed, msg.String(), got, status, said, want.String())
		}
		// the addresses it wrote, read again, are written as they are
		var again strings.Builder
		for _, l := range strings.Split(got, "\n") {
			if strings.HasPrefix(l, "From:") || strings.HasPrefix(l, "To:") || strings.HasPrefix(l, "Cc:") {
				again.WriteString(l + "\r\n")
			}
		}
		got2, _, _ := do(again.String() + "\r\n")
		if strings.ReplaceAll(again.String(), "\r", "") != got2[:strings.Index(got2, "Subject:")] {
			t.Fatalf("seed %d: written again, %q is %q", seed, again.String(), got2)
		}
	}
	if got, said, status := do("From: ann@x.org\r\nTo: bob@@y\r\n\r\n"); status != 1 || !strings.Contains(said, "To") || !strings.HasPrefix(got, "From: <ann@x.org>\n") {
		t.Errorf("an address that is none: %q, %q, status %d", got, said, status)
	}
}
