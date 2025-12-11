package e2e

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func getCommand(args ...string) (*exec.Cmd, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, binName)

	cmd := exec.Command(path, args...)
	return cmd, nil
}

func TestStdin(t *testing.T) {
	cmd, err := getCommand()
	if err != nil {
		t.Fatal("couldn't get working directory:", err)
	}

	output := &bytes.Buffer{}

	cmd.Stdin = strings.NewReader("one two three\n")
	cmd.Stdout = output

	if err := cmd.Run(); err != nil {
		t.Fatal("failed to run command")
	}

	expected := " 1 3 14\n"

	if expected != output.String() {
		t.Log("stdout is not correct, expected:", expected, "got:", output.String())
		t.Fail()
	}
}

func TestSingleFile(t *testing.T) {
	file, err := os.CreateTemp("", "counter-test-*")
	if err != nil {
		t.Fatal("couldn't create temp file")
	}

	defer os.Remove(file.Name()) // defer语句执行顺序是栈，先进后出

	_, err = file.WriteString("foo bar baz\nbaz bar foo\none two three\n")
	if err != nil {
		t.Fatal("couldn't write to temp file:", err)
	}

	err = file.Close()
	if err != nil {
		t.Fatal("couldn't close temp file:", err)
	}
	// Close the file before running the command

	cmd, err := getCommand(file.Name())
	if err != nil {
		t.Fatal("couldn't get working directory:", err)
	}

	output := &bytes.Buffer{}
	cmd.Stdout = output

	if err := cmd.Run(); err != nil {
		t.Fatal("failed to run command:", err)
	}

	expected := fmt.Sprintln(" 3 9 38", file.Name())
	if output.String() != expected {
		t.Log("stdout not expected, expected:", expected, "get:", output.String())
		t.Fail()
	}
}

func TestFlags(t *testing.T) {
	file, err := createFile("one two three four five\none two three\n")
	if err != nil {
		t.Fatal("could not create file")
	}
	defer os.Remove(file.Name())

	testCases := []struct {
		name     string
		flags    []string
		expected string
	}{
		{
			name:     "line flags",
			flags:    []string{"-l"},
			expected: fmt.Sprintf(" 2 %s\n", file.Name()),
		},
		{
			name:     "bytes flag",
			flags:    []string{"-c"},
			expected: fmt.Sprintf(" 38 %s\n", file.Name()),
		},
		{
			name:     "words flag",
			flags:    []string{"-w"},
			expected: fmt.Sprintf(" 8 %s\n", file.Name()),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) { // subtest for -l flag
			inputs := append(tc.flags, file.Name())

			cmd, err := getCommand(inputs...)
			if err != nil {
				t.Log("failed to run command", err)
				t.Fail()
			}

			stdout := &bytes.Buffer{}
			cmd.Stdout = stdout

			if err := cmd.Run(); err != nil {
				t.Log("command failed to run:", err)
				t.Fail()
			}

			output := stdout.String()

			if output != tc.expected {
				t.Log("output did not match expectation, get:", output, "expected", tc.expected)
				t.Fail()
			}
		})
	}
}
