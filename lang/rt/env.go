// What travels with a running IO: the services provided around it, and whether it has been
// told to stop. Go has no goroutine-local state, so it is passed along explicitly.
package rt

import (
	"context"
	"fmt"
	"os"
)

// Env is nil for a program that has neither.
type Env *frame

// frame is the context an effect runs in: its services and cancellation.
type frame struct {
	services *binding
	stop     context.Context
}

// binding is one provided service.
type binding struct {
	name  string
	value any
	outer *binding
}

// servicesOf finds the services in scope.
func servicesOf(env Env) *binding {
	if env == nil {
		return nil
	}
	return env.services
}

// contextOf finds the cancellation in scope.
func contextOf(env Env) context.Context {
	if env == nil || env.stop == nil {
		return context.Background()
	}
	return env.stop
}

// done is closed when the work must stop; it is nil, and never chosen, when nothing can stop it.
func done(env Env) <-chan struct{} {
	if env == nil || env.stop == nil {
		return nil
	}
	return env.stop.Done()
}

// stoppable adds cancellation for a concurrent branch.
func stoppable(env Env, stop context.Context) Env { return &frame{servicesOf(env), stop} }

// cancelled unwinds work that was told to stop. It is not an error of the language: no
// program can see it, and deferred closes run as it passes.
type cancelled struct{}

// Check is a point where work that was told to stop does so. Loops call it every turn, so
// the case where nothing can stop them is a single test, inlined.
func Check(env Env) {
	if env != nil && env.stop != nil {
		check(env)
	}
}

// check stops a cancelled task at its next step.
func check(env Env) {
	select {
	case <-done(env):
		panic(cancelled{})
	default:
	}
}

// guarded runs work and reports whether it was stopped. Any other panic goes on.
func guarded(work func()) (stopped bool) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(cancelled); !ok {
				panic(p)
			}
			stopped = true
		}
	}()
	work()
	return false
}

// taskTrap carries a panic caught inside a child goroutine together with the child's
// stack trace, so callers (`Both`, `Parallel`, `Scope`, `Fiber.Join`) can re-panic on
// the parent goroutine instead of calling `os.Exit(2)` and killing an entire server (`RT4`).
type taskTrap struct{ msg string }

func (t taskTrap) String() string { return t.msg }

// captureTrap runs work inside a task goroutine, returning any non-cancellation panic
// formatted with the task's stack trace so the parent task/handler can recover or crash cleanly.
func captureTrap(work func()) (trapped any) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(cancelled); ok {
				return
			}
			if tt, ok := p.(taskTrap); ok {
				trapped = tt
			} else {
				trapped = taskTrap{fmt.Sprint(p) + trace()}
			}
		}
	}()
	guarded(work)
	return nil
}

// inTask runs work on a detached goroutine when no parent goroutine can receive a panic.
func inTask(work func()) {
	if trapped := captureTrap(work); trapped != nil {
		warn(fmt.Sprint(trapped))
		os.Exit(2)
	}
}

// Service is the key to one of the services.
type Service[S any] struct{ name string }

// NewService declares a dependency to be provided later.
func NewService[S any](name string) Service[S] { return Service[S]{name} }

// Use asks for a service, and Provide supplies it to an effect, as dependency injection.
func (s Service[S]) Use() IO[S] {
	return func(env Env) (S, any) {
		for b := servicesOf(env); b != nil; b = b.outer {
			if b.name == s.name {
				return b.value.(S), nil
			}
		}
		Trap("a service was used that nothing provided") // tsc rules this out
		panic(0)
	}
}

// Provide runs work with this implementation of the service in its environment.
func (s Service[S]) Provide[A any](implementation S, work IO[A]) IO[A] {
	return func(env Env) (A, any) {
		var stop context.Context
		if env != nil {
			stop = env.stop
		}
		return work(&frame{&binding{s.name, implementation, servicesOf(env)}, stop})
	}
}

// Deferred builds an effect when it is run, so that the functions in it are made under the
// context they will run in, and notice its cancellation.
func Deferred[A any](build func(Env) IO[A]) IO[A] {
	return func(env Env) (A, any) { return build(env)(env) }
}
