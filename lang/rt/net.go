package rt

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// NetError lists the ways a request fails.
type NetError interface{ isNetError() }
type Unreachable_ struct{}
type Timeout struct{}
type Status struct{ Code Int }

// The kinds of network error.
func (Unreachable_) isNetError() {}
func (Timeout) isNetError()      {}
func (Status) isNetError()       {}

// Request is what a server handler receives.
type Request struct {
	Method, Path string
	Body         Untrusted
}

// Response is what it answers.
type Response struct {
	Status Int
	Body   string
}

var client = &http.Client{Timeout: 5 * time.Second}

// fetch does one HTTP request with a size limit and timeout; the body is untrusted.
func fetch(method, url, body string) IO[Untrusted] {
	return func(env Env) (Untrusted, any) {
		req, err := http.NewRequestWithContext(contextOf(env), method, url, strings.NewReader(body))
		if err != nil {
			return Untrusted{}, Unreachable_{}
		}
		res, err := client.Do(req)
		if err != nil {
			Check(env)
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				return Untrusted{}, Timeout{}
			}
			return Untrusted{}, Unreachable_{}
		}
		defer res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode > 299 {
			return Untrusted{}, Status{Int(res.StatusCode)}
		}
		b, err := io.ReadAll(io.LimitReader(res.Body, maxInput+1))
		if err != nil || len(b) > maxInput {
			return Untrusted{}, Unreachable_{}
		}
		return Untrusted{b}, nil
	}
}

// Get and Post are the two request forms.
func Get(url string) IO[Untrusted]        { return fetch(http.MethodGet, url, "") }
func Post(url, body string) IO[Untrusted] { return fetch(http.MethodPost, url, body) }

// handler serves each request with the services that were provided around the server.
func handler(env Env, handle func(Request) IO[Response]) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxInput))
		if err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		// a trap ends this request and no other, as for a connection's task: said on one
		// line, where `net/http` would print Go's stack
		defer func() {
			if p := recover(); p != nil {
				if _, stopped := p.(cancelled); !stopped {
					warn("request failed: " + fmt.Sprint(p) + trace())
				}
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()
		res, e := handle(Request{r.Method, r.URL.Path, Untrusted{body}})(env)
		if e != nil || res.Status < 100 || res.Status > 599 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(int(res.Status))
		io.WriteString(w, res.Body)
	})
}

// Serve runs until the listener fails.
func Serve[A any](port Int, handle func(Request) IO[Response]) IO[A] {
	return func(env Env) (A, any) {
		var zero A
		env, stopSignals := untilSignalled(env)
		defer stopSignals()
		s := &http.Server{Addr: net.JoinHostPort(listenHost(), port.Show()), Handler: handler(env, handle), ReadHeaderTimeout: 5 * time.Second}
		release := context.AfterFunc(contextOf(env), func() { s.Close() })
		defer release()
		if err := s.ListenAndServe(); err != nil {
			Check(env)
			return zero, Unreachable_{}
		}
		return zero, nil
	}
}

// WithServer listens on a free local port for exactly as long as use runs.
func WithServer[A any](handle func(Request) IO[Response], use func(string) IO[A]) IO[A] {
	return func(env Env) (A, any) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			var zero A
			return zero, Unreachable_{}
		}
		s := &http.Server{Handler: handler(env, handle), ReadHeaderTimeout: 5 * time.Second}
		go s.Serve(l)
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if s.Shutdown(ctx) != nil {
				s.Close() // what has not finished in the time is cut off
			}
		}()
		return use("http://" + l.Addr().String())(env)
	}
}
