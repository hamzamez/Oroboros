package main

func init() {
	askAbsurd = func() bool {
		const reserveAndCommit, readWrite = 0x3000, 4
		p, _, _ := kernel32.NewProc("VirtualAlloc").Call(0, 2400<<30, reserveAndCommit, readWrite)
		return p != 0
	}
}
