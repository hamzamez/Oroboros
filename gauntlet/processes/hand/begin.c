// begin by hand (../begin.oro). FORM: queue, a record and a message each on one thread's queue; calls, a function called; threads, a thread each.
#include "queue.h"
#define WIN32_LEAN_AND_MEAN
#include <windows.h>

static __declspec(noinline) int64_t answer(int64_t k) { return (k * 48271 + 11) % 2147483647; }

typedef struct { int64_t k; uint32_t to, spare; } one; // the records of those that are begun, the empty ones a list
static one *ones;
static uint32_t room, used, spare;
static uint32_t begin(int64_t k, uint32_t to) {
	uint32_t i = spare;
	if (i) spare = ones[i].spare;
	else {
		if (used + 1 >= room) {
			room = room ? 2 * room : 256;
			ones = realloc(ones, room * sizeof *ones);
			if (!ones) abort();
		}
		i = ++used; // 0 is main
	}
	ones[i] = (one){k, to, 0};
	send(i, to, 0, 0);
	return i;
}
static int64_t queue(int64_t n) {
	int64_t i = 0, to = 0, left = 0, sum = 0;
	for (;;) {
		if (!left) {
			if (i >= n) return sum;
			for (to = n - i < 1000 ? n : i + 1000; i < to; i++, left++) begin(i, 0);
		}
		msg m = next();
		if (!m.to) {
			sum = (sum + m.x) % 1000003;
			left--;
		} else {
			one *o = &ones[m.to];
			send(o->to, m.to, answer(o->k), 0);
			o->spare = spare;
			spare = m.to;
		}
	}
}

static int64_t calls(int64_t n) {
	int64_t sum = 0;
	for (int64_t k = 0; k < n; k++) sum = (sum + answer(k)) % 1000003;
	return sum;
}

static int64_t got[1000];
static DWORD WINAPI work(void *k) {
	got[(intptr_t)k % 1000] = answer((intptr_t)k);
	return 0;
}
static int64_t threads(int64_t n) {
	HANDLE h[1000];
	int64_t sum = 0;
	for (int64_t i = 0; i < n; i += 1000) {
		int64_t m = n - i < 1000 ? n - i : 1000;
		for (int64_t k = 0; k < m; k++)
			if (!(h[k] = CreateThread(0, 65536, work, (void *)(intptr_t)(i + k), STACK_SIZE_PARAM_IS_A_RESERVATION, 0))) abort();
		for (int64_t k = 0; k < m; k++) {
			WaitForSingleObject(h[k], INFINITE);
			CloseHandle(h[k]);
			sum = (sum + got[k]) % 1000003;
		}
	}
	return sum;
}

int main(int argc, char **argv) { return run((form[]){{"queue", queue}, {"calls", calls}, {"threads", threads}, {0}}, argc, argv); }
