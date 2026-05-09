//go:build windows

package main

import "errors"

var errTodo = errors.New("not implemented on windows yet")

func notify(title, msg string, isErr bool) {}
func schedInstall() error                   { return errTodo }
func schedUninstall() error                 { return errTodo }
