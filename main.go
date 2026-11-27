package main

import (
	"os"

	"dissert.nucleofusion.com/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
