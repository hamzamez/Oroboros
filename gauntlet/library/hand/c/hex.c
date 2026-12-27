// hex by hand: a table of sixteen letters one way, a table of 256 the other (oro/hex.oro).
#include "bench.h"

static uint8_t *t, digits[256];

static uint8_t *encode(const uint8_t *x, int64_t m) {
	uint8_t *y = room(2 * m);
	for (int64_t i = 0; i < m; i++) {
		y[2 * i] = "0123456789abcdef"[x[i] >> 4];
		y[2 * i + 1] = "0123456789abcdef"[x[i] & 15];
	}
	return y;
}

// 0 where y is no pairs of letters: that is asked of every letter first, and then they are read, as the library does
static uint8_t *decode(const uint8_t *y, int64_t m) {
	if (m % 2) return 0;
	for (int64_t i = 0; i < m; i++) if (digits[y[i]] > 15) return 0;
	uint8_t *x = room(m / 2);
	for (int64_t i = 0; i < m / 2; i++) x[i] = (uint8_t)(digits[y[2 * i]] << 4 | digits[y[2 * i + 1]]);
	return x;
}

static void setup(void) {
	uint32_t *s = numbers(n);
	t = room(n);
	for (int64_t i = 0; i < n; i++) t[i] = (uint8_t)(s[i] / 256);
	free(s);
	for (int c = 0; c < 256; c++)
		digits[c] = c >= '0' && c <= '9' ? c - '0' : c >= 'a' && c <= 'f' ? c - 'a' + 10 : c >= 'A' && c <= 'F' ? c - 'A' + 10 : 16;
}

static int64_t work(int64_t r) {
	t[r % n] += 7;
	uint8_t *y = encode(t, n), *b = decode(y, 2 * n);
	if (!b) return -1;
	int64_t a = MOD31(y[r % (2 * n)] * 256 + n + b[n / 2]);
	free(y), free(b);
	return a;
}
