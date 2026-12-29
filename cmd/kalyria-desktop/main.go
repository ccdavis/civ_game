package main

import (
	"flag"
	"fmt"
	"os"

	"kalyria/internal/desktop"
)

func main() {
	saveDir := flag.String("save-dir", "saves", "directory for Kalyria save files")
	loadPath := flag.String("load", "", "path to a saved JSON chronicle to load on startup")
	seedVal := flag.Int64("seed", 0, "optional RNG seed for new games")
	flag.Parse()

	var seedPtr *int64
	if *seedVal != 0 {
		seedPtr = seedVal
	}

	app, err := desktop.NewApp(*saveDir, *loadPath, seedPtr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Kalyria desktop failed to initialize: %v\n", err)
		os.Exit(1)
	}
	if err := desktop.Run(app); err != nil {
		fmt.Fprintf(os.Stderr, "Kalyria desktop error: %v\n", err)
		os.Exit(1)
	}
}
