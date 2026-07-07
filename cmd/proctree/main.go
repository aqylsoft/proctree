// Package main is the entry point for proctree.
package main

import (
	"fmt"
	"os"

	"proctree/internal/ui"
)

func main() {
	ui.CheckRoot()

	if err := ui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
