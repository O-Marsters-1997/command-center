package register

import (
	"fmt"
	"os"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

const handoffMarker = "handoff:\n"

type textHarness struct{ harness.Harness }

func WrapHarness(base harness.Harness) harness.Harness { return textHarness{base} }

func (h textHarness) Outcome(run harness.RunFiles) (harness.Outcome, error) {
	data, err := os.ReadFile(run.LogPath)
	if err != nil {
		return harness.Outcome{}, fmt.Errorf("read fake agent output: %w", err)
	}
	out := harness.Outcome{Asked: option.None[string](), Handoff: option.None[string]()}
	if text, ok := strings.CutPrefix(string(data), handoffMarker); ok {
		out.Handoff = option.Some(strings.TrimSpace(text))
	}
	return out, nil
}
