// Effects. An IO is a description: nothing happens until it is called.
package rt

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"time"
)

// IO yields a value, or a typed error (nil means success).
type IO[A any] func(Env) (A, any)

// Pure and Fail are the effects that already have their outcome.
func Pure[A any](v A) IO[A]   { return func(env Env) (A, any) { return v, nil } }
func Fail[A any](e any) IO[A] { return func(env Env) (A, any) { var zero A; return zero, e } }

// Map transforms what an effect produces.
func (m IO[A]) Map[B any](f func(A) B) IO[B] {
	return func(env Env) (B, any) {
		a, e := m(env)
		if e != nil {
			var zero B
			return zero, e
		}
		return f(a), nil
	}
}

// AndThen runs one effect and then the one chosen from its result: the meaning of `yield*`.
func (m IO[A]) AndThen[B any](f func(A) IO[B]) IO[B] {
	return func(env Env) (B, any) {
		a, e := m(env)
		if e != nil {
			var zero B
			return zero, e
		}
		return f(a)(env)
	}
}

// MapError restates an error in the caller's terms.
func (m IO[A]) MapError(f func(any) any) IO[A] {
	return func(env Env) (A, any) {
		a, e := m(env)
		if e != nil {
			e = f(e)
		}
		return a, e
	}
}

// Recover replaces a failed effect with another.
func (m IO[A]) Recover(f func(any) IO[A]) IO[A] {
	return func(env Env) (A, any) {
		a, e := m(env)
		if e != nil {
			return f(e)(env)
		}
		return a, nil
	}
}

// Attempt turns failure into a value, so a program must look at it.
func Attempt[A any](m IO[A]) IO[Result[A]] {
	return func(env Env) (Result[A], any) {
		a, e := m(env)
		if e != nil {
			return Err[A](e), nil
		}
		return Ok(a), nil
	}
}

// ForEach runs an effect per item, one after another.
func ForEach[T, B any](items List[T], f func(T) IO[B]) IO[List[B]] {
	return func(env Env) (List[B], any) {
		out := make([]B, 0, len(items.Items))
		for _, x := range items.Items {
			Check(env)
			v, e := f(x)(env)
			if e != nil {
				return List[B]{}, e
			}
			out = append(out, v)
		}
		return List[B]{Items: out}, nil
	}
}

// Run executes the program. Its error type is `never`, so an error here is a compiler bug.
// Profiling hooks: LANG_CPUPROFILE=file, LANG_MEMPROFILE=file, LANG_STATS=1, and
// LANG_TIMELIMIT=seconds, which ends the program there with its profiles written.
func Run[A any](main IO[A]) {
	// Immutable data makes much short-lived garbage. Collecting at twice the live heap, not
	// once, buys back a good part of the time for some memory; GOGC overrides.
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(200)
	}
	// Capture wall time BEFORE stopping CPU profile (pprof.StopCPUProfile sleeps ~100ms to flush),
	// and stop CPU profile BEFORE report() runs runtime.GC() / WriteHeapProfile() so GC/madvise
	// noise never pollutes CPU profiles.
	start := time.Now()
	var cpuFile *os.File
	if path := os.Getenv("LANG_CPUPROFILE"); path != "" {
		f, err := os.Create(path)
		if err != nil || pprof.StartCPUProfile(f) != nil {
			Trap("cannot write the CPU profile")
		}
		cpuFile = f
	}
	defer func() {
		elapsed := time.Since(start)
		if cpuFile != nil {
			pprof.StopCPUProfile()
			cpuFile.Close()
		}
		reportElapsed(elapsed)
	}()
	if limit, err := strconv.Atoi(os.Getenv("LANG_TIMELIMIT")); err == nil && limit > 0 {
		time.AfterFunc(time.Duration(limit)*time.Second, func() {
			elapsed := time.Since(start)
			pprof.StopCPUProfile() // writes what it has; does nothing if none was started
			reportElapsed(elapsed)
			os.Exit(124)
		})
	}
	defer func() {
		lost := flush()
		if p := recover(); p != nil {
			if _, stopped := p.(cancelled); stopped { // a server told to stop, and stopped
				return
			}
			fmt.Fprintln(os.Stderr, fmt.Sprint(p)+trace())
			os.Exit(2)
		}
		if lost != nil {
			fmt.Fprintln(os.Stderr, "cannot write the output:", lost)
			os.Exit(2)
		}
	}()
	if _, e := main(nil); e != nil {
		Trap(fmt.Sprintf("an error reached main: %v", e))
	}
}

// reportElapsed prints run time and allocation when LANG_STATS asks, and writes any heap profile.
func reportElapsed(elapsed time.Duration) {
	if os.Getenv("LANG_STATS") != "" {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Fprintf(os.Stderr, "stats ns=%d allocs=%d bytes=%d gc=%d\n", elapsed.Nanoseconds(), m.Mallocs, m.TotalAlloc, m.NumGC)
	}
	if path := os.Getenv("LANG_MEMPROFILE"); path != "" {
		if f, err := os.Create(path); err == nil {
			runtime.GC()
			pprof.WriteHeapProfile(f)
			f.Close()
		}
	}
}

// ---- console, clock, random, environment ----

var (
	out   = bufio.NewWriter(os.Stdout)
	outMu sync.Mutex
	in    = newStdinScanner()
	inMu  sync.Mutex
)

func newStdinScanner() *bufio.Scanner {
	s := bufio.NewScanner(os.Stdin)
	s.Buffer(make([]byte, 4096), maxInput)
	return s
}

// flush sends on what has been printed; the writer keeps the first error of any write.
func flush() error {
	outMu.Lock()
	defer outMu.Unlock()
	return out.Flush()
}

// warn writes a line about the program to standard error, after what it has printed so far.
func warn(message string) {
	outMu.Lock()
	defer outMu.Unlock()
	out.Flush()
	fmt.Fprintln(os.Stderr, message)
}

// Println writes one line; the values are separated by spaces.
func Println(values ...any) {
	outMu.Lock()
	defer outMu.Unlock()
	for i, v := range values {
		if i > 0 {
			out.WriteByte(' ')
		}
		switch v := v.(type) {
		case string:
			out.WriteString(v)
		default:
			out.WriteString(Text(v))
		}
	}
	out.WriteByte('\n')
}

// Print writes a line.
func Print(values ...any) IO[Unit] {
	return func(env Env) (Unit, any) { Println(values...); return Unit{}, nil }
}

// ReadLine reads standard input, as untrusted data.
func ReadLine() IO[Option[Untrusted]] {
	return func(env Env) (Option[Untrusted], any) {
		Check(env)
		inMu.Lock()
		defer inMu.Unlock()
		if !in.Scan() {
			return None[Untrusted](), nil
		}
		return Some(Untrusted{bytes.Clone(in.Bytes())}), nil
	}
}

// Now, Sleep and RandomBelow keep time and chance visible in types.
func Now() IO[Int] { return func(env Env) (Int, any) { return Int(time.Now().UnixMilli()), nil } }

// span is a non-negative number of milliseconds as a duration, clamped to MaxInt64 (`RT20`).
func span(millis Int) time.Duration {
	if millis <= 0 {
		return 0
	}
	return time.Duration(min(int64(millis), math.MaxInt64/int64(time.Millisecond))) * time.Millisecond
}

// Sleep waits, or stops waiting when its scope is cancelled.
func Sleep(millis Int) IO[Unit] {
	return func(env Env) (Unit, any) {
		timer := time.NewTimer(span(millis))
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-done(env):
			panic(cancelled{})
		}
		return Unit{}, nil
	}
}

// RandomBelow draws a number from 0 up to, not including, limit.
func RandomBelow(limit Int) IO[Int] {
	return func(env Env) (Int, any) {
		return Int(rand.Int64N(int64(limit))), nil
	}
}

// Environment reads a variable as untrusted input.
func Environment(name string) IO[Option[Untrusted]] {
	return func(env Env) (Option[Untrusted], any) {
		v, ok := os.LookupEnv(name)
		if !ok {
			return None[Untrusted](), nil
		}
		return Some(Untrusted{[]byte(v)}), nil
	}
}

// ---- files: a handle lives only inside `use` ----

// FileError lists the ways a file operation fails, so each must be handled.
type FileError interface{ isFileError() }
type NotFound struct{}
type Denied struct{}
type IOFailed struct{ Reason string }

// The kinds of file error.
func (NotFound) isFileError() {}
func (Denied) isFileError()   {}
func (IOFailed) isFileError() {}

// fileError classifies an operating system error.
func fileError(err error) any {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return NotFound{}
	case errors.Is(err, fs.ErrPermission):
		return Denied{}
	}
	return IOFailed{err.Error()}
}

// File is the handle behind both Reader and Writer, with a mutex so concurrent
// reads/writes within a scope cannot race on the kernel file offset (`RT15`).
type File struct {
	f          *os.File
	mu         *sync.Mutex
	appendOnly bool
}

const maxInput = 16 << 20

// Files are reached only through this root: no path, however built, leaves the
// directory the program runs in.
var sandbox = sync.OnceValues(func() (*os.Root, error) { return os.OpenRoot(".") })

// Read gives a whole file as untrusted data.
func (h File) Read() IO[Untrusted] {
	return func(env Env) (Untrusted, any) {
		if h.mu != nil {
			h.mu.Lock()
			defer h.mu.Unlock()
		}
		if _, err := h.f.Seek(0, io.SeekStart); err != nil {
			return Untrusted{}, fileError(err)
		}
		b, err := io.ReadAll(io.LimitReader(h.f, maxInput+1))
		if err != nil {
			return Untrusted{}, fileError(err)
		}
		if len(b) > maxInput {
			return Untrusted{}, IOFailed{"file too large"}
		}
		return Untrusted{b}, nil
	}
}

// ReadText reads a file that must be valid text.
func (h File) ReadText() IO[string] {
	return func(env Env) (string, any) {
		u, e := h.Read()(env)
		return strings.ToValidUTF8(string(u.data), "\uFFFD"), e
	}
}

// Write adds text at the file's position.
func (h File) Write(text string) IO[Unit] {
	return func(env Env) (Unit, any) {
		if h.mu != nil {
			h.mu.Lock()
			defer h.mu.Unlock()
		}
		if _, err := h.f.WriteString(text); err != nil {
			return Unit{}, fileError(err)
		}
		return Unit{}, nil
	}
}

// withFile opens, uses and always closes, checking Close() errors on writable handles (`RT15`).
func withFile[A any](path string, flag int, use func(File) IO[A]) IO[A] {
	return func(env Env) (A, any) {
		var zero A
		root, err := sandbox()
		if err != nil {
			return zero, fileError(err)
		}
		f, err := root.OpenFile(path, flag, 0o644)
		if err != nil {
			return zero, fileError(err)
		}
		closed := false
		defer func() {
			if !closed {
				f.Close()
			}
		}()
		h := File{f: f, mu: &sync.Mutex{}, appendOnly: flag&os.O_APPEND != 0}
		res, e := use(h)(env)
		closed = true
		closeErr := f.Close()
		if e == nil && flag != os.O_RDONLY && closeErr != nil {
			return zero, fileError(closeErr)
		}
		return res, e
	}
}

// Reading opens a file for reading only.
func Reading[A any](path string, use func(File) IO[A]) IO[A] {
	return withFile(path, os.O_RDONLY, use)
}

// Writing creates or empties a file and opens it.
func Writing[A any](path string, use func(File) IO[A]) IO[A] {
	return withFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, use)
}

// Appending keeps what the file holds; what is written goes after it.
func Appending[A any](path string, use func(File) IO[A]) IO[A] {
	return withFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, use)
}

// Retype is an effect that never gives a value, held as one of the type it stands for.
func Retype[B, A any](work IO[A]) IO[B] {
	return func(env Env) (B, any) {
		_, failed := work(env)
		var none B
		return none, failed
	}
}
