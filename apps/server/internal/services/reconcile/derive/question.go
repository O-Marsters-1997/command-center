package derive

import (
	"encoding/json"
	"strings"
)

type Question struct {
	Text  string         `json:"text"`
	Items []QuestionItem `json:"items"`
}

type QuestionItem struct {
	Q       string           `json:"q"`
	Options []QuestionOption `json:"options" jsonschema:"nullable"`
}

type QuestionOption struct {
	Label  string   `json:"label"`
	Detail string   `json:"detail"`
	Rec    bool     `json:"rec"`
	Pros   []string `json:"pros" jsonschema:"nullable"`
	Cons   []string `json:"cons" jsonschema:"nullable"`
	Note   string   `json:"note"`
}

func ParseQuestion(raw string) Question {
	fallback := Question{Text: raw, Items: []QuestionItem{}}
	var q Question
	if err := json.Unmarshal([]byte(raw), &q); err != nil || strings.TrimSpace(q.Text) == "" {
		return fallback
	}
	if q.Items == nil {
		q.Items = []QuestionItem{}
	}
	for _, item := range q.Items {
		recs := 0
		for _, o := range item.Options {
			if o.Rec {
				recs++
			}
		}
		if recs > 1 {
			return fallback
		}
	}
	return q
}
