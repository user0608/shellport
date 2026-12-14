package main

import (
	"flag"
	"fmt"
)

var version = "dev"

func main() {
	var showVersion bool
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.BoolVar(&showVersion, "v", false, "Print version and exit")
	flag.Parse()
	if showVersion {
		fmt.Println("ShellPort", version)
		return
	}
	fmt.Println("ShellPort is under development.")
}
