package assert

import (
	"reflect"
	"strings"
	"testing"
)

func Equal(t *testing.T, expected any, got any, msg ...string) {
	t.Helper()

	if reflect.DeepEqual(expected, got) {
		return
	}

	msgStr := strings.Join(msg, ": ")

	t.Logf("%s\nexpected: %v\n     got: %v\n", msgStr, expected, got)
	t.Fail()
}
