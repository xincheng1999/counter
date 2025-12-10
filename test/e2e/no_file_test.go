package e2e

import (
	"bytes"
	"testing"
)

func TestNoExist(t *testing.T) {
	cmd, err := getCommand("noexist.txt")
	if err != nil {
		t.Fatal("couldn't create command")
	}

	stderr := &bytes.Buffer{}
	stdout := &bytes.Buffer{}

	cmd.Stderr = stderr
	cmd.Stdout = stdout

	expectedStderr := "counter: open noexist.txt: no such file or directory\n"
	expectedStdout := ""

	if err = cmd.Run(); err == nil {
		t.Fatal("command was expected to fail but didn't")
		t.Fail()
	}

	if err.Error() != "exit status 1" {
		t.Log("error not expected, expected exit status 1, got:", err.Error())
		t.Fail()
	}

	if stderr.String() != expectedStderr {
		t.Log("stderr not expected, expected:", expectedStderr, "got:", stderr.String())
		t.Fail()
	}

	if stdout.String() != expectedStdout {
		t.Log("stdout not expected, expected:", expectedStdout, "got:", stdout.String())
		t.Fail()
	}
}
