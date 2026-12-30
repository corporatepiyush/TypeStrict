//go:build ignore

package main

type T interface{ is() }
type F struct{ f func() }

func (F) is() {}

func main() { var a, b T = F{}, F{}; println(a == b) }
