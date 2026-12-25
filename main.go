package main

import (
	"fmt"
	"os"

	"github.com/deepakgandla/tin-aws/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "tin:", err)
		os.Exit(1)
	}
}
