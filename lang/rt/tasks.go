// Concurrency: fibers that cannot outlive their scope, channels, and transactions.
package rt

import (
	"context"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
)

// Fiber is a running concurrent task and, later, its result.
type Fiber[A any] struct {
	done    chan struct{}
	value   A
	err     any
	trapped any // non-nil if the forked task trapped (`RT4`)
	stopped bool
	joined  atomic.Bool // someone received its result, so its error/trap is theirs
	order   int         // which fork of its scope it was
}

// Join waits for a task's result.
func (f *Fiber[A]) Join() IO[A] {
	return func(env Env) (A, any) {
		select {
		case <-f.done:
		case <-done(env):
			panic(cancelled{})
		}
		// RT17: mark joined ONLY after receiving f.done so timing out before completion
		// never suppresses unheard-error reporting on Scope exit.
		f.joined.Store(true)
		if f.trapped != nil {
			panic(f.trapped)
		}
		if f.stopped {
			Check(env) // whoever could stop it has stopped the one joining too
		}
		return f.value, f.err
	}
}

// A fiber lives as long as its scope, so it stops when the scope is told to, whatever was
// around the fork; it sees the services of the place it was forked.
type Scope struct {
	wg    *sync.WaitGroup
	env   Env
	tasks *forks
}

// forks are a scope's tasks that failed or were stopped, kept so that no failure among them
// goes unsaid. One that ended well is let go: a scope may live as long as the program.
type forks struct {
	mu   sync.Mutex
	made int
	all  []ending
}

// ending is what a scope asks of a task it kept.
type ending interface {
	unheard() any
	trappedVal() any
	cut() bool
	forked() int
	wasJoined() bool
}

func (f *Fiber[A]) forked() int     { return f.order }
func (f *Fiber[A]) wasJoined() bool { return f.joined.Load() }
func (f *Fiber[A]) trappedVal() any {
	if f.joined.Load() {
		return nil
	}
	return f.trapped
}

// unheard is the error of a task that failed and that nobody joined.
func (f *Fiber[A]) unheard() any {
	if f.stopped || f.joined.Load() {
		return nil
	}
	return f.err
}

// stopped reports that a task did not run to its end.
func (t *forks) stopped() bool {
	for _, f := range t.all {
		if f.cut() {
			return true
		}
	}
	return false
}

func (f *Fiber[A]) cut() bool { return f.stopped }

// say writes each unheard error, as Haskell does for a forked thread's: nothing fails silently.
// They are said in the order the tasks were forked, not the order they ended.
// Returns the first unjoined task trap (if any) so Scoped re-panics on its caller (`RT4`).
func (t *forks) say() (firstTrap any) {
	slices.SortFunc(t.all, func(a, b ending) int { return a.forked() - b.forked() })
	for _, f := range t.all {
		if tr := f.trappedVal(); tr != nil && firstTrap == nil {
			firstTrap = tr
		}
		if err := f.unheard(); err != nil {
			warn("a forked task failed and nobody joined it: " + showText(err))
		}
	}
	return firstTrap
}

// Fork starts a task that cannot outlive its scope.
func (s Scope) Fork[A any](work IO[A]) IO[*Fiber[A]] {
	return func(env Env) (*Fiber[A], any) {
		f := &Fiber[A]{done: make(chan struct{})}
		s.tasks.mu.Lock()
		s.tasks.made++
		f.order = s.tasks.made
		s.tasks.mu.Unlock()
		inner := stoppable(env, contextOf(s.env))
		s.wg.Go(func() {
			defer close(f.done)
			f.trapped = captureTrap(func() { f.stopped = guarded(func() { f.value, f.err = work(inner) }) })
			if f.trapped != nil || f.stopped || f.err != nil {
				s.tasks.mu.Lock()
				// RT17: evict already-joined entries in long-lived scopes to prevent unbounded growth.
				if len(s.tasks.all) >= 64 {
					s.tasks.all = slices.DeleteFunc(s.tasks.all, func(e ending) bool { return e.wasJoined() })
				}
				if !f.joined.Load() {
					s.tasks.all = append(s.tasks.all, f)
				}
				s.tasks.mu.Unlock()
			}
		})
		return f, nil
	}
}

// Scoped returns only after every fiber forked inside it has finished.
func Scoped[A any](body func(Scope) IO[A]) IO[A] {
	return func(env Env) (A, any) {
		var wg sync.WaitGroup
		stop, cancel := context.WithCancel(contextOf(env))
		finished := false
		tasks := &forks{}
		defer func() {
			// a body that ends well waits for its tasks; one that fails or is stopped
			// stops them first, or a task that waits for ever would keep the scope open
			if !finished {
				cancel()
			}
			wg.Wait()
			cancel()
			trapped := tasks.say()
			// RT4: propagate any unjoined child trap to the caller so server handlers can
			// recover cleanly instead of os.Exit(2) terminating the entire server.
			if trapped != nil {
				panic(trapped)
			}
			// stopped from outside while waiting for its tasks: the scope did not finish, however
			// its body ended, so whoever stopped it is told
			if finished && contextOf(env).Err() != nil && tasks.stopped() {
				panic(cancelled{})
			}
		}()
		value, err := body(Scope{&wg, stoppable(env, stop), tasks})(env)
		finished = err == nil
		return value, err
	}
}

// Both runs two effects at once and stops the other if one fails: at its next wait, or its
// next turn of a loop.
func Both[A, B, R any](first IO[A], second IO[B], pair func(A, B) R) IO[R] {
	return func(env Env) (R, any) {
		var (
			wg             sync.WaitGroup
			a              A
			b              B
			aError, bError any
			bTrap          any
		)
		stop, cancel := context.WithCancel(contextOf(env))
		// run last first: a trap in this task stops the other branch, then waits for it
		defer wg.Wait()
		defer cancel()
		branch := stoppable(env, stop)
		wg.Go(func() {
			if tr := captureTrap(func() {
				guarded(func() {
					if b, bError = second(branch); bError != nil {
						cancel()
					}
				})
			}); tr != nil {
				bTrap = tr
				cancel()
			}
		})
		guarded(func() {
			if a, aError = first(branch); aError != nil {
				cancel()
			}
		})
		wg.Wait()
		if bTrap != nil {
			panic(bTrap) // RT4: re-panic on caller goroutine instead of os.Exit(2)
		}
		Check(env) // stopped from further out: neither side has a result
		var zero R
		if aError != nil {
			return zero, aError
		}
		if bError != nil {
			return zero, bError
		}
		return pair(a, b), nil
	}
}

// Parallel runs an effect per item concurrently, keeping the order of results. When one
// fails the rest are told to stop. Each item has a task of its own, since items may wait on
// one another.
func Parallel[T, B any](items List[T], f func(T) IO[B]) IO[List[B]] {
	return func(env Env) (List[B], any) {
		out := make([]B, len(items.Items))
		errs := make([]any, len(items.Items))
		var firstTrap atomic.Pointer[any]
		stop, cancel := context.WithCancel(contextOf(env))
		defer cancel()
		branch := stoppable(env, stop)
		var wg sync.WaitGroup
		for i, x := range items.Items {
			wg.Go(func() {
				if tr := captureTrap(func() {
					guarded(func() {
						if out[i], errs[i] = f(x)(branch); errs[i] != nil {
							cancel()
						}
					})
				}); tr != nil {
					firstTrap.CompareAndSwap(nil, &tr)
					cancel()
				}
			})
		}
		wg.Wait()
		if tr := firstTrap.Load(); tr != nil {
			panic(*tr) // RT4: re-panic on caller goroutine instead of os.Exit(2)
		}
		Check(env) // stopped from further out
		for _, e := range errs {
			if e != nil {
				return List[B]{}, e
			}
		}
		return List[B]{Items: out}, nil
	}
}

// Channel never closes its data channel, so a send can never panic.
type Channel[T any] struct {
	data chan T
	*closing
}

// closing ends a channel in two steps: senders give up at closed; receivers stop waiting at
// sealed, when no send is still under way, so that what one has put in is not missed.
type closing struct {
	closed, sealed chan struct{}
	sending        sync.RWMutex // held for reading while a send is under way
	once           sync.Once
}

// Closed is the error of sending on a closed channel.
type Closed struct{}

const maxCapacity = 1 << 20 // the buffer is allocated at once

// NewChannel makes a bounded queue between tasks.
func NewChannel[T any](capacity Int) IO[Channel[T]] {
	return func(env Env) (Channel[T], any) {
		if capacity > maxCapacity {
			Trap("a channel holds at most 1048576 items")
		}
		return Channel[T]{make(chan T, capacity), &closing{closed: make(chan struct{}), sealed: make(chan struct{})}}, nil
	}
}

// Send waits for room, and gives up if the task is cancelled.
func (c Channel[T]) Send(v T) IO[Unit] {
	return func(env Env) (Unit, any) {
		c.sending.RLock()
		defer c.sending.RUnlock()
		select {
		case <-c.closed:
			return Unit{}, Closed{}
		default:
		}
		select {
		case c.data <- v:
			return Unit{}, nil
		case <-c.closed:
			return Unit{}, Closed{}
		case <-done(env):
			panic(cancelled{})
		}
	}
}

// drain takes what was sent before a channel closed.
func (c Channel[T]) drain() Option[T] {
	select {
	case v := <-c.data:
		return Some(v)
	default:
		return None[T]()
	}
}

// Receive gives the next value, or none once closed and empty.
func (c Channel[T]) Receive() IO[Option[T]] {
	return func(env Env) (Option[T], any) {
		select {
		case v := <-c.data:
			return Some(v), nil
		case <-c.sealed:
			return c.drain(), nil
		case <-done(env):
			panic(cancelled{})
		}
	}
}

// Close ends a channel once.
func (c Channel[T]) Close() IO[Unit] {
	return func(env Env) (Unit, any) {
		c.once.Do(func() {
			close(c.closed) // wakes the senders that are waiting for room
			c.sending.Lock()
			defer c.sending.Unlock()
			close(c.sealed)
		})
		return Unit{}, nil
	}
}

// Select takes from whichever channel is ready first.
func Select[T, A any](channels List[Channel[T]], then func(Option[T], Int) IO[A]) IO[A] {
	return func(env Env) (A, any) {
		if len(channels.Items) == 0 {
			Trap("select over no channels")
		}
		if len(channels.Items) <= 2 {
			// written out: the reflective form below allocates on every wait
			value, index, got := selectFew(env, channels.Items)
			if got {
				return then(Some(value), index)(env)
			}
			return then(channels.Items[index].drain(), index)(env)
		}
		cases := make([]reflect.SelectCase, 0, 2*len(channels.Items))
		for _, c := range channels.Items {
			cases = append(cases,
				reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c.data)},
				reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c.sealed)})
		}
		if stop := done(env); stop != nil {
			cases = append(cases, reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(stop)})
		}
		chosen, value, _ := reflect.Select(cases)
		if chosen == 2*len(channels.Items) {
			panic(cancelled{})
		}
		index := chosen / 2
		if chosen%2 == 0 {
			return then(Some(value.Interface().(T)), Int(index))(env)
		}
		return then(channels.Items[index].drain(), Int(index))(env)
	}
}

// selectFew waits on one or two channels: the value, which channel, and whether it was a value
// rather than the channel closing.
func selectFew[T any](env Env, channels []Channel[T]) (value T, index Int, got bool) {
	one, stop := channels[0], done(env) // a nil `stop` is never ready
	var data chan T                     // nil channels, never ready, where there is only one
	var sealed chan struct{}
	if len(channels) == 2 {
		data, sealed = channels[1].data, channels[1].sealed
	}
	select {
	case value = <-one.data:
		return value, 0, true
	case <-one.sealed:
		return value, 0, false
	case value = <-data:
		return value, 1, true
	case <-sealed:
		return value, 1, false
	case <-stop:
		panic(cancelled{})
	}
}

// Timeout_ stops the work when the time is up and returns only once it has stopped, so
// nothing of it runs on. Work stops where it waits and at each turn of a loop; a result that
// arrives anyway is kept.
func Timeout_[A any](millis Int, work IO[A]) IO[Option[A]] {
	return func(env Env) (Option[A], any) {
		stop, cancel := context.WithTimeout(contextOf(env), span(millis))
		defer cancel()
		var value A
		var err any
		if guarded(func() { value, err = work(stoppable(env, stop)) }) {
			Check(env) // stopped from further out
			return None[A](), nil
		}
		if err != nil {
			return None[A](), err
		}
		return Some(value), nil
	}
}

// wakeTransactions makes every waiting transaction look again, at whether it should stop too.
func wakeTransactions() {
	stmLock.Lock()
	defer stmLock.Unlock()
	stmChanged.Broadcast()
}

// ---- transactions: one lock, buffered writes, retry waits for a commit ----

var (
	stmLock    sync.Mutex
	stmChanged = sync.NewCond(&stmLock)
)

// Tx lists the cells one transaction has written. One lock lets one transaction run at a
// time, so each cell holds its own pending value and there is one Tx, used again and again.
type Tx struct{ written []pending }

// pending is a cell with a value waiting for the transaction to commit or be dropped.
type pending interface{ settle(keep bool) }

var theTx Tx

// finish applies every write of the transaction, or forgets them all.
func (tx *Tx) finish(keep bool) {
	for _, c := range tx.written {
		c.settle(keep)
	}
	clear(tx.written)
	tx.written = tx.written[:0]
}

// retrySignal unwinds a transaction that asked to wait.
type retrySignal struct{}

// STM is a step of a transaction over shared cells.
type STM[A any] func(*Tx) A

// Ref is a shared cell readable only inside a transaction.
type Ref[T any] struct{ cell *cell[T] }

// cell holds a Ref's value, and the one the running transaction wrote over it.
type cell[T any] struct {
	value, next T
	dirty       bool
}

// settle keeps or drops what a transaction wrote to this cell.
func (c *cell[T]) settle(keep bool) {
	if keep {
		c.value = c.next
	}
	var zero T
	c.next, c.dirty = zero, false // let go of what it held
}

// Map and AndThen compose transaction steps.
func (m STM[A]) Map[B any](f func(A) B) STM[B] { return func(tx *Tx) B { return f(m(tx)) } }

// AndThen runs a second step, chosen by what the first gave, in the same transaction.
func (m STM[A]) AndThen[B any](f func(A) STM[B]) STM[B] {
	return func(tx *Tx) B { return f(m(tx))(tx) }
}

// NewRef creates a cell.
func NewRef[T any](initial T) STM[Ref[T]] {
	return func(*Tx) Ref[T] { return Ref[T]{&cell[T]{value: initial}} }
}

// Done and Retry finish a step, or ask to run again after something changes.
func Done[A any](v A) STM[A] { return func(*Tx) A { return v } }
func Retry[A any]() STM[A]   { return func(*Tx) A { panic(retrySignal{}) } }

// Read sees this transaction's own write first.
func (r Ref[T]) Read() STM[T] {
	return func(*Tx) T {
		if r.cell.dirty {
			return r.cell.next
		}
		return r.cell.value
	}
}

// Write buffers a new value until commit.
func (r Ref[T]) Write(v T) STM[Unit] {
	return func(tx *Tx) Unit {
		if !r.cell.dirty {
			r.cell.dirty = true
			tx.written = append(tx.written, r.cell)
		}
		r.cell.next = v
		return Unit{}
	}
}

// Update changes a cell's value from its current one.
func (r Ref[T]) Update(f func(T) T) STM[Unit] {
	return func(tx *Tx) Unit { return r.Write(f(r.Read()(tx)))(tx) }
}

// attempt runs a transaction once, catching its request to retry.
func attempt[A any](m STM[A], tx *Tx) (value A, retried bool) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(retrySignal); !ok {
				panic(p)
			}
			retried = true
		}
	}()
	return m(tx), false
}

// Atomically runs a transaction as one indivisible step, which rules out lock-order deadlocks.
func Atomically[A any](m STM[A]) IO[A] {
	return func(env Env) (A, any) {
		stmLock.Lock()
		defer stmLock.Unlock()
		var release func() bool // set once this transaction has had to wait
		defer func() {
			if release != nil {
				release()
			}
		}()
		// a trap inside the transaction must not leave its writes behind
		defer theTx.finish(false)
		for {
			value, retried := attempt(m, &theTx)
			if !retried {
				wrote := len(theTx.written) > 0
				theTx.finish(true)
				if wrote {
					stmChanged.Broadcast()
				}
				return value, nil
			}
			theTx.finish(false)
			if stop := contextOf(env); release == nil && stop.Done() != nil {
				// whoever stops this task must wake it, or it sleeps until some other commit
				release = context.AfterFunc(stop, wakeTransactions)
			}
			Check(env)
			stmChanged.Wait()
			Check(env)
		}
	}
}

// Together runs every step at once; each writes its own part of the result, so none shares
// memory with another. The first failure stops the rest, and is the one of the earliest step.
func Together[R any](steps ...func(Env, *R) any) IO[R] {
	return func(env Env) (R, any) {
		var (
			wg   sync.WaitGroup
			out  R
			none R
		)
		failed := make([]any, len(steps))
		stop, cancel := context.WithCancel(contextOf(env))
		defer wg.Wait() // after cancel, so that a trap in the first step ends the others
		defer cancel()
		branch := stoppable(env, stop)
		run := func(i int) {
			guarded(func() {
				if failed[i] = steps[i](branch, &out); failed[i] != nil {
					cancel()
				}
			})
		}
		for i := 1; i < len(steps); i++ {
			wg.Go(func() { inTask(func() { run(i) }) })
		}
		run(0)
		wg.Wait()
		Check(env) // stopped from further out: no step has a result
		for _, e := range failed {
			if e != nil {
				return none, e
			}
		}
		return out, nil
	}
}
