//go:build ignore

// The parent's recover does not see a panic raised in a child goroutine.
package main

import "time"

func main() {
	defer func() { println("recovered in parent", recover() != nil) }()
	go func() { panic("child exn") }()
	time.Sleep(time.Second)
}
