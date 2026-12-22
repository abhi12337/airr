// Command airr checks AI agents before they ship. It stays thin: all logic lives in internal/.
package main

import (
	"fmt"
	"os"

	"github.com/abhi12337/airr/internal/cli"
)

const version = "0.1.0-dev"

func main() {
	if len(os.Args) < 2 {
		cli.Usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version", "--version":
		fmt.Println("airr", version)
	case "test":
		os.Exit(cli.Test(os.Args[2:], version))
	default:
		cli.Usage()
		os.Exit(2)
	}
}
