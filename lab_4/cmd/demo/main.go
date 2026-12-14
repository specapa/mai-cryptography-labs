package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 0:
		if err := runRoots(); err != nil {
			return err
		}
		return runExchange()
	case len(args) == 1 && args[0] == "roots":
		return runRoots()
	case len(args) == 1 && args[0] == "exchange":
		return runExchange()
	case len(args) == 1 && args[0] == "exchange-peer":
		return runExchangePeer(os.Stdin, os.Stdout)
	case len(args) == 2 && args[0] == "roots":
		modulus, err := strconv.ParseUint(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid modulus %q: %w", args[1], err)
		}
		return printRoots(modulus)
	default:
		return fmt.Errorf("usage: demo [roots [modulus] | exchange]")
	}
}
