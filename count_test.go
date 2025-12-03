package main_test // important: use main_test to avoid import cycle with main package

/*
以_test.go 结尾的文件会被 go test 命令自动识别为测试文件
测试文件中每个以 Test 开头的函数都会被当作一个独立的测试用例运行
测试函数接受一个指向 testing.T 类型的指针作为参数
testing.T 类型提供了许多方法用于报告测试失败或记录测试信息
*/
import (
	"strings"
	"testing"

	counter "github.com/xincheng1999/counter" // import the main package with an alias (counter)
)

func TestCountWords(t *testing.T) {
	// type testCase struct { //table driven test
	// 	name     string
	// 	input    string
	// 	expected int
	// }

	testCases := []struct { //anonymous struct
		name     string
		input    string
		expected int
	}{
		{
			name:     "three words",
			input:    "one two three",
			expected: 3,
		},
		{
			name:     "empty string",
			input:    "",
			expected: 0,
		},
		{
			name:     "single space",
			input:    " ",
			expected: 0,
		},
		{
			name:     "new lines",
			input:    "one two\nthree",
			expected: 3,
		},
		{
			name:     "multiple spaces",
			input:    "This is a sentence.  This is another.",
			expected: 7,
		},
		{
			name:     "Prefixed multiple spaces",
			input:    "  Hello",
			expected: 1,
		},
		{
			name:     "Tab characters",
			input:    "Hello\tworld\n",
			expected: 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) { //subtest
			//execution
			r := strings.NewReader(tc.input)
			result := counter.GetCounts(r).Words
			//assertion
			if result != tc.expected {
				t.Log("input:", tc.input, "expected:", tc.expected, "got:", result)
				t.Fail()
			}
		})
	}
}

func TestCountBytes(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected int
	}{{
		name:     "five words",
		input:    "one two three four five",
		expected: 23,
	}, {
		name:     "empty file",
		input:    "",
		expected: 0,
	}, {
		name:     "all spaces",
		input:    "     ",
		expected: 5,
	},
		{
			name:     "new lines and words",
			input:    "one two\nthree four\nfive",
			expected: 23,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)
			res := counter.GetCounts(r).Bytes

			if res != tc.expected {
				t.Logf("expected: %d got %d", tc.expected, res)
				t.Fail()
			}
		})
	}
}

func TestCountLines(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected int
	}{{
		name:     "Simple five words, 1 new line",
		input:    "one two three four five\n", // \n表示new line character
		expected: 1,
	}, {
		name:     "empty file",
		input:    "",
		expected: 0,
	}, {
		name:     "no new lines",
		input:    "just some text without new lines",
		expected: 0,
	}, {
		name:     "no new line at end",
		input:    "line one\nline two\nlinethree",
		expected: 2,
	}, {
		name:     "multi newline string",
		input:    "\n\n\n\n\n",
		expected: 5,
	},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)
			res := counter.GetCounts(r).Lines

			if res != tc.expected {
				t.Logf("expected: %d got %d", tc.expected, res)
				t.Fail()
			}
		})
	}
}

func TestGetCounts(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected counter.Counts
	}{{
		name:  "simple five words",
		input: "one two three four five",
		expected: counter.Counts{
			Lines: 1,
			Words: 5,
			Bytes: 24,
		},
	}}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)
			res := counter.GetCounts(r)

			if res != tc.expected {
				t.Logf("expected %v got %v", tc.expected, res)
			}
		})
	}
}
