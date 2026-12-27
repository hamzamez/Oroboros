// int by hand: Euclid's divisor and Heron's root, from a power of two above it (oro/gcd.oro).
#include "bench.h"

static int64_t gcd(int64_t a, int64_t b) {
	while (a) {
		int64_t c = b % a;
		b = a;
		a = c;
	}
	return b;
}
static int64_t root(int64_t x) {
	int64_t r = x;
	for (int64_t m = x; m >= 4; m /= 4) r /= 2;
	while ((uint64_t)r * (uint64_t)r > (uint64_t)x) r = (r + x / r) / 2;
	return r;
}

static void setup(void) {}

static int64_t work(int64_t r) {
	int64_t s = 1 + r % 1000, a = 0;
	for (int64_t i = 0; i < n; i++) {
		int64_t x = next(s);
		s = next(x);
		a = MOD31(a * 3 + gcd(x, s) + root(x * s));
	}
	return a;
}
