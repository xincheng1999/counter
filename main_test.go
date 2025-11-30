package main

/*
以_test.go 结尾的文件会被 go test 命令自动识别为测试文件
测试文件中每个以 Test 开头的函数都会被当作一个独立的测试用例运行
测试函数接受一个指向 testing.T 类型的指针作为参数
testing.T 类型提供了许多方法用于报告测试失败或记录测试信息
*/
import "testing"

func TestCountWords(t *testing.T) {
	input := "one two three four"
	expected := 4
	result := CountWords([]byte(input))
	//assertion
	if result != expected {
		t.Log("expected:", expected, "got:", result)
		t.Fail()
	}

	input = "" //edge case
	expected = 0
	result = CountWords([]byte(input))
	//assertion
	if result != expected {
		t.Log("expected:", expected, "got:", result)
		t.Fail()
	}

	input = " "
	expected = 0
	result = CountWords([]byte(input))
	//assertion
	if result != expected {
		t.Log("expected:", expected, "got:", result)
		t.Fail()
	}
}
