//go:build ignore

package main

func main() { id := func[A any](x A) A { return x }; _ = id }
