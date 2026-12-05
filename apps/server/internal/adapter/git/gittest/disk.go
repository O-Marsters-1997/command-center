package gittest

import "context"

type Disk struct{ Sizes map[string]int64 }

func (d Disk) Bytes(_ context.Context, path string) (int64, error) {
	return d.Sizes[path], nil
}
