package rt

import (
	"bufio"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// A send that says it succeeded is received, however close runs beside it.
func TestSendBesideCloseIsNotLost(t *testing.T) {
	for range 20000 {
		c, _ := NewChannel[int](1)(nil)
		var sent atomic.Bool
		var wg sync.WaitGroup
		wg.Go(func() { _, err := c.Send(1)(nil); sent.Store(err == nil) })
		wg.Go(func() { c.Close()(nil) })
		received := 0
		for {
			v, _ := c.Receive()(nil)
			if !v.Some {
				break
			}
			received++
		}
		wg.Wait()
		if sent.Load() && received == 0 {
			t.Fatal("a send succeeded and its value was never received")
		}
	}
}

// A trap in one branch of `Both` or `Together` does not leave the other running.
func TestTrapEndsTheOtherBranch(t *testing.T) {
	forever := func(ended *atomic.Bool, started chan struct{}) IO[int] {
		return func(env Env) (int, any) {
			defer ended.Store(true)
			close(started)
			for {
				Check(env)
			}
		}
	}
	for name, run := range map[string]func(*atomic.Bool){
		"Both": func(ended *atomic.Bool) {
			started := make(chan struct{})
			trap := IO[int](func(Env) (int, any) { <-started; panic("trap") })
			Both(trap, forever(ended, started), func(a, b int) int { return a })(nil)
		},
		"Together": func(ended *atomic.Bool) {
			started := make(chan struct{})
			Together(func(Env, *int) any { <-started; panic("trap") },
				func(env Env, out *int) any { _, err := forever(ended, started)(env); return err })(nil)
		},
	} {
		var ended atomic.Bool
		func() {
			defer func() { recover() }()
			run(&ended)
		}()
		if !ended.Load() {
			t.Errorf("%s: the other branch is still running", name)
		}
	}
}

// Workers that fail in different ways are reported, not turned into another failure.
func TestWorkersFailingDifferently(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no failure reached the caller")
		}
	}()
	var both sync.WaitGroup
	both.Add(2)
	pieces(2*piece, func(i, _, _ int) {
		both.Done()
		both.Wait()
		if i == 0 {
			panic("a text")
		}
		panic(42)
	})
}

// A scope that lives long keeps no task that ended well.
func TestScopeForgetsFinishedTasks(t *testing.T) {
	var kept int
	Scoped(func(s Scope) IO[int] {
		return func(env Env) (int, any) {
			for range 1000 {
				f, _ := s.Fork(IO[int](func(Env) (int, any) { return 1, nil }))(env)
				f.Join()(env)
			}
			s.wg.Wait()
			kept = s.tasks.held()
			return 0, nil
		}
	})(nil)
	if kept != 0 {
		t.Fatalf("%d finished tasks are still held", kept)
	}
}

// Tasks may read standard input at once.
func TestReadLinesTogether(t *testing.T) {
	was := in
	defer func() { in = was }()
	in = bufio.NewScanner(strings.NewReader(strings.Repeat("a line\n", 2000)))
	var read atomic.Int64
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for {
				v, _ := ReadLine()(nil)
				if !v.Some {
					return
				}
				read.Add(1)
			}
		})
	}
	wg.Wait()
	if read.Load() != 2000 {
		t.Fatalf("read %d lines of 2000", read.Load())
	}
}

// held is how many tasks a scope still keeps.
func (t *forks) held() int { return len(t.all) }
