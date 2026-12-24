package build

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

// A TEXT'S HASH BY THE BROWSER'S CRYPTOGRAPHY, IN A PAGE (examples/page/hash.oro): the 64 digits are Go's for each text, the empty one, one past a block and letters of two, three and four octets among them; and of two texts typed at once the last one's is shown.
func TestHashInABrowser(t *testing.T) {
	t.Parallel()
	texts := []string{"abc", "", "a", "é€𝄞\n", strings.Repeat("a long text, ", 1000)}
	var want []string
	for _, s := range texts {
		h := sha256.Sum256([]byte(s))
		want = append(want, hex.EncodeToString(h[:]))
	}
	want = append(want, want[2])
	asked, _ := json.Marshal(texts)
	page := inChrome(t, "hash", `const id = n => document.getElementById(n), out = [], type = s => { id("text").value = s; id("text").dispatchEvent(new Event("input")) };
const said = async () => { while (id("hash").textContent === "") await fetch("/"); return id("hash").textContent };
for (const s of `+string(asked)+`) { id("hash").textContent = ""; type(s); out.push(await said()) }
id("hash").textContent = ""; type("x".repeat(1000000)); type("a"); await said(); for (let i = 0; i < 20; i++) await fetch("/"); out.push(await said());
const p = document.createElement("pre"); p.textContent = "[" + out.join(";") + "]"; document.body.append(p)`, nil)
	has(t, page, "["+strings.Join(want, ";")+"]")
}
