package view

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
)

const expandStep = 20

type ExpandEdge string

const (
	ExpandAbove ExpandEdge = "above"
	ExpandBelow ExpandEdge = "below"
	ExpandAll   ExpandEdge = "all"
)

type Expand struct {
	Path string     `json:"path"`
	Hunk int        `json:"hunk"` // the hunk whose gap is expanded
	Edge ExpandEdge `json:"edge"`
}

type GapRow struct {
	Above        int  `json:"above"` // lines already revealed from the top edge
	Below        int  `json:"below"` // lines already revealed from the bottom edge
	Remaining    int  `json:"remaining"`
	CanExpandAll bool `json:"can_expand_all"`
}

type Expansion struct {
	Edge ExpandEdge     `json:"edge"`
	Rows []git.DiffLine `json:"rows"`
	Gap  GapRow         `json:"gap"`
}

func (r *Reader) Expanded(ctx context.Context, now time.Time, ref SessionRef, e Expand) ([]git.DiffLine, error) {
	x, err := r.ExpandMore(ctx, now, ref, e, 0, 0)
	if err != nil {
		return nil, err
	}
	return x.Rows, nil
}

func (r *Reader) ExpandMore(
	ctx context.Context, now time.Time, ref SessionRef, e Expand, above, below int,
) (Expansion, error) {
	cs, err := r.loadChanges(ctx, now, ref)
	if err != nil {
		return Expansion{}, err
	}
	i := slices.IndexFunc(cs.diffs, func(d git.FileDiff) bool { return d.Path == e.Path })
	if i < 0 || e.Hunk < 0 || e.Hunk >= len(cs.diffs[i].Hunks) {
		return Expansion{}, ErrNoSuchLine
	}
	span := gapSpans(cs.diffs[i].Hunks)[e.Hunk]
	left := span.count - above - below
	if above < 0 || below < 0 || left < 0 {
		return Expansion{}, ErrNoSuchLine
	}
	n := min(expandStep, left)
	first := span.firstNew + above
	switch e.Edge {
	case ExpandAbove:
	case ExpandBelow:
		first = span.firstNew + span.count - below - n
	case ExpandAll:
		n = left
	default:
		return Expansion{}, ErrNoSuchLine
	}
	var texts []string
	if n > 0 {
		texts, err = git.FileLines(
			ctx, config.CheckoutPath(r.dataDir, cs.row.Repo), string(cs.tip), e.Path, first, first+n-1)
		if err != nil {
			return Expansion{}, fmt.Errorf("read %s lines %d..%d: %w", e.Path, first, first+n-1, err)
		}
	}
	rows := make([]git.DiffLine, len(texts))
	for j, text := range texts {
		rows[j] = git.DiffLine{
			Kind: git.LineContext, OldLine: first + j + span.oldMinusNew, NewLine: first + j, Text: text,
		}
	}
	if e.Edge == ExpandBelow {
		below += len(rows)
	} else {
		above += len(rows)
	}
	remaining := span.count - above - below
	return Expansion{
		Edge: e.Edge,
		Rows: rows,
		Gap:  GapRow{Above: above, Below: below, Remaining: remaining, CanExpandAll: remaining < expandStep},
	}, nil
}
