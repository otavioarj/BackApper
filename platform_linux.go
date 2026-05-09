//go:build linux

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const cronTag = "# backapper"

func notify(msg string, isErr bool) {
	urg := "normal"
	if isErr {
		urg = "critical"
	}
	// cron env strips D-Bus/display vars; reconstruct the common systemd path.
	var env []string
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		env = append(env, fmt.Sprintf("DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/%d/bus", os.Getuid()))
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		env = append(env, "DISPLAY=:0")
	}
	_ = run(nil, env, "notify-send", "-u", urg, "BackApper", msg)
}

// cronWrite rewrites user crontab: strips lines containing cronTag, appends extras.
func cronWrite(extras []string) error {
	cur, _ := runOut("crontab", "-l") // ignore err ("no crontab for user" on first install)
	var nb bytes.Buffer
	for _, l := range strings.Split(cur, "\n") {
		if l == "" || strings.Contains(l, cronTag) {
			continue
		}
		nb.WriteString(l)
		nb.WriteByte('\n')
	}
	for _, e := range extras {
		nb.WriteString(e)
		nb.WriteByte('\n')
	}
	fmt.Println("Exec: crontab - (writing new table)")
	c := exec.Command("crontab", "-")
	c.Stdin = &nb
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	return c.Run()
}

func schedInstall() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// crontab fields: min hour dom mon dow -> Friday 18:00
	ln := fmt.Sprintf("0 18 * * 5 %s run  %s", exe, cronTag)
	fmt.Printf("Line: %s\n", ln)
	return cronWrite([]string{ln})
}

func schedUninstall() error {
	return cronWrite(nil)
}
