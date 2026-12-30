// Both ways, for the checks written from real fixes.
package main

import (
	"context"
	"os"
)

func use(...any) {}

type item struct{ n int }

type queue struct{ q []*item }

// want: popped-slot-kept
func (h *queue) pop() *item {
	n := len(h.q)
	x := h.q[n-1]
	h.q = h.q[:n-1]
	return x
}

// silent: popped-slot-kept
func (h *queue) popCleared() *item {
	n := len(h.q)
	x := h.q[n-1]
	h.q[n-1] = nil
	h.q = h.q[:n-1]
	return x
}

// want: sender-left-blocked
func f3(ctx context.Context) {
	ch := make(chan error)
	go func() { ch <- nil }()
	select {
	case <-ch:
	case <-ctx.Done():
	}
}

// silent: sender-left-blocked
func f4(ctx context.Context) {
	ch := make(chan error, 1)
	go func() { ch <- nil }()
	select {
	case <-ch:
	case <-ctx.Done():
	}
	all := make(chan error)
	go func() { all <- nil }()
	<-all
}

// want: write-error-ignored
func f7(f *os.File) {
	f.Sync()
	f.WriteString("x")
	f.Close()
}

// silent: write-error-ignored
func f8(name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	f.Close()
	g, err := os.Create(name)
	if err != nil {
		return err
	}
	g.WriteString("x")
	return g.Close()
}

// silent: popped-slot-kept
func (h *queue) popZeroed() *item {
	var zero *item
	x := h.q[0]
	copy(h.q, h.q[1:])
	h.q[len(h.q)-1] = zero
	h.q = h.q[:len(h.q)-1]
	return x
}

// the other arm waits for the sender itself
// silent: sender-left-blocked
func drained(ctx context.Context) {
	ch := make(chan error)
	go func() { ch <- nil }()
	select {
	case <-ch:
	case <-ctx.Done():
		<-ch
	}
}

// silent: sender-left-blocked
func drainedAfter(ctx context.Context) {
	ch := make(chan error)
	go func() { ch <- nil }()
	select {
	case <-ch:
		return
	case <-ctx.Done():
	}
	<-ch
}

func main() {}
