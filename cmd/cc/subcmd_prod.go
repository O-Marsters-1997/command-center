//go:build !e2e

package main

import "github.com/O-Marsters-1997/command-center/apps/server"

func e2eCommands() map[string]command { return nil }

func appSeams() server.Seams { return server.Seams{} }
