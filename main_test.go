package main_test // important: use main_test to avoid import cycle with main package

/*
以_test.go 结尾的文件会被 go test 命令自动识别为测试文件
测试文件中每个以 Test 开头的函数都会被当作一个独立的测试用例运行
测试函数接受一个指向 testing.T 类型的指针作为参数
testing.T 类型提供了许多方法用于报告测试失败或记录测试信息
*/
import (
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
			result := counter.CountWords([]byte(tc.input))
			//assertion
			if result != tc.expected {
				t.Log("input:", tc.input, "expected:", tc.expected, "got:", result)
				t.Fail()
			}
		})
	}

	// input := "one two three four"
	// expected := 4
	// result := CountWords([]byte(input))
	// //assertion
	// if result != expected {
	// 	t.Log("expected:", expected, "got:", result)
	// 	t.Fail()
	// }

	// input = "" //edge case
	// expected = 0
	// result = CountWords([]byte(input))
	// //assertion
	// if result != expected {
	// 	t.Log("expected:", expected, "got:", result)
	// 	t.Fail()
	// }

	// input = " "
	// expected = 0
	// result = CountWords([]byte(input))
	// //assertion
	// if result != expected {
	// 	t.Log("expected:", expected, "got:", result)
	// 	t.Fail()
	// }
}
