package e2e

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestMultipleFiles(t *testing.T) {
	fileA, err := createFile("one two three four five\n")
	if err != nil {
		t.Fatal("could not create fileA:", err)
	}
	defer os.Remove(fileA.Name())

	fileB, err := createFile("foo bar baz\n")
	if err != nil {
		t.Fatal("could not create fileB:", err)
	}
	defer os.Remove(fileB.Name())

	fileC, err := createFile("")
	if err != nil {
		t.Fatal("could not create fileC:", err)
	}
	defer os.Remove(fileC.Name())

	cmd, err := getCommand(fileA.Name(), fileB.Name(), fileC.Name())
	if err != nil {
		t.Fatal("couldn't create command:", err)
	}

	stdout := &bytes.Buffer{}
	cmd.Stdout = stdout

	if err := cmd.Run(); err != nil {
		t.Fatal("command failed to run:", err)
	}

	expected := map[string]string{
		fileA.Name(): fmt.Sprintf(" 1 5 24 %s", fileA.Name()),
		fileB.Name(): fmt.Sprintf(" 1 3 12 %s", fileB.Name()),
		fileC.Name(): fmt.Sprintf(" 0 0  0 %s", fileC.Name()),
		"total":      " 2 8 36 total",
	}

	scanner := bufio.NewScanner(stdout)

	checkedExpectations := 0

	for scanner.Scan() {
		line := scanner.Text()
		fileds := strings.Fields(line)

		if len(fileds) == 0 {
			t.Log("encountered empty line")
			t.Fail()
		}

		filename := fileds[len(fileds)-1]

		lineExpected, ok := expected[filename]
		if !ok {
			t.Logf("no expected for filename: %s", filename)
			t.Fail()
			continue
		}

		checkedExpectations++
		if line != lineExpected {
			t.Log("line not expected, expected:", lineExpected, "got:", line)
			t.Fail()
		}
	}
	if checkedExpectations != len(expected) {
		t.Logf("only checked: %d expected to check %d", checkedExpectations, len(expected))
		t.Fail()
	}
}
