package main

import (
	"os"

	"alwaysdata-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
