package main

import (
	"fmt"
	"os"
)

const (
	NetworkName = "RANDOM Network"
	BinaryName  = "randomd"
)

func main() {
	fmt.Println("================================")
	fmt.Println("       RANDOM NETWORK")
	fmt.Println("================================")
	fmt.Println("Node:", BinaryName)
	fmt.Println("Network:", NetworkName)
	fmt.Println("Status: application bootstrap")
	fmt.Println("================================")

	if len(os.Args) > 1 && os.Args[1] == "version" {
		tln("RANDOM node: development build")

	}

	fmt.Println("Cosmos SDK application integration is pending.")
}
