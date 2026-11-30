//go:build !darwin && !windows && !linux

package main

import "log"

func main() {
	log.Fatal("soppty: the interactive shell currently requires the macOS or Windows Viva backend")
}
