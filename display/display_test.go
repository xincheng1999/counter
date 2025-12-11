package display_test

import (
	"testing"

	"github.com/xincheng1999/counter/display"
	"github.com/xincheng1999/counter/test/assert"
)

func TestShouldShowLines(t *testing.T) {
	testCases := []struct {
		name     string
		input    display.Options
		expected bool
	}{
		{
			name: "Show lines enabled",
			input: display.NewOptions(display.NewOptionsArgs{
				ShowLines: true,
			}),
			expected: true,
		},
		{
			name: "Show words enabled",
			input: display.NewOptions(display.NewOptionsArgs{
				ShowWords: true,
			}),
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := tc.input.ShouldShowLines()
			assert.Equal(t, tc.expected, res)
		})
	}
}

func TestShouldShowHeader(t *testing.T) {
	testCases := []struct {
		name     string
		input    display.Options
		expected bool
	}{
		{
			name: "Show header enabled",
			input: display.NewOptions(display.NewOptionsArgs{
				ShowHeader: true,
			}),
			expected: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := tc.input.ShouldShowHeader()
			assert.Equal(t, tc.expected, res)
		})
	}
}
