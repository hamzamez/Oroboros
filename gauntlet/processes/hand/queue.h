// One thread's queue of messages, a ring that doubles, and how a program's main reads its form and its size.
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct { uint32_t to, from; int64_t x; void *p; } msg;

static msg *ring;
static uint32_t cap, head, tail; // head and tail only grow, and are read modulo cap, a power of two

static void grow(void) {
	uint32_t n = cap ? 2 * cap : 256;
	msg *r = malloc(n * sizeof *r);
	if (!r) abort();
	for (uint32_t i = head; i != tail; i++) r[i & (n - 1)] = ring[i & (cap - 1)];
	free(ring);
	ring = r;
	cap = n;
}
static inline void send(uint32_t to, uint32_t from, int64_t x, void *p) {
	if (tail - head == cap) grow();
	ring[tail++ & (cap - 1)] = (msg){to, from, x, p};
}
static inline msg next(void) { return ring[head++ & (cap - 1)]; }

typedef struct { const char *name; int64_t (*run)(int64_t); } form;
static int run(const form *f, int argc, char **argv) {
	if (argc == 3)
		for (; f->name; f++)
			if (!strcmp(f->name, argv[1])) {
				int64_t r = f->run(atoll(argv[2]));
#ifdef PLANT // a wrong answer, that bench.go -plant must refuse
				r++;
#endif
				printf("%lld\n", (long long)r);
				return 0;
			}
	fprintf(stderr, "usage: %s FORM N\n", argv[0]);
	return 2;
}
