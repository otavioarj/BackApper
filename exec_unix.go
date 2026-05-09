//go:build linux || darwin

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// execReplace does an execve, replacing the current process image with name+args.
// Signals, tty, and exit code flow naturally to the child. Only returns on error.
func execReplace(env []string, name string, args []string) error {
	p, err := exec.LookPath(name)
	if err != nil {
		return err
	}
	argv := append([]string{name}, args...)
	e := append(os.Environ(), env...)
	return syscall.Exec(p, argv, e)
}
