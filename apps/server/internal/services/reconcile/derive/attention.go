package derive

type Attention string

const (
	AttentionNone         Attention = ""
	AttentionAsked        Attention = "asked"
	AttentionStuck        Attention = "stuck"
	AttentionReview       Attention = "review"
	AttentionWithYou      Attention = "with_you"
	AttentionHousekeeping Attention = "housekeeping"
)

func attentionFor(state State) Attention {
	switch state {
	case AwaitingInput:
		return AttentionAsked
	case Failed, PushRefused, PushFailed, ConflictsWithMain, RefreshConflicted,
		CIFailed, VerificationFailed, NeedsYou, Parked:
		return AttentionStuck
	case ReviewMe:
		return AttentionReview
	case AwaitingPR, BaseMoved, Withdrawn, IssueClosed:
		return AttentionHousekeeping
	case StateUnknown, Blocked, Ready, Queued, Running, PushPending, Checking, PRMerged, Cancelled,
		WaitingOnProducerDeploy, Verifying, WaitingToVerify, Built:
		return AttentionNone
	}
	return AttentionNone
}
