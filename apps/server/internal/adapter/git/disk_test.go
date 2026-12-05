package git_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
)

func TestDu_Bytes(t *testing.T) {
	t.Parallel()
	t.Run("counts a directory's contents", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "blob"), make([]byte, 256*1024), 0o600); err != nil {
			t.Fatalf("write blob: %v", err)
		}
		got, err := git.Du{}.Bytes(t.Context(), dir)
		if err != nil {
			t.Fatalf("Bytes(%s) error = %v", dir, err)
		}
		if got < 256*1024 {
			t.Errorf("Bytes(%s) = %d, want at least %d", dir, got, 256*1024)
		}
	})
	t.Run("a missing directory is an error", func(t *testing.T) {
		t.Parallel()
		if _, err := (git.Du{}).Bytes(t.Context(), filepath.Join(t.TempDir(), "gone")); err == nil {
			t.Error("Bytes(missing) error = nil, want one")
		}
	})
}
