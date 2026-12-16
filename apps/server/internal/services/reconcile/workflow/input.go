package workflow

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

type InputKind string

const (
	InputNone           InputKind = ""
	InputMessage        InputKind = "message"
	InputReviewComments InputKind = "review_comments"
	InputCILog          InputKind = "ci_log"
	InputConflict       InputKind = "conflict"
)

type Input struct {
	Kind       InputKind
	Key        string
	Message    string
	Attachment option.Option[string]
	CILog      option.Option[string]
	Conflict   option.Option[Conflict]
}

type Conflict struct {
	Paths     []string
	BranchTip kernel.SHA
	BaseTip   kernel.SHA
}
