// texts by hand: the blanks of a text left out by where it begins and ends, and its capitals made small in bytes of its own (oro/texts.oro).
#include "bench.h"

typedef struct { const char *s; int64_t n; } text;

static text *line;

static bool blank(char c) { return c == ' ' || (9 <= c && c <= 13); }

static text trimmed(text t) {
	int64_t a = 0, h = t.n;
	while (a < h && blank(t.s[a])) a++;
	while (h > a && blank(t.s[h - 1])) h--;
	return (text){t.s + a, h - a};
}
static text small(text t) {
	char *b = room(t.n);
	for (int64_t i = 0; i < t.n; i++) {
		char c = t.s[i];
		b[i] = 'A' <= c && c <= 'Z' ? c + 32 : c;
	}
	return (text){b, t.n};
}
static bool begins(text t, const char *p, int64_t m) { return t.n >= m && !memcmp(t.s, p, m); }
static bool ends(text t, const char *p, int64_t m) { return t.n >= m && !memcmp(t.s + t.n - m, p, m); }

static void setup(void) {
	line = room(n * sizeof *line);
	int64_t s = 1;
	for (int64_t i = 0; i < n; i++) {
		s = next(s);
		int64_t a = s / 8 % 6, h = 40 - s / 64 % 6;
		char *b = room(40);
		for (int64_t k = 0; k < 40; k++) b[k] = (char)(k < a || k >= h ? ' ' : (s >> k % 24) % 2 == 0 ? 'A' + (s + k) % 26 : 'a' + (s + k) % 26);
		line[i] = (text){b, 40};
	}
}

static int64_t work(int64_t r) {
	int64_t x = r % 1000;
	for (int64_t i = 0; i < n; i++) {
		text t = small(trimmed(line[i]));
		x = MOD31(x * 3 + t.n + (t.n > 7 ? t.s[7] : 0) + begins(t, "ab", 2) + 2 * ends(t, "yz", 2));
		free((void *)t.s);
	}
	return x;
}
