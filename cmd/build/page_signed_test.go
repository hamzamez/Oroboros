package build

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

// A MESSAGE'S SIGNATURE CHECKED BY THE BROWSER'S CRYPTOGRAPHY, IN A PAGE (examples/page/signed.oro): what Go signs is signed, in either case of its digits and after sha256=, and with a letter changed in any of the three it is not. The
// secrets are the test's own.
func TestSignedInABrowser(t *testing.T) {
	t.Parallel()
	sign := func(message, secret string) string {
		m := hmac.New(sha256.New, []byte(secret))
		m.Write([]byte(message))
		return hex.EncodeToString(m.Sum(nil))
	}
	const message, secret, no, yes, digits = "{\"paid\": 12}\né€𝄞", "a test's secrét", "not signed with this secret", "signed with this secret", "a signature is 64 digits"
	right := sign(message, secret)
	wrong := strings.Repeat("0", 64)
	cases := [][4]string{
		{message, secret, right, yes}, {message, secret, " sha256=" + strings.ToUpper(right) + "\n", yes}, {"", "k", sign("", "k"), yes}, {message, strings.Repeat("long", 50), sign(message, strings.Repeat("long", 50)), yes},
		{message + " ", secret, right, no}, {message, secret + " ", right, no}, {message, secret, wrong, no},
		{message, secret, right[1:], digits}, {message, secret, right[2:], digits}, {message, secret, "g" + right[1:], digits}, {message, secret, "", digits}, {message, "", right, "a secret has a letter"},
	}
	asked, _ := json.Marshal(cases)
	page := inChrome(t, "signed", `const id = n => document.getElementById(n), out = [];
for (const [m, k, s, want] of `+string(asked)+`) {
	id("message").value = m; id("secret").value = k; id("signature").value = s; id("answer").textContent = ""; id("check").click();
	for (let i = 0; i < 1000 && id("answer").textContent === ""; i++) await new Promise(r => setTimeout(r, 1));
	out.push(id("answer").textContent === want ? "right" : id("answer").textContent + " of " + s);
}
const p = document.createElement("pre"); p.textContent = "[" + out.join(";") + "]"; document.body.append(p)`, nil)
	has(t, page, "["+strings.TrimSuffix(strings.Repeat("right;", len(cases)), ";")+"]")
}
