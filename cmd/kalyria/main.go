package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"kalyria/internal/cli"
)

func main() {
	noColor := flag.Bool("no-color", false, "Disable ANSI terminal colors.")
	loadPath := flag.String("load", "", "Load a saved game JSON file directly.")
	serveSock := flag.String("serve", "", "Serve an interactive step-by-step session on a Unix domain socket.")
	connectSock := flag.String("connect", "", "Connect to a running --serve session socket (peek current screen, or pass --send).")
	saveDir := flag.String("save-dir", "saves", "Directory for saved chronicle JSON files.")
	mapDir := flag.String("map-dir", "maps", "Directory for generated SVG reference maps.")

	var sendInputs []string
	sendSet := false
	flag.Func("send", "Send an input line to a --connect session (may be repeated for a sequence of menu choices).", func(s string) error {
		sendInputs = append(sendInputs, s)
		sendSet = true
		return nil
	})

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

	if *connectSock != "" {
		req := cli.SessionRequest{Action: "peek"}
		if sendSet {
			req.Action = "send"
			req.Inputs = sendInputs
		}
		resp, err := cli.ConnectSession(*connectSock, req)
		if err != nil {
			fmt.Fprintf(os.Stderr, "session error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(resp.Output)
		if resp.PausedEarly {
			fmt.Println("\n[Paused early at interactive prompt — remaining batched inputs were not sent]")
		}
		if resp.Done {
			fmt.Println("\n[Game session ended]")
		}
		return
	}

	cfg := cli.Config{
		UseColor: !*noColor,
		SaveDir:  *saveDir,
		MapDir:   *mapDir,
		In:       os.Stdin,
		Out:      os.Stdout,
	}

	if *serveSock != "" {
		if err := cli.ServeSession(*serveSock, cfg, *loadPath, seedPtr); err != nil {
			fmt.Fprintf(os.Stderr, "serve error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	app := cli.New(cfg)
	app.Run(*loadPath, seedPtr)
}
