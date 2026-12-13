package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestParseQuestion(t *testing.T) {
	t.Parallel()
	twoRecs := `{"text":"t","items":[{"q":"q","options":[{"label":"a","rec":true},{"label":"b","rec":true}]}]}`
	noText := `{"items":[]}`
	tests := []struct {
		name string
		raw  string
		want derive.Question
	}{
		{"plain text", "which base?", derive.Question{Text: "which base?", Items: []derive.QuestionItem{}}},
		{"json", `{"text":"t","items":[{"q":"q","options":[{"label":"a","rec":true}]}]}`, derive.Question{
			Text:  "t",
			Items: []derive.QuestionItem{{Q: "q", Options: []derive.QuestionOption{{Label: "a", Rec: true}}}},
		}},
		{"json without items", `{"text":"t"}`, derive.Question{Text: "t", Items: []derive.QuestionItem{}}},
		{"two recs falls back", twoRecs, derive.Question{Text: twoRecs, Items: []derive.QuestionItem{}}},
		{"json without text falls back", noText, derive.Question{Text: noText, Items: []derive.QuestionItem{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, derive.ParseQuestion(tt.raw)); diff != "" {
				t.Errorf("ParseQuestion(%q) (-want +got):\n%s", tt.raw, diff)
			}
		})
	}
}
