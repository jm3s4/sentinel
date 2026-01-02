//go:build docs

package main

import (
	"os"

	docs "github.com/urfave/cli-docs/v3"
)

func main() {
	cli := newCLI()

	md, err := docs.ToTabularMarkdown(cli, "sentinel")
	if err != nil {
		panic(err)
	}

	file, err := os.Create("www/docs/reference/cli.md")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	if _, err := file.WriteString("# CLI Reference\n" + md); err != nil {
		panic(err)
	}
}
