package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

// dprint: stderr output gated by -debug. No-op when off.
func dprint(f string, a ...any) {
	if !Fl.Debug {
		return
	}
	fmt.Fprintf(os.Stderr, "[dbg] "+f+"\n", a...)
}

// run execs name+args. If w != nil, stdout/stderr stream to w; else to os.Stderr.
// env entries (KEY=VAL) are appended to the current env.
func run(w io.Writer, env []string, name string, args ...string) error {
	dprint("exec: %s %v", name, args)
	if w == nil {
		w = os.Stderr
	}
	c := exec.Command(name, args...)
	c.Stdout, c.Stderr = w, w
	if len(env) > 0 {
		c.Env = append(os.Environ(), env...)
	}
	return c.Run()
}

// runOut captures stdout; stderr is discarded.
func runOut(name string, args ...string) (string, error) {
	dprint("exec: %s %v", name, args)
	o, err := exec.Command(name, args...).Output()
	return string(o), err
}
