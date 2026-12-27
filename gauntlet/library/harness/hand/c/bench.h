// oro/bench.oro by hand, for C: a form defines `setup`, which makes what the rounds read, and `work`, one round; `main` is here.
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define MOD31(x) ((x) & 0x7fffffff)

// the next of Lehmer's numbers, from 1 to 2^31 - 2
static inline int64_t next(int64_t s) { return s * 48271 % 2147483647; }

static inline void *room(size_t n) {
	void *p = malloc(n ? n : 1);
	if (!p) { fputs("no memory\n", stderr); exit(2); }
	return p;
}
static inline void *zeros(size_t n, size_t size) {
	void *p = calloc(n ? n : 1, size);
	if (!p) { fputs("no memory\n", stderr); exit(2); }
	return p;
}

// a table of the first n numbers after 1
static inline uint32_t *numbers(int64_t n) {
	uint32_t *t = room(n * sizeof *t);
	int64_t s = 1;
	for (int64_t i = 0; i < n; i++) t[i] = (uint32_t)(s = next(s));
	return t;
}

static int64_t n; // the size
static void setup(void);
static int64_t work(int64_t r);

int main(int argc, char **argv) {
	if (argc < 3) { fputs("a size and how many times are asked for\n", stderr); return 2; }
	n = atoll(argv[1]);
	int64_t rounds = atoll(argv[2]), a = 0;
	setup();
	for (int64_t r = 0; r < rounds; r++) a = (a * 31 + work(r)) % 1000000007;
#ifdef PLANTED // a wrong answer, which the harness must see (main.go's -plant)
	a++;
#endif
	printf("%lld\n", (long long)a);
	return 0;
}
