package e2e

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/xincheng1999/counter/test/assert"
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
	assert.IfErr(t, err, "couldn't create command")

	stdout := &bytes.Buffer{}
	cmd.Stdout = stdout

	if err := cmd.Run(); err != nil {
		t.Fatal("command failed to run:", err)
	}

	expected := fmt.Sprintf((` 1 5 24 %s
 1 3 12 %s
 0 0  0 %s
 2 8 36 total
`), fileA.Name(), fileB.Name(), fileC.Name())

	res := stdout.String()
	assert.Equal(t, expected, res)
}
