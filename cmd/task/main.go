package main

import (
	"os"

	"task-cli/internal/cli"
)

func main() {
	cli.Run(os.Args[1:])
}
