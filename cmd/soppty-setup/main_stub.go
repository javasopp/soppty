//go:build !windows || !setupbundle

package main

import "fmt"

func main() {
	fmt.Println("soppty-setup is built with -tags setupbundle on Windows")
}
