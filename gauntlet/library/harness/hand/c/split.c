// split by hand: the separators counted, each piece a text of its own, and put together in bytes of the size they need (oro/split.oro). `fits` is the library's law:
// no piece holds the separator, nor makes one with the separator after it.
#include "bench.h"

typedef struct { char *at; int64_t len; } Text;
static Text all;

// where p first stands in s from i on, and its length where it does not
static int64_t first(Text s, Text p, int64_t i) {
	for (; i <= s.len - p.len; i++)
		if (!memcmp(s.at + i, p.at, p.len)) return i;
	return s.len;
}

static Text part(Text s, int64_t a, int64_t h) {
	Text t = {room(h - a), h - a};
	memcpy(t.at, s.at + a, h - a);
	return t;
}

static Text *cut(Text s, Text p, int64_t *many) {
	int64_t c = 1, a = 0, k = 0;
	for (int64_t i = first(s, p, 0); i < s.len; i = first(s, p, i + p.len)) c++;
	Text *t = room(c * sizeof *t);
	for (int64_t i = first(s, p, 0); i < s.len; i = first(s, p, a)) t[k++] = part(s, a, i), a = i + p.len;
	t[k] = part(s, a, s.len);
	*many = c;
	return t;
}

static bool fits(const Text *t, int64_t c, Text p) {
	for (int64_t i = 0; i < c - 1; i++) {
		Text x = {room(t[i].len + p.len), t[i].len + p.len};
		memcpy(x.at, t[i].at, t[i].len), memcpy(x.at + t[i].len, p.at, p.len);
		bool ok = first(x, p, 0) == t[i].len;
		free(x.at);
		if (!ok) return false;
	}
	return c > 0 && first(t[c - 1], p, 0) == t[c - 1].len;
}

static Text join(const Text *t, int64_t c, Text p) {
	Text s = {0, 0};
	for (int64_t i = 0; i < c; i++) s.len += t[i].len + (i > 0 ? p.len : 0);
	char *b = s.at = room(s.len);
	for (int64_t i = 0; i < c; i++) {
		if (i > 0) memcpy(b, p.at, p.len), b += p.len;
		memcpy(b, t[i].at, t[i].len), b += t[i].len;
	}
	return s;
}

static void setup(void) {
	uint32_t *s = numbers(n);
	all = (Text){room(10 * n), 10 * n};
	for (int64_t i = 0; i < n; i++) {
		for (int k = 0; k < 8; k++) all.at[10 * i + k] = (char)('a' + (s[i] >> k) % 26);
		all.at[10 * i + 8] = s[i] / 1024 % 2 ? ';' : ',', all.at[10 * i + 9] = ' ';
	}
	free(s);
}

static int64_t work(int64_t r) {
	Text p = {r % 2 ? "; " : ", ", 2};
	int64_t c;
	Text *f = cut(all, p, &c);
	int64_t a = -1, x = f[r % c].len;
	if (fits(f, c, p)) {
		Text s = join(f, c, p);
		a = MOD31(c * 1000 + s.len + x);
		free(s.at);
	}
	for (int64_t i = 0; i < c; i++) free(f[i].at);
	free(f);
	return a;
}
