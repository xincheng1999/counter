package display_test

import (
	"testing"

	"github.com/xincheng1999/counter/display"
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
			if res != tc.expected {
				t.Logf("expected %v got %v", tc.expected, res)
				t.Fail()
			}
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
			if res != tc.expected {
				t.Logf("expected %v got %v", tc.expected, res)
				t.Fail()
			}
		})
	}
}
