package main

import "os"

var version = defaultVersion

const defaultVersion = "dev"

func main() {
	os.Exit(Run(os.Args, version))
}
