// Command modus reads typed, trackable statements from Markdown documents.
package main

import (
	"fmt"
	"os"

	"modus/internal/cli"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "modus:", err)
		os.Exit(2)
	}
	os.Exit(cli.Run(os.Args[1:], cwd, os.Stdout, os.Stderr))
}
