//go:build ignore

package main

func m[F[_] any, A, B any](fa F[A], f func(A) B) F[B] { panic("") }

func main() {}
