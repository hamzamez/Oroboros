// random by hand: xoshiro128** and the shuffle of Fisher and Yates, a draw below k by shares of 2^32, as the library draws it (oro/random.oro).
#include "bench.h"

typedef struct { uint32_t a, b, c, d; } state;

static uint32_t turned(uint32_t x, int k) { return x << k | x >> (32 - k); }

static uint32_t draw(state *s) {
	uint32_t x = turned(s->b * 5, 7) * 9, t = s->b << 9;
	s->c ^= s->a;
	s->d ^= s->b;
	s->b ^= s->c;
	s->a ^= s->d;
	s->c ^= t;
	s->d = turned(s->d, 11);
	return x;
}
static uint32_t stirred(uint32_t x) {
	x ^= x >> 16;
	x *= 0x85ebca6b;
	x ^= x >> 13;
	x *= 0xc2b2ae35;
	return x ^ x >> 16;
}
static state seed(uint64_t k) {
	uint32_t low = (uint32_t)k, high = (uint32_t)(k >> 32);
	return (state){stirred(low), stirred(high ^ 0x9e3779b9), stirred(low ^ 0x3c6ef372), 0xdaa66d2b};
}
static uint32_t below(uint32_t k, state *s) {
	uint64_t q = (1ull << 32) / k;
	for (;;) {
		uint64_t y = draw(s) / q;
		if (y < k) return (uint32_t)y;
	}
}

static void setup(void) {}

static int64_t work(int64_t r) {
	state s = seed((uint64_t)r);
	uint32_t *p = room(n * sizeof *p);
	for (int64_t i = 0; i < n; i++) p[i] = (uint32_t)i;
	for (int64_t i = n - 1; i > 0; i--) {
		uint32_t j = below((uint32_t)(i + 1), &s), x = p[j];
		p[j] = p[i];
		p[i] = x;
	}
	int64_t a = MOD31((int64_t)p[0] + 3 * (int64_t)p[n - 1] + 5 * (int64_t)p[n / 2] + draw(&s));
	free(p);
	return a;
}
