package main

import (
	"flag"
	"fmt"
	"os"
)

type F struct {
	Debug bool
	Cfg   string
}

var Fl F

func main() {
	flag.BoolVar(&Fl.Debug, "d", false, "Verbose debug output")
	flag.StringVar(&Fl.Cfg, "c", "", "Config file path (default: user config dir)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: backapper [-d(ebug)] [-c(onfig) path] <init|run|sched-install|sched-uninstall| <restic-flags>.\n"+
			"Restic flags are passthrough flags, i.e., backapper run --dry-run will use restic flag --dry-run :)")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(2)
	}

	switch flag.Arg(0) {
	case "init":
		c, err := loadCfg(Fl.Cfg)
		if err != nil {
			fatal("config: %v", err)
		}
		if err := doInit(c); err != nil {
			fatal("init: %v", err)
		}
	case "run":
		// run is silent on error: notify() already alerted the desktop,
		// the log has details, and printing to stderr here would trigger cron mail.
		c, err := loadCfg(Fl.Cfg)
		if err != nil {
			notify("Config error: "+err.Error(), true)
			os.Exit(1)
		}
		if err := doRun(c, flag.Args()[1:]); err != nil {
			dprint("Run error: %v", err)
			os.Exit(1)
		}
	case "sched-install":
		if err := schedInstall(); err != nil {
			fatal("%v", err)
		}
		notify("Scheduled wrote", false)
	case "sched-uninstall":
		if err := schedUninstall(); err != nil {
			fatal("%v", err)
		}
		notify("Scheduled wrote", false)
	default:
		// anything unknown is forwarded to restic with env injected.
		c, err := loadCfg(Fl.Cfg)
		if err != nil {
			fatal("config: %v", err)
		}
		if err := doPassthrough(c, flag.Args()); err != nil {
			fatal("%v", err)
		}
	}
}

func fatal(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}
