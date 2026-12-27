// fenwick by hand: Fenwick's tree of sums modulo 2^32 (oro/fenwick.oro).
#include "bench.h"

static uint32_t *place;

static void add(uint32_t *t, int64_t i, uint32_t x) {
	for (int64_t j = i + 1; j <= n; j += j & -j) t[j - 1] += x;
}
static uint32_t upto(const uint32_t *t, int64_t k) {
	uint32_t a = 0;
	for (int64_t j = k; j > 0; j &= j - 1) a += t[j - 1];
	return a;
}

static void setup(void) {
	place = numbers(n);
	for (int64_t i = 0; i < n; i++) place[i] %= n;
}

static int64_t work(int64_t r) {
	place[r % n] = (uint32_t)(next(place[r % n] + 1) % n);
	uint32_t *seen = zeros(n, sizeof *seen);
	int64_t a = 0;
	for (int64_t i = 0; i < n; i++) {
		int64_t p = place[i];
		uint32_t k = upto(seen, p + 1);
		add(seen, p, 1);
		a = MOD31(a + (uint32_t)((uint32_t)i - k));
	}
	free(seen);
	return a;
}
