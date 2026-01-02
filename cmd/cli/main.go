package main

import (
	"context"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	if err := newCLI().Run(ctx, os.Args); err != nil {
		log.Fatal(err)
	}
}
