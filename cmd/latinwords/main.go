package main

import (
	"fmt"
	"os"

	"latintranslator/internal/cli"
	"latintranslator/internal/whitaker"
)

func main() {
	engine, err := whitaker.NewDefault()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load Whitaker's WORDS data: %v\n", err)
		os.Exit(1)
	}
	os.Exit(cli.Run(os.Args[1:], engine, os.Stdin, os.Stdout, os.Stderr))
}
