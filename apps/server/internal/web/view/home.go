package view

import "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"

type Action struct {
	Label   string      `json:"label"`
	Verb    derive.Verb `json:"verb"`
	Path    string      `json:"path"`
	Primary bool        `json:"primary"`
}
