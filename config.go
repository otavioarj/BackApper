package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Cfg struct {
	Repo     string
	Vol      string
	PwdCmd   string
	Srcs     []string
	RFlags   []string
	RsvLinks bool
}

func copyFile(src, dst string) (err error) {
	sourceFileStat, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !sourceFileStat.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", src)
	}

	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, sourceFileStat.Mode().Perm())
	if err != nil {
		return err
	}
	defer func() {
		if cerr := destination.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	if _, err = io.Copy(destination, source); err != nil {
		return err
	}

	return destination.Sync()
}
func (c *Cfg) volume() string {
	if c.Vol != "" {
		return c.Vol
	}
	return filepath.Dir(c.Repo)
}

func cfgPath(p string) (string, error) {
	var file string
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("UserConf %s: %w", dir, err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	file = filepath.Join(dir, "backapper", "config")
	// -c config always copy it to userconfig dir to sync to scheduler
	if p != "" {
		copyFile(p, file)
		dprint("Config %s to %s created.", p, file)
	}

	return file, nil
}

func loadCfg(p string) (*Cfg, error) {
	path, err := cfgPath(p)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	c := &Cfg{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		ln := strings.TrimSpace(s.Text())
		if ln == "" || ln[0] == '#' {
			continue
		}
		i := strings.IndexByte(ln, '=')
		if i < 0 {
			continue
		}
		k, v := strings.TrimSpace(ln[:i]), strings.TrimSpace(ln[i+1:])
		switch k {
		case "repository":
			c.Repo = v
		case "volume":
			c.Vol = v
		case "password_cmd":
			c.PwdCmd = v
		case "sources":
			c.Srcs = splitCSV(v)
		case "restic_flags":
			c.RFlags = splitCSV(v)
		case "resolve_symlinks":
			c.RsvLinks = v == "true" || v == "1"
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if c.Repo == "" || c.PwdCmd == "" || len(c.Srcs) == 0 {
		return nil, fmt.Errorf("missing required keys: repository, password_command, sources")
	}
	if c.RsvLinks {
		// EvalSymlinks also cleans path and resolves intermediate link components.
		for i, src := range c.Srcs {
			r, err := filepath.EvalSymlinks(src)
			if err != nil {
				return nil, fmt.Errorf("resolve %s: %w", src, err)
			}
			if r != src {
				dprint("Resolved %s -> %s", src, r)
			}
			c.Srcs[i] = r
		}
	}
	dprint("Cfg: repo=%s vol=%s srcs=%d rflags=%d rsv=%v", c.Repo, c.volume(), len(c.Srcs), len(c.RFlags), c.RsvLinks)
	return c, nil
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	ps := strings.Split(s, ",")
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
