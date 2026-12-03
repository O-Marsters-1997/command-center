package loop

import (
	"context"
	"fmt"

	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/workflow"
)

func (l *Loop) spawnVerifies(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]store.Ticket,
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
			step: workflow.Step{Name: "verify", Command: true}, verify: argv,
		})
		if err != nil {
			return fmt.Errorf("spawn verify in %s: %w", worktree, err)
		}
	}
	return nil
}
