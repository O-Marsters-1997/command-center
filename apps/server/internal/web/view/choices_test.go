package view

import "testing"

func TestModelLabel(t *testing.T) {
	t.Parallel()
	tests := []struct{ id, want string }{
		{"claude-sonnet-5-5", "Sonnet 5.5"},
		{"opus", "Opus"},
		{"claude-opus-5-5", "Opus 5.5"},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			t.Parallel()
			if got := modelLabel(tt.id); got != tt.want {
				t.Errorf("modelLabel(%q) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}

func TestEffortChoices(t *testing.T) {
	t.Parallel()
	got := effortChoices()
	if first, last := got[0], got[len(got)-1]; first != (Choice{Label: "Default"}) || last != (Choice{Value: "max", Label: "Max"}) {
		t.Errorf("effortChoices() ends = %+v ... %+v, want Default ... Max", first, last)
	}
}
