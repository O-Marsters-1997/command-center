package loop_test

import (
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
)

func TestNew_requiresEveryDependency(t *testing.T) {
	t.Parallel()
	defer func() {
		got, _ := recover().(string)
		if !strings.Contains(got, "Deps.Logger") {
			t.Errorf("New(Deps{}) panic = %q, want it to name Deps.Logger", got)
		}
	}()
	loop.New(loop.Deps{})
}
