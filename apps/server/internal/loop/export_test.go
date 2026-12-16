package loop

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

type Option func(*Deps)

func WithForge(f forge) Option { return func(d *Deps) { d.Forge = f } }

func WithUsage(u Usage) Option { return func(d *Deps) { d.Usage = u } }

func WithReconcile(r reconciler) Option { return func(d *Deps) { d.Reconcile = r } }

func WithWorktrees(w worktrees) Option { return func(d *Deps) { d.Worktrees = w } }

func WithNotifier(n notifier) Option { return func(d *Deps) { d.Notifier = n } }

func WithValidator(v ValidateFunc) Option { return func(d *Deps) { d.Validate = v } }

func WithRemoteOf(r RemoteFunc) Option { return func(d *Deps) { d.RemoteOf = r } }

func WithPublisher(p stream.Publisher) Option { return func(d *Deps) { d.Board = published.New(p) } }
