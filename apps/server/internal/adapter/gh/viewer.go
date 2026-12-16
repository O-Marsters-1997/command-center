package gh

import (
	"context"
	"fmt"
	"strings"
)

// Viewer returns the login gh is signed in as.
func Viewer(ctx context.Context) (string, error) {
	out, err := CLI{}.Read(ctx, "", "api", "user", "--jq", ".login")
	if err != nil {
		return "", fmt.Errorf("read gh login: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
