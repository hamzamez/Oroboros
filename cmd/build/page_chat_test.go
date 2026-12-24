package build

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"sync"
	"testing"
)

// room is a chat's server, a WebSocket (RFC 6455) as far as this test needs: texts of one frame below 65,536 octets. What one says all hear; a frame of the client's own end, or "leave", ends that one's line.
type room struct {
	sync.Mutex
	in map[net.Conn]bool
}

func (m *room) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	c, rw, err := w.(http.Hijacker).Hijack()
	if err != nil {
		return
	}
	defer c.Close()
	io.WriteString(c, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+base64.StdEncoding.EncodeToString(key[:])+"\r\n\r\n")
	m.Lock()
	m.in[c] = true
	m.Unlock()
	defer func() { m.Lock(); delete(m.in, c); m.Unlock() }()
	for {
		s, ok := frame(rw.Reader)
		if !ok || s == "leave" {
			return
		}
		head := []byte{0x81, byte(len(s))}
		if len(s) > 125 {
			head = []byte{0x81, 126, byte(len(s) >> 8), byte(len(s))}
		}
		m.Lock()
		for to := range m.in {
			to.Write(append(head[:len(head):len(head)], s...))
		}
		m.Unlock()
	}
}

// frame is the text of the client's next frame, unmasked, or none where it is no text.
func frame(r *bufio.Reader) (string, bool) {
	h := make([]byte, 2)
	if _, err := io.ReadFull(r, h); err != nil || h[0] != 0x81 {
		return "", false
	}
	n := int(h[1] & 127)
	if n == 126 {
		if _, err := io.ReadFull(r, h); err != nil {
			return "", false
		}
		n = int(h[0])<<8 | int(h[1])
	}
	b := make([]byte, 4+n)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", false
	}
	for i := range n {
		b[4+i] ^= b[i&3]
	}
	return string(b[4:]), true
}

// A CHAT OVER A WEBSOCKET, IN A PAGE (examples/page/chat.oro): two in a room see the same lines in one order, a line written while away stays in its box, and who is put out joins again and hears each line once.
func TestChatInABrowser(t *testing.T) {
	t.Parallel()
	const talk = `const id = (n, d = document) => d.getElementById(n), list = (d = document) => [...d.querySelectorAll("#said li")].map(e => e.textContent).join("|");
const until = async f => { for (let i = 0; i < 100 && !f(); i++) { await fetch("/pause"); await new Promise(r => setTimeout(r, 100)) } };
const say = (s, d = document) => { id("text", d).value = s; id("say", d).requestSubmit() };
const out = [], f = document.createElement("iframe"); f.src = "/other"; document.body.append(f); await new Promise(r => f.onload = r); const other = f.contentDocument, long = "y".repeat(300);
await until(() => id("state").textContent === "in the room" && id("state", other).textContent === "in the room");
say("hello <b>é"); await until(() => list(other) !== ""); say(long, other); await until(() => list().endsWith("y") && list(other).endsWith("y")); out.push(list().replace(long, "long"), list() === list(other));
say("leave"); await until(() => id("state").textContent.startsWith("away")); out.push(id("state").textContent); say("kept"); out.push(id("text").value);
await until(() => id("state").textContent === "in the room"); id("say").requestSubmit(); await until(() => list().endsWith("kept") && list(other).endsWith("kept")); out.push(list(other).split("|").slice(2).join("|"), id("text").value);
const p = document.createElement("pre"); p.textContent = "[" + out.join(";") + "]"; document.body.append(p)`
	const other = `<!doctype html><p id="state"></p><ul id="said"></ul><form id="say"><input id="text"></form><script type="module" src="chat.mjs"></script>`
	has(t, inChrome(t, "chat", talk, map[string]http.HandlerFunc{
		"/room":  (&room{in: map[net.Conn]bool{}}).ServeHTTP,
		"/other": func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(other)) },
		"/pause": pause,
	}), "[hello &lt;b&gt;é|long;true;away, joining again in 1 s;kept;kept;]")
}
