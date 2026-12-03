package web_test

import (
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
)

func branchRef(repo, branch string) derive.BranchRef {
	return derive.BranchRef{Repo: repo, Branch: branch}
}
