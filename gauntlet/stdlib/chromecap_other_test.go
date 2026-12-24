//go:build !windows

package stdlib

import "os/exec"

func startCapped(cmd *exec.Cmd, limit uint64) (func(), error) {
	return func() { cmd.Process.Kill() }, cmd.Start()
}
