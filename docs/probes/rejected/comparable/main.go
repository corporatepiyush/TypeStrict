//go:build ignore

package main

type F struct{ f func() }

func eq[A comparable](a, b A) bool { return a == b }

func main() { eq(F{}, F{}) }
