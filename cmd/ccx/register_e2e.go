//go:build e2e

package main

import (
	"github.com/O-Marsters-1997/command-center/apps/server"
	"github.com/O-Marsters-1997/command-center/apps/server/e2e/register"
)

func e2eCommands() map[string]command {
	cmds := map[string]command{}
	for name, cmd := range register.Commands() {
		cmds[name] = cmd
	}
	return cmds
}

func appSeams() server.Seams { return register.Seams() }
