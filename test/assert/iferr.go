package assert

import (
	"strings"
	"testing"
)

func IfErr(t *testing.T, err error, msg ...string) {
	t.Helper()

	if err == nil {
		return
	}

	msgStr := strings.Join(msg, ": ")

	t.Fatalf("%s\nerror: %v\n", msgStr, err)
}
