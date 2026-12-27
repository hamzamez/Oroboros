// pool by hand (../pool.oro), eight workers. FORM: queue, eight given a piece each on one thread's queue; calls, a loop; threads, eight that take the next number
// off one counter.
#include "queue.h"
#define WIN32_LEAN_AND_MEAN
#include <windows.h>

static int64_t work(int64_t k) {
	int64_t x = k + 1;
	for (int i = 0; i < 50; i++) x = x * 48271 % 2147483647;
	return x;
}

static int64_t queue(int64_t n) {
	int64_t given = 0, done = 0, sum = 0;
	for (uint32_t w = 1; w <= 8; w++) send(0, w, -1, 0); // 0 is main; -1, that a worker is ready
	while (done < n) {
		msg m = next();
		if (m.to) send(0, m.to, work(m.x), 0);
		else {
			if (m.x >= 0) {
				sum = (sum + m.x) % 1000003;
				done++;
			}
			if (given < n) send(m.from, 0, given++, 0);
		}
	}
	return sum;
}

static int64_t calls(int64_t n) {
	int64_t sum = 0;
	for (int64_t k = 0; k < n; k++) sum = (sum + work(k)) % 1000003;
	return sum;
}

static volatile LONG64 given, sums;
static DWORD WINAPI worker(void *n) {
	int64_t s = 0;
	for (int64_t k; (k = InterlockedIncrement64(&given) - 1) < (intptr_t)n;) s = (s + work(k)) % 1000003;
	InterlockedAdd64(&sums, s);
	return 0;
}
static int64_t threads(int64_t n) {
	HANDLE h[8];
	for (int i = 0; i < 8; i++)
		if (!(h[i] = CreateThread(0, 0, worker, (void *)(intptr_t)n, 0, 0))) abort();
	WaitForMultipleObjects(8, h, TRUE, INFINITE);
	return sums % 1000003;
}

int main(int argc, char **argv) { return run((form[]){{"queue", queue}, {"calls", calls}, {"threads", threads}, {0}}, argc, argv); }
