package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGrowPromptLines(t *testing.T) {
	tests := []struct {
		name   string
		prompt string
		want   []string
	}{
		{
			name:   "splits question prompts",
			prompt: "What do you want to achieve? What would success look like?",
			want: []string{
				"What do you want to achieve?",
				"What would success look like?",
			},
		},
		{
			name:   "trims empty segments",
			prompt: "  What next?  ",
			want:   []string{"What next?"},
		},
		{
			name:   "keeps non-question prompt",
			prompt: "Discuss next steps",
			want:   []string{"Discuss next steps"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, growPromptLines(tc.prompt))
		})
	}
}
