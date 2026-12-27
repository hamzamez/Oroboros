// fold by hand: one loop with four answers, one of them for each of eight groups (oro/fold.oro).
#include "bench.h"

static uint32_t *t;

static void setup(void) { t = numbers(n); }

static int64_t work(int64_t r) {
	t[r % n] = (uint32_t)next(t[r % n]);
	int64_t large = 0, sum = 0, by[8] = {0};
	uint32_t most = 0;
	for (int64_t i = 0; i < n; i++) {
		uint32_t x = t[i];
		if (x > 1000000000) large++;
		sum += x % 1000;
		if (x > most) most = x;
		by[x / 1024 % 8]++;
	}
	return MOD31(large + sum + most + 7 * by[3] + 11 * by[6]);
}
