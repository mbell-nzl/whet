package display

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRendererTopBorder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		left     string
		right    string
		width    int
		want     string
	}{
		{
			name:     "unicode",
			renderer: Renderer{Unicode: true},
			left:     "whet",
			right:    "Wed",
			width:    20,
			want:     "\u256d whet \u2500\u2500\u2500\u2500\u2500\u2500\u2500 Wed \u256e",
		},
		{
			name:     "ascii",
			renderer: Renderer{Unicode: false},
			left:     "whet",
			right:    "Wed",
			width:    20,
			want:     "+ whet ------- Wed +",
		},
		{
			name:     "unicode left label ignores ansi width",
			renderer: Renderer{Unicode: true},
			left:     "\033[1;36mAlex Chen\033[0m",
			right:    "Wed",
			width:    18,
			want:     "\u256d \033[1;36mAlex Chen\033[0m  Wed \u256e",
		},
		{
			name:     "unicode right label ignores ansi width",
			renderer: Renderer{Unicode: true},
			left:     "Alex Chen",
			right:    "\033[1;36mWed\033[0m",
			width:    18,
			want:     "\u256d Alex Chen  \033[1;36mWed\033[0m \u256e",
		},
		{
			name:     "unicode ansi bytes do not force overflow",
			renderer: Renderer{Unicode: true},
			left:     "\033[1;36mAlex Chen\033[0m",
			right:    "Wed",
			width:    19,
			want:     "\u256d \033[1;36mAlex Chen\033[0m \u2500 Wed \u256e",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.renderer.TopBorder(tc.left, tc.right, tc.width))
		})
	}
}

func TestVisibleWidth(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		value string
		want  int
	}{
		{name: "plain text", value: "Alex Chen", want: 9},
		{name: "ansi in middle", value: "Alex \033[1;36mChen\033[0m", want: 9},
		{name: "sequential ansi sequences", value: "\033[1;36mfoo\033[0m \033[2mbar\033[0m", want: 7},
		{name: "unterminated ansi sequence", value: "foo\033[", want: 5},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, visibleWidth(tc.value))
		})
	}
}

func TestRendererBottomBorder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		width    int
		want     string
	}{
		{
			name:     "unicode",
			renderer: Renderer{Unicode: true},
			width:    8,
			want:     "\u2570\u2500\u2500\u2500\u2500\u2500\u2500\u256f",
		},
		{name: "ascii", renderer: Renderer{Unicode: false}, width: 8, want: "+------+"},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.renderer.BottomBorder(tc.width))
		})
	}
}

func TestRendererProgressBar(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		value    int
		max      int
		width    int
		want     string
	}{
		{
			name:     "unicode",
			renderer: Renderer{Unicode: true},
			value:    4,
			max:      5,
			width:    10,
			want:     "\u2588\u2588\u2588\u2588\u2588\u2588\u2588\u2588\u2591\u2591  4/5",
		},
		{
			name:     "ascii",
			renderer: Renderer{Unicode: false},
			value:    4,
			max:      5,
			width:    10,
			want:     "########--  4/5",
		},
		{
			name:     "clamps value",
			renderer: Renderer{Unicode: false},
			value:    8,
			max:      5,
			width:    10,
			want:     "##########  5/5",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.renderer.ProgressBar(tc.value, tc.max, tc.width))
		})
	}
}

func TestRendererTruncate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		text     string
		maxLines int
		want     string
	}{
		{name: "no truncation", text: "one\ntwo", maxLines: 2, want: "one\ntwo"},
		{name: "truncate to last line", text: "one\ntwo\nthree", maxLines: 2, want: "one\ntwo..."},
		{name: "single line truncation", text: "one\ntwo", maxLines: 1, want: "one..."},
		{name: "zero max lines", text: "one\ntwo", maxLines: 0, want: ""},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, Truncate(tc.text, tc.maxLines))
		})
	}
}

func TestPadRight(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		value string
		width int
		want  string
	}{
		{name: "pads shorter string", value: "go", width: 5, want: "go   "},
		{name: "keeps exact width", value: "gopher", width: 6, want: "gopher"},
		{name: "truncates longer string", value: "gopher", width: 4, want: "goph"},
		{name: "zero width", value: "gopher", width: 0, want: ""},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, PadRight(tc.value, tc.width))
		})
	}
}
