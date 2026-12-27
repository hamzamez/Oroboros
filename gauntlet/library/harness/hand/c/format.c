// format by hand, each step from a text to a text in a table of its own, as the library's are, and each written into bytes: a number's digits,
// commas between each three, blanks before them (oro/format.oro).
#include "bench.h"

typedef struct { char *s; int64_t n; } text;

static text copied(const char *s, int64_t m) {
	text t = {room(m), m};
	memcpy(t.s, s, m);
	return t;
}

static text decimal(int64_t x) {
	char b[20];
	int i = 20;
	do b[--i] = (char)('0' + x % 10); while (x /= 10);
	return copied(b + i, 20 - i);
}

static bool digit(char c) { return '0' <= c && c <= '9'; }

// a numeral with a comma between each three of its digits before the point; what is no numeral is itself
static text grouped(text s) {
	int64_t a = s.n > 0 && s.s[0] == '-', e = a, k = 0;
	while (e < s.n && digit(s.s[e])) e++;
	if (e == a || (e < s.n && s.s[e] != '.')) return copied(s.s, s.n);
	for (int64_t i = e + 1; i < s.n; i++) if (!digit(s.s[i])) return copied(s.s, s.n);
	text t = {room(s.n + (e - a) / 3), 0};
	for (int64_t i = 0; i < s.n; i++) {
		if (i > a && i < e && (e - i) % 3 == 0) t.s[k++] = ',';
		t.s[k++] = s.s[i];
	}
	t.n = k;
	return t;
}

static text right(text s, int64_t w) {
	int64_t m = 0;
	for (int64_t i = 0; i < s.n; i++) m += (s.s[i] & 0xc0) != 0x80;
	int64_t blanks = m < w ? w - m : 0;
	text t = {room(blanks + s.n), blanks + s.n};
	memset(t.s, ' ', blanks);
	memcpy(t.s + blanks, s.s, s.n);
	return t;
}

static text base16(int64_t x) {
	char b[16];
	int i = 16;
	do b[--i] = "0123456789abcdef"[x % 16]; while (x /= 16);
	return copied(b + i, 16 - i);
}

static void setup(void) {}

static int64_t work(int64_t r) {
	int64_t s = 1 + r % 1000, a = 0;
	for (int64_t i = 0; i < n; i++) {
		s = next(s);
		text z = decimal(s), d = grouped(z), g = right(d, 14), h = base16(s);
		a = MOD31(a * 3 + g.n + g.s[g.n - 5] + h.n + h.s[0]);
		free(z.s), free(d.s), free(g.s), free(h.s);
	}
	return a;
}
