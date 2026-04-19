package main

import (
	"os"

	"rolegen/internal/gorolegen"
)

func main() {
	exitCode, err := gorolegen.Run(os.Args[1:])
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}

	os.Exit(exitCode)
}
