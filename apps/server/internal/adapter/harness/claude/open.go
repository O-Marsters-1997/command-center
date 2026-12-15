package claude

import (
	"fmt"
	"os"
)

func openLog(path string) (*os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open claude log %s: %w", path, err)
	}
	return f, nil
}
