package build

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"net"
	"net/textproto"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// mailServer is one connection's end of RFC 5321, enough of it to record a transaction: it refuses each recipient in refused, and announces
// SIZE limit and AUTH PLAIN. No mail goes anywhere; it is a listener on 127.0.0.1.
type mailServer struct {
	refused      []string
	limit        int
	auth, from   string
	to           []string
	data         string
	quit         bool
	conversation []string
}

func (s *mailServer) serve(c net.Conn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	in := bufio.NewReader(c)
	fmt.Fprint(c, "220 here\r\n")
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSuffix(line, "\r\n")
		s.conversation = append(s.conversation, line)
		address := func() string { return line[strings.Index(line, "<")+1 : strings.Index(line, ">")] }
		switch verb, rest, _ := strings.Cut(line, " "); {
		case verb == "EHLO":
			fmt.Fprintf(c, "250-here\r\n250-SIZE %d\r\n250 AUTH PLAIN\r\n", s.limit)
		case verb == "AUTH":
			b, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(rest, "PLAIN "))
			s.auth = string(b)
			fmt.Fprint(c, "235 yes\r\n")
		case verb == "MAIL":
			s.from = address()
			fmt.Fprint(c, "250 yes\r\n")
		case verb == "RCPT" && slices.Contains(s.refused, address()):
			fmt.Fprint(c, "550 no such mailbox\r\n")
		case verb == "RCPT":
			s.to = append(s.to, address())
			fmt.Fprint(c, "250 yes\r\n")
		case verb == "DATA":
			fmt.Fprint(c, "354 go on\r\n")
			for {
				l, err := in.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				s.data += strings.TrimPrefix(l, ".") // a dot at a line's start is doubled
			}
			fmt.Fprint(c, "250 yes\r\n")
		case verb == "QUIT":
			s.quit = true
			fmt.Fprint(c, "221 bye\r\n")
			return
		default:
			fmt.Fprint(c, "502 what\r\n")
		}
	}
}

// examples/net/sendmail.oro GIVES A MESSAGE TO WHO THE SERVER TAKES (targets/go/net/smtp.oro; golib-net-2026-12-22): one recipient refused of
// three, none left, a message longer than announced and never sent, and a password to 127.0.0.1. The server is the test.
func TestSendmailReachesTheRecipientsTaken(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "sendmail.exe")
	if err := run("../../targets", "../../examples/net/sendmail.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	environ := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(strings.ToUpper(kv), "SMTP_") })
	send := func(s *mailServer, msg string, env []string, to ...string) (string, string, int) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		done := make(chan bool)
		go func() {
			defer close(done)
			if c, err := l.Accept(); err == nil {
				s.serve(c)
			}
		}()
		cmd := program(exe, append([]string{l.Addr().String(), "me@here.test"}, to...)...)
		cmd.Env, cmd.Stdin = append(slices.Clone(environ), env...), strings.NewReader(msg)
		var out, errs bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errs
		err = cmd.Run()
		l.Close()
		<-done
		status := 0
		if ee, ok := err.(*exec.ExitError); ok {
			status = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		return out.String(), errs.String(), status
	}
	msg := "Subject: a test\n\nhello\n.a line of a dot\n..\n"
	wire := strings.ReplaceAll(msg, "\n", "\r\n")

	s := &mailServer{refused: []string{"b@x.test"}, limit: 1000}
	out, errs, status := send(s, msg, nil, "a@x.test", "b@x.test", "c@x.test")
	if status != 1 || out != "sent to 2 of 3\n" || errs != "sendmail: b@x.test "+(&textproto.Error{Code: 550, Msg: "no such mailbox"}).Error()+"\n" {
		t.Errorf("one refused: status %d, %q and %q", status, out, errs)
	}
	if s.data != wire || s.from != "me@here.test" || !slices.Equal(s.to, []string{"a@x.test", "c@x.test"}) || !s.quit || s.auth != "" {
		t.Errorf("one refused: the server has %+v", s)
	}
	s = &mailServer{refused: []string{"b@x.test"}, limit: 1000}
	if out, _, status = send(s, msg, nil, "b@x.test"); status != 1 || out != "sent to 0 of 1\n" || s.data != "" || !s.quit {
		t.Errorf("all refused: status %d, %q, and the server has %+v", status, out, s)
	}
	s = &mailServer{limit: len(msg) - 1}
	if out, errs, status = send(s, msg, nil, "a@x.test"); status != 1 || out != "" || !strings.Contains(errs, "longer than the server takes") || s.from != "" {
		t.Errorf("too long: status %d, %q and %q, and the server has %+v", status, out, errs, s)
	}
	s = &mailServer{} // SIZE 0: no limit announced
	out, errs, status = send(s, msg, []string{"SMTP_USER=bob", "SMTP_PASSWORD=made here"}, "a@x.test")
	if status != 0 || out != "sent to 1 of 1\n" || errs != "" || s.auth != "\x00bob\x00made here" || s.data != wire {
		t.Errorf("authenticated: status %d, %q and %q, and the server has %+v", status, out, errs, s)
	}
	s = &mailServer{}
	if _, errs, status = send(s, msg, nil, "a@x.test>\r\nRCPT TO:<z@x.test"); status != 1 || len(s.to) != 0 {
		t.Errorf("a command in an address: status %d, %q, and the server has %+v", status, errs, s)
	}
}
