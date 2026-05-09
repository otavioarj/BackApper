//go:build darwin

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const agentLabel = "com.backapper.weekly"

func agentPath() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, "Library", "LaunchAgents", agentLabel+".plist"), nil
}

func notify(msg string, isErr bool) {
	title := "BackApper"
	if isErr {
		title = "BackApper - Error"
	}
	// AppleScript string literals: escape \ and " in both title and body.
	esc := func(s string) string {
		s = strings.ReplaceAll(s, `\`, `\\`)
		return strings.ReplaceAll(s, `"`, `\"`)
	}
	script := fmt.Sprintf(`display notification "%s" with title "%s"`, esc(msg), esc(title))
	_ = run(nil, nil, "osascript", "-e", script)
}

func schedInstall() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	p, err := agentPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	// Weekday 0 = Friday in launchd (same as cron).
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
		<string>run</string>
	</array>
	<key>StartCalendarInterval</key>
	<dict>
		<key>Weekday</key><integer>5</integer>
		<key>Hour</key><integer>18</integer>
		<key>Minute</key><integer>0</integer>
	</dict>
	<key>RunAtLoad</key><false/>
</dict>
</plist>
`, agentLabel, exe)
	if err := os.WriteFile(p, []byte(plist), 0o644); err != nil {
		return err
	}
	fmt.Printf("Wrote: %s\n", p)
	// bootstrap into the current gui session; unload first in case an old one is live.
	uid := os.Getuid()
	target := fmt.Sprintf("gui/%d", uid)
	_, _ = runOut("launchctl", "bootout", target, p) // ignore error on fresh install
	fmt.Printf("Exec: launchctl bootstrap %s %s\n", target, p)
	return run(nil, nil, "launchctl", "bootstrap", target, p)
}

func schedUninstall() error {
	p, err := agentPath()
	if err != nil {
		return err
	}
	target := fmt.Sprintf("gui/%d", os.Getuid())
	fmt.Printf("Exec: launchctl bootout %s %s\n", target, p)
	_, _ = runOut("launchctl", "bootout", target, p) // ok if already gone
	return os.Remove(p)
}
