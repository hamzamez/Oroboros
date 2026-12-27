// What an async function waits at: a queue, and who waits for it. One waits at a time.
export class Mailbox {
	#q = [];
	#head = 0;
	#waiter = null;
	send(m) {
		if (this.#waiter) {
			const go = this.#waiter;
			this.#waiter = null;
			go(m);
		} else this.#q.push(m);
	}
	receive() {
		if (this.#head < this.#q.length) {
			const m = this.#q[this.#head++];
			if (this.#head === this.#q.length) {
				this.#q.length = 0;
				this.#head = 0;
			}
			return m;
		}
		return new Promise((go) => { this.#waiter = go; });
	}
}

// run prints what the form named by the first argument answers at the size that is the second
export async function run(forms) {
	const [form, n] = process.argv.slice(2);
	console.log(String(await forms[form](Number(n))));
}
