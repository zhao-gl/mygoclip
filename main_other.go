//go:build !windows

package main

import (
	"fmt"
	"os"
)

// reportFatal writes a startup failure where a terminal can see it.
func reportFatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
}
