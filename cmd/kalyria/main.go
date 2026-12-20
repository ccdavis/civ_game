package main

import (
	"flag"
	"os"
	"strconv"

	"kalyria/internal/cli"
)

func main() {
	noColor := flag.Bool("no-color", false, "Disable ANSI terminal colors.")
	loadPath := flag.String("load", "", "Load a saved game JSON file directly.")
	var seedVal int64
	seedSet := false
	flag.Func("seed", "Set a deterministic random seed for a new game.", func(s string) error {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return err
		}
		seedVal = v
		seedSet = true
		return nil
	})
	flag.Parse()

	var seedPtr *int64
	if seedSet {
		seedPtr = &seedVal
	}

	app := cli.New(cli.Config{
		UseColor: !*noColor,
		In:       os.Stdin,
		Out:      os.Stdout,
	})
	app.Run(*loadPath, seedPtr)
}
