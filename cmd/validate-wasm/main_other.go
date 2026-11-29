//go:build !(js && wasm)

// Command validate-wasm only does something when built for GOOS=js GOARCH=wasm.
package main

func main() {}
