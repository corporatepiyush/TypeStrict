package rt

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// SocketError lists the ways a connection fails.
type SocketError interface{ isSocketError() }
type SocketRefused struct{}
type SocketClosed struct{}
type SocketTimedOut struct{}
type SocketTooLong struct{}
type SocketFailed struct{ Reason string }

// The kinds of socket error.
func (SocketRefused) isSocketError()  {}
func (SocketClosed) isSocketError()   {}
func (SocketTimedOut) isSocketError() {}
func (SocketTooLong) isSocketError()  {}
func (SocketFailed) isSocketError()   {}

// socketState is a connection, its read buffer and its per-op deadline,
// synchronized separately for reads and writes so concurrent tasks cannot race (`RT9`).
type socketState struct {
	c       net.Conn
	r       *bufio.Reader
	limit   atomic.Int64 // nanoseconds for each read and write; zero for none
	readMu  sync.Mutex
	writeMu sync.Mutex
}

// Socket is a TCP connection usable only inside the block that opened it.
type Socket struct{ s *socketState }

const maxConnections = 4096

// newSocket wraps a connection with a reader.
func newSocket(c net.Conn) Socket {
	return Socket{&socketState{c: c, r: bufio.NewReaderSize(c, 16<<10)}}
}

// socketError also notices that the work was cancelled, which closes sockets under it.
func socketError(env Env, err error) any {
	Check(env)
	var netError net.Error
	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, net.ErrClosed),
		errors.Is(err, syscall.EPIPE), errors.Is(err, syscall.ECONNRESET):
		return SocketClosed{}
	case errors.Is(err, syscall.ECONNREFUSED):
		return SocketRefused{}
	case errors.Is(err, os.ErrDeadlineExceeded), errors.As(err, &netError) && netError.Timeout():
		return SocketTimedOut{}
	}
	return SocketFailed{err.Error()}
}

// duringRead runs one blocking read with read-side synchronization and cancellation (`RT9`).
func (h Socket) duringRead(env Env, op func() error) any {
	h.s.readMu.Lock()
	defer h.s.readMu.Unlock()
	var deadline time.Time
	if lim := time.Duration(h.s.limit.Load()); lim > 0 {
		deadline = time.Now().Add(lim)
	}
	h.s.c.SetReadDeadline(deadline)
	var doneMu sync.Mutex
	finished := false
	release := context.AfterFunc(contextOf(env), func() {
		doneMu.Lock()
		if !finished {
			h.s.c.SetReadDeadline(time.Unix(1, 0))
		}
		doneMu.Unlock()
	})
	defer func() {
		doneMu.Lock()
		finished = true
		doneMu.Unlock()
		release()
	}()
	if err := op(); err != nil {
		return socketError(env, err)
	}
	return nil
}

// duringWrite runs one blocking write with write-side synchronization and cancellation (`RT9`).
func (h Socket) duringWrite(env Env, op func() error) any {
	h.s.writeMu.Lock()
	defer h.s.writeMu.Unlock()
	var deadline time.Time
	if lim := time.Duration(h.s.limit.Load()); lim > 0 {
		deadline = time.Now().Add(lim)
	}
	h.s.c.SetWriteDeadline(deadline)
	var doneMu sync.Mutex
	finished := false
	release := context.AfterFunc(contextOf(env), func() {
		doneMu.Lock()
		if !finished {
			h.s.c.SetWriteDeadline(time.Unix(1, 0))
		}
		doneMu.Unlock()
	})
	defer func() {
		doneMu.Lock()
		finished = true
		doneMu.Unlock()
		release()
	}()
	if err := op(); err != nil {
		return socketError(env, err)
	}
	return nil
}

// Read returns up to atMost bytes.
func (h Socket) Read(atMost Int) IO[Bytes] {
	return func(env Env) (Bytes, any) {
		if atMost <= 0 {
			return NoBytes, nil
		}
		out := make([]byte, min(atMost, 1<<20))
		var n int
		e := h.duringRead(env, func() (err error) { n, err = h.s.r.Read(out); return })
		if e != nil {
			return Bytes{}, e
		}
		return Bytes{string(out[:n])}, nil
	}
}

// ReadExactly returns that many bytes, as length-prefixed protocols need.
func (h Socket) ReadExactly(count Int) IO[Bytes] {
	return func(env Env) (Bytes, any) {
		if count < 0 {
			return NoBytes, nil
		}
		if count > maxInput {
			return Bytes{}, SocketTooLong{}
		}
		out := make([]byte, count)
		if e := h.duringRead(env, func() error { _, err := io.ReadFull(h.s.r, out); return err }); e != nil {
			return Bytes{}, e
		}
		return Bytes{string(out)}, nil
	}
}

var errTooLong = errors.New("too long")

// ReadUntil returns up to a delimiter, with a limit so a peer cannot exhaust memory.
func (h Socket) ReadUntil(delimiter Bytes, limit Int) IO[Bytes] {
	return func(env Env) (Bytes, any) {
		if delimiter.s == "" {
			Trap("readUntil needs a delimiter")
		}
		var out []byte
		last := delimiter.s[len(delimiter.s)-1]
		e := h.duringRead(env, func() error {
			for {
				piece, err := h.s.r.ReadSlice(last)
				out = append(out, piece...)
				if Int(len(out)) > min(limit, maxInput) {
					return errTooLong
				}
				if err == nil && strings.HasSuffix(string(out[max(0, len(out)-len(delimiter.s)):]), delimiter.s) {
					return nil
				}
				if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
					return err
				}
			}
		})
		if failed, ok := e.(SocketFailed); ok && failed.Reason == errTooLong.Error() {
			return Bytes{}, SocketTooLong{}
		}
		if e != nil {
			return Bytes{}, e
		}
		return Bytes{string(out)}, nil
	}
}

// Write sends all the data.
func (h Socket) Write(data Bytes) IO[Unit] {
	return func(env Env) (Unit, any) {
		return Unit{}, h.duringWrite(env, func() error { _, err := io.WriteString(h.s.c, data.s); return err })
	}
}

// TimeoutAfter bounds how long later reads and writes wait.
func (h Socket) TimeoutAfter(millis Int) IO[Unit] {
	return func(env Env) (Unit, any) {
		h.s.limit.Store(int64(span(millis)))
		return Unit{}, nil
	}
}

// Connecting opens a connection for one block and closes it after.
func Connecting[A any](host string, port Int, use func(Socket) IO[A]) IO[A] {
	return func(env Env) (A, any) {
		var zero A
		d := net.Dialer{Timeout: 10 * time.Second}
		c, err := d.DialContext(contextOf(env), "tcp", net.JoinHostPort(host, port.Show()))
		if err != nil {
			return zero, socketError(env, err)
		}
		defer c.Close()
		return use(newSocket(c))(env)
	}
}

// accept serves connections until the listener is closed, then stops and waits for every one.
func accept(env Env, l net.Listener, handle func(Socket) IO[Unit]) error {
	stop, cancel := context.WithCancel(contextOf(env))
	var running sync.WaitGroup
	defer running.Wait()
	defer cancel()
	slots := make(chan struct{}, maxConnections)
	for {
		// Acquire a connection slot BEFORE Accept so a full server never holds an idle accepted FD (`RT19`).
		select {
		case slots <- struct{}{}:
		case <-stop.Done():
			return stop.Err()
		}
		c, err := l.Accept()
		if err != nil {
			<-slots
			return err
		}
		running.Go(func() {
			defer func() { <-slots }()
			defer c.Close()
			// a trap or a cancellation ends this connection and no other
			defer func() {
				if why := recover(); why != nil {
					if _, ok := why.(cancelled); !ok {
						warn("connection failed: " + fmt.Sprint(why) + trace())
					}
				}
			}()
			release := context.AfterFunc(stop, func() { c.Close() })
			defer release()
			handle(newSocket(c))(stoppable(env, stop))
		})
	}
}

// untilSignalled stops a server's work on interrupt or terminate, so that its connections
// close, its tasks end and whatever is to be written at exit is written. A second signal
// kills as usual.
func untilSignalled(env Env) (Env, func()) {
	stop, release := signal.NotifyContext(contextOf(env), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(stop, release)
	return stoppable(env, stop), release
}

// listenHost is where servers listen: this machine alone, unless whoever runs the program
// says otherwise, as one in a container must.
func listenHost() string {
	if host := os.Getenv("LANG_LISTEN"); host != "" {
		return host
	}
	return "127.0.0.1"
}

// Listening runs until the listener fails or the work is cancelled.
func Listening(port Int, handle func(Socket) IO[Unit]) IO[Unit] {
	return func(env Env) (Unit, any) {
		var zero Unit
		env, release := untilSignalled(env)
		defer release()
		l, err := net.Listen("tcp", net.JoinHostPort(listenHost(), port.Show()))
		if err != nil {
			return zero, socketError(env, err)
		}
		closing := context.AfterFunc(contextOf(env), func() { l.Close() })
		defer closing()
		err = accept(env, l, handle)
		return zero, socketError(env, err)
	}
}

// WithListener serves connections concurrently while a block runs.
func WithListener[A any](handle func(Socket) IO[Unit], use func(Int) IO[A]) IO[A] {
	return func(env Env) (A, any) {
		var zero A
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return zero, socketError(env, err)
		}
		done := make(chan struct{})
		stop, cancel := context.WithCancel(contextOf(env))
		serving := stoppable(env, stop)
		go func() { defer close(done); accept(serving, l, handle) }()
		defer func() { cancel(); l.Close(); <-done }()
		return use(Int(l.Addr().(*net.TCPAddr).Port))(env)
	}
}
