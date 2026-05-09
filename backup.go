package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const marker = ".backapper-volume"

func resticEnv(c *Cfg) []string {
	return []string{
		"RESTIC_REPOSITORY=" + c.Repo,
		"RESTIC_PASSWORD_COMMAND=" + c.PwdCmd,
	}
}

func openLog() (*os.File, error) {
	// UserCacheDir is used in lieu of a portable state-dir helper in stdlib.
	d, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(d, "backapper")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(dir, "backup.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
}

func doInit(c *Cfg) error {
	dprint("Init: repo=%s vol=%s", c.Repo, c.volume())
	if err := run(nil, resticEnv(c), "restic", "init"); err != nil {
		return err
	}
	mk := filepath.Join(c.volume(), marker)
	return os.WriteFile(mk, []byte("backapper\n"), 0o600)
}

func doRun(c *Cfg, extra []string) error {
	lg, err := openLog()
	if err != nil {
		notify("cannot open log: "+err.Error(), true)
		return err
	}
	defer lg.Close()

	var w io.Writer = lg
	if Fl.Debug {
		w = io.MultiWriter(lg, os.Stderr)
	}
	fmt.Fprintf(w, "\n=== %s run ===\n", time.Now().Format(time.RFC3339))
	dprint("run: repo=%s vol=%s srcs=%v extra=%v", c.Repo, c.volume(), c.Srcs, extra)

	mk := filepath.Join(c.volume(), marker)
	if _, err := os.Stat(mk); err != nil {
		msg := "Volume not mounted (" + mk + " missing)"
		fmt.Fprintln(w, msg)
		notify(msg, true)
		return nil // exit 0: silences cron mail; desktop notify covers user feedback
	}

	// order: "backup" <config flags> <cli extras> <sources>.
	// extras after config flags so the user can override (e.g. --dry-run).
	args := append([]string{"backup"}, c.RFlags...)
	args = append(args, extra...)
	args = append(args, c.Srcs...)
	if err := run(w, resticEnv(c), "restic", args...); err != nil {
		fmt.Fprintf(w, "restic failed: %v\n", err)
		notify("Backup failed: "+err.Error(), true)
		return err
	}
	notify("backup completed!", false)
	return nil
}

// doPassthrough replaces the current process with restic, carrying the env.
// On unix this uses execve so signals/tty/exit-code pass natively; windows falls back to spawn.
func doPassthrough(c *Cfg, args []string) error {
	dprint("Passthrough: restic %v", args)
	return execReplace(resticEnv(c), "restic", args)
}
