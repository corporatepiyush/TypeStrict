//go:build ignore

package main

type Functor interface{ Map[B any](func(int) B) }

func main() {}
