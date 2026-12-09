package main

import (
	"fmt"
	"os"
)

const (
	networkName = "KRYPTON"
	nativeCoin  = "KPT"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version":
			fmt.Println("kryptond: development scaffold (not a functioning blockchain node)")
			return
		case "help", "--help", "-h":
			fmt.Println("KRYPTON node scaffold")
			fmt.Println("Commands: help, version")
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown command: %s\nUse 'kryptond help'.\n", os.Args[1])
			os.Exit(2)
		}
	}

	fmt.Printf("%s (%s) — development scaffold only\n", networkName, nativeCoin)
	fmt.Println("Consensus, mining, transaction processing, and EVM execution are not implemented.")
	fmt.Println("Run 'kryptond help' for available scaffold commands.")
}
