package assert

import (
	"fmt"
	"os"
)

func Assert(truth bool, msg string, args ...any) {
	if !truth {
		fmt.Fprintf(os.Stderr, "%s: %v", msg, args)
	}
}

func AssertNotNil(val any, msg string, args ...any) {
	if val == nil {
		fmt.Fprintf(os.Stderr, "%s: %v", msg, args)
	}
}
