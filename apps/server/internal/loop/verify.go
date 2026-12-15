package loop

import (
	"context"
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) spawnVerifies(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]reconcile.Ticket,
) error {
	for _, v := range snap.VerifyAfter(t.spawnedCommands) {
		ticket, ok := byURL[v.Ticket]
		worktree, held := t.obs.Worktrees[ticket.Ref()]
		argv := t.obs.Settings[ticket.Repo].VerifyCommand
		if !ok || !held || len(argv) == 0 {
			continue
		}
		_, err := l.spawnRun(ctx, t, spawnSpec{
			ticket: ticket, worktree: worktree, baseline: string(v.Tip), kind: derive.RunKindVerify,
			step: reconcile.Step{Name: "verify", Command: reconcile.CommandVerify}, verify: argv,
		})
		if err != nil {
			return fmt.Errorf("spawn verify in %s: %w", worktree, err)
		}
	}
	return nil
}
