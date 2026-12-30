// For each check that reads paths or records a known mistake: code it must flag (`want`),
// and correct code close to it that it must stay silent on (`silent`).
package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

func use(...any) {}

var errGone = errors.New("gone")
var mu sync.Mutex

type box struct{ n int }

type guarded struct {
	mu sync.Mutex
	n  int
}

type failure struct{}

func (*failure) Error() string { return "failure" }

// want: identical-operands
func a1(x int) { use(x-x, x == x) }

// silent: identical-operands
func a2(f float64, ch chan int) { use(f != f, <-ch == <-ch, rand.Int()-rand.Int()) }

// want: index-at-length
func a3(s []int) { use(s[len(s)]) }

// silent: index-at-length
func a4(s []int) { use(s[len(s)-1], s[:len(s)]) }

// want: append-nothing
func a5(s []int) { use(append(s)) }

// silent: append-nothing
func a6(s []int) { use(append(s, 1)) }

// want: sleep-nanoseconds
func a7() { time.Sleep(100) }

// silent: sleep-nanoseconds
func a8(d time.Duration) {
	time.Sleep(100 * time.Millisecond)
	time.Sleep(d)
}

// want: duration-times-duration
func a9(a, b time.Duration) { use(a * b) }

// silent: duration-times-duration
func a10(a time.Duration, n int) { use(a*3, a*time.Duration(n), 2*time.Second) }

// want: time-compared-with-equals
func a11(a, b time.Time) { use(a == b) }

// silent: time-compared-with-equals
func a12(a, b time.Time) { use(a.Equal(b)) }

// want: error-compared-with-equals error-type-asserted
func a13(err error) {
	use(err == errGone)
	f, ok := err.(*failure)
	use(f, ok)
}

// silent: error-compared-with-equals error-type-asserted
func a14(err error) {
	var f *failure
	use(errors.Is(err, errGone), errors.As(err, &f), err == nil, err != io.EOF)
}

// want: error-not-wrapped
func a15(err error) error { return fmt.Errorf("saving: %v", err) }

// silent: error-not-wrapped
func a16(err error) error { return fmt.Errorf("saving: %w", err) }

// want: logged-and-returned
func a17(err error) error {
	if err != nil {
		log.Println(err)
		return err
	}
	return nil
}

// silent: logged-and-returned
func a18(err error) error {
	if err != nil {
		return err
	}
	return nil
}

// want: write-error-lost
func a19() error {
	f, err := os.Create("x")
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString("x")
	return err
}

// silent: write-error-lost
func a20() error {
	f, err := os.Open("x")
	if err != nil {
		return err
	}
	defer f.Close()
	return nil
}

// want: string-of-number
func a21(n int) { use(string(n)) }

// silent: string-of-number
func a22(r rune, b byte) { use(string(r), string(b)) }

// want: decode-into-value
func a23(data []byte, v box) { use(json.Unmarshal(data, v)) }

// silent: decode-into-value
func a24(data []byte, v box, p *box) { use(json.Unmarshal(data, &v), json.Unmarshal(data, p)) }

// want: context-key-builtin
func a25(ctx context.Context) { use(context.WithValue(ctx, "key", 1)) }

type key struct{}

// silent: context-key-builtin
func a26(ctx context.Context) { use(context.WithValue(ctx, key{}, 1)) }

// want: context-stored
type a27 struct{ ctx context.Context }

// silent: context-stored
type a28 struct{ timeout time.Duration }

// want: context-not-passed-on
func a29(ctx context.Context) { use(ctx, context.Background()) }

// silent: context-not-passed-on
func a30() { use(context.Background()) }

// want: signal-channel-unbuffered
func a31() {
	ch := make(chan os.Signal)
	signal.Notify(ch, os.Interrupt)
}

// silent: signal-channel-unbuffered
func a32() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
}

// want: pool-of-values
func a33(p *sync.Pool, b []byte) { p.Put(b) }

// silent: pool-of-values
func a34(p *sync.Pool, b *[]byte) { p.Put(b) }

// want: compare-lowered
func a35(a, b string) { use(strings.ToLower(a) == strings.ToLower(b)) }

// silent: compare-lowered
func a36(a, b string) { use(strings.EqualFold(a, b), strings.ToLower(a) == "x") }

// want: range-over-runes-copy
func a37(s string) {
	for _, r := range []rune(s) {
		use(r)
	}
}

// silent: range-over-runes-copy
func a38(s string) {
	for _, r := range s {
		use(r)
	}
}

// want: trim-set-not-prefix
func a39(s string) { use(strings.TrimLeft(s, "https")) }

// silent: trim-set-not-prefix
func a40(s string) {
	use(strings.TrimLeft(s, " \t"), strings.TrimRight(s, "/"), strings.TrimPrefix(s, "https"))
}

// want: range-value-changed
func a41(s []box) {
	for _, v := range s {
		v.n++
	}
}

// silent: range-value-changed
func a42(s []box, out []box) {
	for i, v := range s {
		v.n++
		out[i] = v
	}
}

// want: break-does-nothing
func a43(s []int) {
	for _, x := range s {
		switch x {
		case 1:
			if x > 0 {
				break
			}
		}
	}
}

// silent: break-does-nothing
func a44(s []int) {
loop:
	for _, x := range s {
		switch x {
		case 1:
			break loop
		case 2:
			if x > 0 {
				break
			}
			use(x)
		}
		if x == 2 {
			break
		}
	}
}

// want: defer-argument-changed
func a45() {
	status := "started"
	defer use(status)
	status = "done"
}

// silent: defer-argument-changed
func a46() {
	status := "started"
	defer func() { use(status) }()
	status = "done"
}

func two() (int, error) { return 0, nil }

// want: shadowed-and-read-after
func a47(ok bool) {
	n := 0
	if ok {
		n := 1
		use(n)
	}
	use(n)
}

// silent: shadowed-and-read-after
func a48(ok bool) {
	n := 0
	use(n)
	if ok {
		n := 1
		use(n)
	}
}

// want: goroutine-never-stops
func a49(ch chan int) {
	go func() {
		for {
			use(<-ch)
		}
	}()
}

// silent: goroutine-never-stops
func a50(ch chan int, ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case x := <-ch:
				use(x)
			}
		}
	}()
}

// want: lock-copied
func a51(g guarded) { use(g.n) }

// silent: lock-copied
func a52(g *guarded) { use(g.n) }

// want: lock-copied-in-range
func a53(s []guarded) {
	for _, g := range s {
		use(g.n)
	}
}

// silent: lock-copied-in-range
func a54(s []guarded) {
	for i := range s {
		use(s[i].n)
	}
}

// want: map-shared-with-goroutine
func a55() {
	m := map[int]int{}
	go func() { m[1] = 1 }()
	use(m[2])
}

// silent: map-shared-with-goroutine
func a56() {
	m := map[int]int{}
	var wg sync.WaitGroup
	wg.Go(func() {
		mu.Lock()
		defer mu.Unlock()
		m[1] = 1
	})
	wg.Wait()
}

// want: certificates-not-checked
func a57() { use(&tls.Config{InsecureSkipVerify: true}) }

// silent: certificates-not-checked
func a58() { use(&tls.Config{MinVersion: tls.VersionTLS12}) }

// want: server-without-timeouts listen-without-timeouts client-without-timeout
func a59() {
	use(&http.Server{Addr: ":1"})
	use(http.ListenAndServe(":1", nil))
	use(http.Get("http://x"))
}

// silent: server-without-timeouts listen-without-timeouts client-without-timeout
func a60() {
	s := &http.Server{Addr: ":1", ReadHeaderTimeout: time.Second}
	use(s.ListenAndServe())
	c := &http.Client{Timeout: time.Second}
	use(c.Get("http://x"))
}

// want: sql-from-strings
func a61(db *sql.DB, name string) { use(db.Exec("DELETE FROM t WHERE n = '" + name + "'")) }

// silent: sql-from-strings
func a62(db *sql.DB, name string) { use(db.Exec("DELETE FROM t WHERE n = ?", name)) }

// want: command-from-input
func a63(name string) { use(exec.Command(name)) }

// silent: command-from-input
func a64(arg string) { use(exec.Command("git", "log", arg)) }

// want: unbounded-read
func a65(r *http.Request) { use(io.ReadAll(r.Body)) }

// silent: unbounded-read
func a66(r *http.Request) { use(io.ReadAll(io.LimitReader(r.Body, 1<<20))) }

// want: secret-in-source
const adminPassword = "hunter22"

// silent: secret-in-source
const passwordPrompt = "Enter your password: "

// want: guessable-secret
func a67() {
	token := rand.Int()
	use(token)
}

// silent: guessable-secret
func a68() {
	jitter := rand.Int()
	use(jitter)
}

// want: file-mode-open
func a69() { use(os.WriteFile("x", nil, 0o666)) }

// silent: file-mode-open
func a70() { use(os.WriteFile("x", nil, 0o600)) }

// want: invalid-pattern format-not-constant
func a71(s string) {
	use(regexp.Compile("("))
	fmt.Printf(s)
}

// silent: invalid-pattern format-not-constant
func a72(s string) {
	use(regexp.Compile("(a)"))
	fmt.Printf("%s", s)
}

// want: recursion-with-no-end
func a73(n int) int { return a73(n - 1) }

// silent: recursion-with-no-end
func a74(n int) int {
	if n == 0 {
		return 0
	}
	return a74(n - 1)
}

// want: step-away-from-bound
func a75(n int) {
	for i := 0; i < n; i-- {
		use(i)
	}
}

// silent: step-away-from-bound
func a76(n int) {
	for i := n; i > 0; i-- {
		use(i)
	}
}

// want: file-not-closed
func p1(skip bool) error {
	f, err := os.Open("x")
	if err != nil {
		return err
	}
	if skip {
		return nil
	}
	return f.Close()
}

// silent: file-not-closed
func p2(skip bool) (*os.File, error) {
	f, err := os.Open("x")
	if err != nil {
		return nil, err
	}
	g, err := os.Open("y")
	if err != nil {
		f.Close()
		return nil, err
	}
	defer g.Close()
	return f, nil
}

// want: body-not-closed rows-not-closed connection-not-closed
func p3(c *http.Client, r *http.Request, db *sql.DB) {
	res, err := c.Do(r)
	if err != nil {
		return
	}
	use(res.StatusCode)
	rows, err := db.Query("SELECT 1")
	if err != nil {
		return
	}
	use(rows.Next())
	conn, err := net.Dial("tcp", "x")
	if err != nil {
		return
	}
	use(conn.LocalAddr())
}

// silent: body-not-closed rows-not-closed connection-not-closed
func p4(c *http.Client, r *http.Request, db *sql.DB, keep func(net.Conn)) {
	res, err := c.Do(r)
	if err != nil {
		return
	}
	defer res.Body.Close()
	rows, err := db.Query("SELECT 1")
	if err != nil {
		return
	}
	defer func() { rows.Close() }()
	conn, err := net.Dial("tcp", "x")
	if err != nil {
		return
	}
	keep(conn)
}

// want: cancel-not-called
func p5(ctx context.Context, early bool) {
	t := time.NewTicker(time.Second)
	child, cancel := context.WithCancel(ctx)
	if early {
		return
	}
	use(child, <-t.C)
	cancel()
	t.Stop()
}

// silent: cancel-not-called
func p6(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	child, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	use(child, <-t.C)
}

// want: use-after-close
func p7(f *os.File) {
	g, err := os.Open("x")
	if err != nil {
		return
	}
	g.Close()
	use(g.Read(nil))
}

// silent: use-after-close
func p8(again bool) {
	g, err := os.Open("x")
	if err != nil {
		return
	}
	if again {
		g.Close()
		return
	}
	use(g.Read(nil))
	g.Close()
}

// want: locked-twice
func p9() {
	mu.Lock()
	mu.Lock()
	mu.Unlock()
}

// silent: locked-twice
func p10(n int) {
	for range n {
		mu.Lock()
		mu.Unlock()
	}
	mu.Lock()
	defer mu.Unlock()
}

// want: lock-not-released blocking-while-locked
func p11(early bool, ch chan int) {
	mu.Lock()
	ch <- 1
	if early {
		return
	}
	mu.Unlock()
}

// silent: lock-not-released blocking-while-locked
func p12(early bool, ch chan int) {
	mu.Lock()
	if early {
		mu.Unlock()
		return
	}
	mu.Unlock()
	ch <- 1
}

// want: error-never-read
func p13() {
	_, err := two()
	use(err)
	_, err = two()
}

// silent: error-never-read
func p14(check bool) {
	_, err := two()
	if check {
		use(err)
	}
}

// want: error-overwritten
func p15() error {
	_, err := two()
	_, err = two()
	return err
}

// silent: error-overwritten
func p16() error {
	_, err := two()
	if err != nil {
		return err
	}
	_, err = two()
	return err
}

// want: used-before-error-check
func p17() {
	f, err := open()
	use(f.n)
	use(err)
}

// silent: used-before-error-check
func p18(r io.Reader, b []byte) {
	n, err := r.Read(b)
	use(b[:n])
	f, err := open()
	if err != nil {
		return
	}
	use(f.n)
}

func open() (*box, error) { return &box{}, nil }

// want: defer-before-error-check
func p19() {
	f, err := os.Open("x")
	defer f.Close()
	use(err)
}

// silent: defer-before-error-check
func p20() {
	f, err := os.Open("x")
	if err != nil {
		return
	}
	defer f.Close()
}

// want: nil-returned-on-failure
func p21() error {
	_, err := two()
	if err != nil {
		return nil
	}
	return nil
}

// silent: nil-returned-on-failure
func p22() error {
	_, err := two()
	if err != nil {
		log.Print(err)
		return nil
	}
	return nil
}

// want: nil-dereference
func p23(p *box) {
	if p == nil {
		use(p.n)
	}
}

// silent: nil-dereference nil-on-some-path
func p24(p *box, ok bool) {
	if p == nil {
		return
	}
	use(p.n)
	var q *box
	var err error
	if ok {
		q, err = open()
	} else {
		err = errGone
	}
	if err != nil {
		return
	}
	use(q.n)
}

// want: nil-on-some-path
func p25(ok bool) {
	var p *box
	if ok {
		p = &box{}
	}
	use(p.n)
}

// want: nil-map-write
func p26() {
	var m map[int]int
	m[1] = 1
}

// silent: nil-map-write
func p27(ok bool) {
	var m map[int]int
	m = map[int]int{}
	m[1] = 1
}

// want: typed-nil-interface
func p28(bad bool) error {
	var f *failure
	if bad {
		f = &failure{}
	}
	return f
}

// silent: typed-nil-interface
func p29(bad bool) error {
	if bad {
		return &failure{}
	}
	return nil
}

// want: closed-twice send-after-close
func p30(ch chan int, ok bool) {
	close(ch)
	if ok {
		close(ch)
	}
	ch <- 1
}

// silent: closed-twice send-after-close
func p31(ch chan int, ok bool) {
	if ok {
		close(ch)
		return
	}
	ch <- 1
	close(ch)
}

// want: write-after-http-error
func p32(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "no", 405)
	}
	w.Write([]byte("ok"))
}

// silent: write-after-http-error
func p33(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "no", 405)
		return
	}
	w.Write([]byte("ok"))
}

// want: value-never-used
func p34(a, b int) {
	x := a + 1
	use(x)
	x = b + 1
}

// silent: value-never-used
func p35(a, b int) {
	x := 0
	for i := range a {
		x = x + i
	}
	use(x)
	y := b
	defer func() { use(y) }()
	y = a
}

// want: append-never-read
func p36(s []int) {
	s = append(s, 1)
}

// silent: append-never-read
func p37(s []int) []int {
	s = append(s, 1)
	return s
}

// want: copy-of-dead-value
func p38(n int) []int {
	s := make([]int, n)
	return slices.Clone(s)
}

// silent: copy-of-dead-value
func p39(n int) ([]int, []int) {
	s := make([]int, n)
	c := slices.Clone(s)
	return c, s
}

// want: unreachable-code
func p40(n int) {
	for {
		if n > 0 {
			break
		}
		return
	}
	return
	use(n)
}

// silent: unreachable-code
func p41(n int) {
retry:
	if n > 0 {
		n--
		goto retry
	}
	switch n {
	case 0:
		fallthrough
	default:
		use(n)
	}
}

// want: loop-runs-once
func p42(n int) {
	for i := 0; i < n; i++ {
		use(i)
		break
	}
}

// silent: loop-runs-once
func p43(n int) {
	for i := 0; i < n; i++ {
		if i > 2 {
			continue
		}
		use(i)
	}
}

// want: condition-never-changes
func p44(n int) {
	i := 0
	for i < n {
		use(1)
	}
}

// silent: condition-never-changes
func p45(n int, ready func() bool) {
	i := 0
	for i < n {
		i++
	}
	for !ready() {
	}
}

// silent: loop-never-ends
func p46(ch chan int) {
	for {
		select {
		case <-ch:
			return
		}
	}
}

// silent: nil-dereference nil-on-some-path closed-twice send-after-close
func p47(items []*box, chans []chan int) {
	var b *box
	for _, b = range items {
		use(b.n)
	}
	for _, t := range items {
		use(t.n)
		t = nil
		use(t)
	}
	for _, c := range chans {
		close(c)
	}
	for i := 0; i < len(chans); i++ {
		close(chans[i])
	}
}

// silent: lock-not-released locked-twice blocking-while-locked
func p48(ready chan int) {
	mu.Lock()
	defer mu.Unlock()
	mu.Unlock()
	<-ready
	mu.Lock()
	select {
	case ready <- 1:
	default:
	}
}

// want: lock-not-released
func p49(ok bool) {
	mu.Lock()
	if ok {
		defer mu.Unlock()
		return
	}
	if len("x") > 0 {
		return
	}
	mu.Unlock()
}

// opened through a helper, and passed to one that only reads it
func openLog() (*os.File, error) { return os.Open("log") }

func measure(f *os.File) { use(f.Name()) }

func finish(f *os.File) { f.Close() }

// want: file-not-closed
func p50() {
	f, err := openLog()
	if err != nil {
		return
	}
	measure(f)
}

// silent: file-not-closed
func p51() {
	f, err := openLog()
	if err != nil {
		return
	}
	measure(f)
	finish(f)
}

type store struct {
	mu   sync.Mutex
	rows map[int]int
}

func (s *store) size() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.rows)
}

func (s *store) describe() int { return s.size() }

// want: deadlock-through-call
func (s *store) report() {
	s.mu.Lock()
	defer s.mu.Unlock()
	use(s.describe())
}

// silent: deadlock-through-call
func (s *store) summary(other *store) {
	s.mu.Lock()
	use(other.size())
	s.mu.Unlock()
	use(s.describe())
}

func (s *store) find(k int) *box {
	if v, ok := s.rows[k]; ok {
		return &box{v}
	}
	return nil
}

// want: nil-result-unchecked
func p52(s *store) {
	b := s.find(1)
	use(b.n)
}

// silent: nil-result-unchecked
func p53(s *store) {
	b := s.find(1)
	if b == nil {
		return
	}
	use(b.n)
}

// the lock is taken by a goroutine this starts, not by the caller
func (s *store) refresh() {
	go func() { s.size() }()
	go s.size()
}

// silent: deadlock-through-call
func (s *store) kick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh()
}

func asBox(x any) *box {
	if b, ok := x.(box); ok {
		return &b
	}
	return nil
}

// silent: nil-result-unchecked
func p54(x any) {
	switch x.(type) {
	case box:
		b := asBox(x)
		use(b.n)
	}
	switch y := x.(type) {
	case box:
		c := asBox(y)
		use(c.n)
	}
}

type registry struct {
	mu    sync.Mutex
	names []string
	count int
}

func (r *registry) add(n string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = append(r.names, n)
	r.count++
}

// want: field-guarded-elsewhere
func (r *registry) size() int { return r.count }

// silent: field-guarded-elsewhere
func (r *registry) sizeLocked() int { return r.count }

// inner reads the count; the caller holds mu.
func (r *registry) inner() int { return r.count }

func (r *registry) middle() int { return r.further() }

// reached only through methods that hold the lock, two calls back
// silent: field-guarded-elsewhere
func (r *registry) further() int { return r.count }

func (r *registry) total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.middle() + r.inner()
}

func main() {}

// want: file-not-closed
func alias1(skip bool) error {
	f, err := os.Open("x")
	if err != nil {
		return err
	}
	g := f
	if skip {
		return nil
	}
	return g.Close()
}

// silent: file-not-closed
func alias2() error {
	f, err := os.Open("x")
	if err != nil {
		return err
	}
	g := f
	h := g
	defer h.Close()
	return nil
}

// silent: file-not-closed
func p90() error {
	f, err := os.Open("x")
	if os.IsNotExist(err) {
		return nil
	}
	if errors.Is(err, os.ErrPermission) {
		return err
	}
	if err != nil {
		return err
	}
	return f.Close()
}
