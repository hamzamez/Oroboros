// letters by hand: each kind a comparison or two (oro/letters.oro).
#include "bench.h"

static uint8_t *t;

static bool small(uint8_t c) { return 'a' <= c && c <= 'z'; }
static bool capital(uint8_t c) { return 'A' <= c && c <= 'Z'; }
static bool letter(uint8_t c) { return small(c) || capital(c); }
static bool blank(uint8_t c) { return c == ' ' || (9 <= c && c <= 13); }
static uint8_t upper(uint8_t c) { return small(c) ? c - 32 : c; }
static int64_t value(uint8_t c) { return '0' <= c && c <= '9' ? c - '0' : small(c) ? c - 'a' + 10 : capital(c) ? c - 'A' + 10 : 36; }

static void setup(void) {
	uint32_t *s = numbers(n);
	t = room(n);
	for (int64_t i = 0; i < n; i++) t[i] = (uint8_t)(s[i] / 256 % 128);
	free(s);
}

static int64_t work(int64_t r) {
	t[r % n] = (t[r % n] + 7) % 128;
	int64_t letters = 0, blanks = 0, sum = 0;
	uint8_t up = 0;
	for (int64_t i = 0; i < n; i++) {
		uint8_t c = t[i];
		letters += letter(c);
		blanks += blank(c);
		sum = MOD31(sum + value(c));
		up ^= upper(c);
	}
	return MOD31(letters + 3 * blanks + sum + up);
}
