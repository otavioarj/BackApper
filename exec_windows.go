//go:build windows

package main

import (
	"os"
	"os/exec"
)

// windows has no execve equivalent; spawn and forward exit code.
// signals/tty do not proxy as cleanly as unix execve, but it's the best stdlib can do.
func execReplace(env []string, name string, args []string) error {
	c := exec.Command(name, args...)
	c.Env = append(os.Environ(), env...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := c.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		os.Exit(ee.ExitCode())
	}
	if err != nil {
		return err
	}
	os.Exit(0)
	return nil
}
