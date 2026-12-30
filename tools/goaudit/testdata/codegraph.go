// Positive (want) and negative (silent) examples for all 28 interprocedural AST,
// call-graph, concurrency, handler-reachability, security, and hygiene checks
// ported and upgraded from codegraph_go.go.
package main

import (
	"archive/zip"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// ---- 1. WaitGroup checks ----

func workerNoDone(wg *sync.WaitGroup) {
	_ = wg
}

func workerWithDone(wg *sync.WaitGroup) {
	defer wg.Done()
}

// want: wg-done-missing
func badWGMissingDone() {
	var wg sync.WaitGroup
	wg.Add(1)
	go workerNoDone(&wg)
	wg.Wait()
}

// silent: wg-done-missing
func goodWGHasDone() {
	var wg sync.WaitGroup
	wg.Add(1)
	go workerWithDone(&wg)
	wg.Wait()
}

// want: wg-imbalance
func badWGImbalance(wg *sync.WaitGroup) {
	wg.Add(1)
}

// silent: wg-imbalance
func goodWGBalanced(wg *sync.WaitGroup) {
	wg.Add(1)
	defer wg.Done()
}

// ---- 2. Errgroup checks ----

type localErrGroup struct{}

func (*localErrGroup) Go(f func() error) { _ = f }
func (*localErrGroup) Wait() error       { return nil }

// want: errgroup-not-waited
func badErrgroupNoWait() {
	var g localErrGroup
	g.Go(func() error { return nil })
}

// silent: errgroup-not-waited
func goodErrgroupWaited() error {
	var g localErrGroup
	g.Go(func() error { return nil })
	return g.Wait()
}

// ---- 3. Recover on wrong goroutine ----

func mayPanicTarget() {
	panic("boom")
}

func safePanicTarget() {
	defer func() { _ = recover() }()
	panic("handled")
}

// want: recover-wrong-goroutine
func badRecoverWrongGoroutine() {
	defer func() { _ = recover() }()
	go mayPanicTarget()
}

// silent: recover-wrong-goroutine
func goodRecoverInChild() {
	defer func() { _ = recover() }()
	go safePanicTarget()
}

// ---- 4. Goroutine select with no cancel ----

func blockedSelectWorker(ch <-chan int) {
	select {
	case <-ch:
	}
}

func cancellableSelectWorker(ctx context.Context, ch <-chan int) {
	select {
	case <-ch:
	case <-ctx.Done():
	}
}

// want: goroutine-select-no-cancel
func badGoroutineSelect(ch <-chan int) {
	go blockedSelectWorker(ch)
}

// silent: goroutine-select-no-cancel
func goodGoroutineSelect(ctx context.Context, ch <-chan int) {
	go cancellableSelectWorker(ctx, ch)
}

// ---- 5. Lock held across transitive I/O and dynamic calls ----

func helperReadsDisk(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// want: lock-held-across-io
func badLockAcrossIO(mu *sync.Mutex, path string) ([]byte, error) {
	mu.Lock()
	defer mu.Unlock()
	return helperReadsDisk(path)
}

// silent: lock-held-across-io
func goodLockReleasedBeforeIO(mu *sync.Mutex, path string) ([]byte, error) {
	mu.Lock()
	p := path
	mu.Unlock()
	return helperReadsDisk(p)
}

type hook interface {
	OnEvent(name string)
}

// want: lock-held-across-dynamic
func badLockAcrossDynamic(mu *sync.Mutex, h hook) {
	mu.Lock()
	defer mu.Unlock()
	h.OnEvent("change")
}

// silent: lock-held-across-dynamic
func goodLockReleasedBeforeDynamic(mu *sync.Mutex, h hook) {
	mu.Lock()
	mu.Unlock()
	h.OnEvent("change")
}

// ---- 6. Ticker / Timer not stopped ----

// want: ticker-not-stopped
func badTickerLeak(fast bool) {
	t := time.NewTicker(time.Second)
	if fast {
		return
	}
	t.Stop()
}

// silent: ticker-not-stopped
func goodTickerStopped(fast bool) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	if fast {
		return
	}
	<-t.C
}

// ---- 7. Handler reachability checks ----

// want: exit-in-handler
func fatalHelper() {
	log.Fatal("db down")
}

func badHandlerCallsExit(w http.ResponseWriter, r *http.Request) {
	_ = w
	_ = r
	fatalHelper()
}

// silent: exit-in-handler
func cliMainExit() {
	log.Fatal("usage error")
}

// want: sleep-in-handler
func sleepyHelper() {
	time.Sleep(10 * time.Millisecond)
}

func badHandlerCallsSleep(w http.ResponseWriter, r *http.Request) {
	_ = w
	_ = r
	sleepyHelper()
}

// silent: sleep-in-handler
func backgroundJanitorSleep() {
	time.Sleep(10 * time.Millisecond)
}

// want: default-client-in-handler
func fetchWithDefaultClient(u string) (*http.Response, error) {
	return http.Get(u)
}

func badHandlerCallsDefaultClient(w http.ResponseWriter, r *http.Request) {
	_ = w
	resp, err := fetchWithDefaultClient(r.URL.String())
	if err == nil {
		resp.Body.Close()
	}
}

// silent: default-client-in-handler
func goodHandlerUsesTimeoutClient(w http.ResponseWriter, r *http.Request) {
	_ = w
	c := &http.Client{Timeout: time.Second}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://example.com", nil)
	if err != nil {
		return
	}
	resp, err := c.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}

// want: goroutine-in-handler-no-ctx
func badHandlerSpawnsDetached(w http.ResponseWriter, r *http.Request) {
	_ = w
	_ = r
	go func() {
		_ = 1
	}()
}

// silent: goroutine-in-handler-no-ctx
func goodHandlerSpawnsWithCtx(w http.ResponseWriter, r *http.Request) {
	_ = w
	ctx := r.Context()
	go func(c context.Context) {
		<-c.Done()
	}(ctx)
}

// want: env-read-in-handler
func envHelper() string {
	return os.Getenv("API_MODE")
}

func badHandlerReadsEnv(w http.ResponseWriter, r *http.Request) {
	_ = r
	_, _ = w.Write([]byte(envHelper()))
}

// silent: env-read-in-handler
func startupReadsEnv() string {
	return os.Getenv("API_MODE")
}

// want: panic-reachable-from-handler
func unrecoveredPanicHelper() {
	panic("unexpected")
}

func badHandlerReachesPanic(w http.ResponseWriter, r *http.Request) {
	_ = w
	_ = r
	unrecoveredPanicHelper()
}

// silent: panic-reachable-from-handler
func recoveredPanicHelper() {
	panic("caught")
}

func goodHandlerRecoversPanic(w http.ResponseWriter, r *http.Request) {
	_ = w
	_ = r
	defer func() { _ = recover() }()
	recoveredPanicHelper()
}

// ---- 8. Context severed from caller ----

// want: ctx-severed-from-caller
func severedCallee() context.Context {
	return context.Background()
}

func callerWithLiveCtx(ctx context.Context) {
	_ = ctx
	_ = severedCallee()
}

// silent: ctx-severed-from-caller
func rootWithoutCtxCaller() context.Context {
	return context.Background()
}

// ---- 9. Security, taint, HTTP, hash, unsafe ----

// want: untrusted-redirect
func badOpenRedirect(w http.ResponseWriter, r *http.Request) {
	next := r.URL.Query().Get("next")
	http.Redirect(w, r, next, http.StatusFound)
}

// silent: untrusted-redirect
func goodConstantRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/home", http.StatusFound)
}

// want: zip-slip
func badZipExtract(f *zip.File, dest string) (*os.File, error) {
	target := filepath.Join(dest, f.Name)
	return os.Create(target)
}

// silent: zip-slip
func goodZipExtract(f *zip.File, dest string) (*os.File, error) {
	target := filepath.Join(dest, f.Name)
	if !strings.HasPrefix(target, filepath.Clean(dest)+string(os.PathSeparator)) {
		return nil, errors.New("illegal path")
	}
	return os.Create(target)
}

// want: http-request-no-context
func badNewRequest() (*http.Request, error) {
	return http.NewRequest(http.MethodGet, "https://example.com", nil)
}

// silent: http-request-no-context
func goodNewRequestWithCtx(ctx context.Context) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, http.MethodGet, "https://example.com", nil)
}

// want: weak-hash
func badWeakHash(b []byte) [16]byte {
	return md5.Sum(b)
}

// silent: weak-hash
func goodStrongHash(b []byte) [32]byte {
	return sha256.Sum256(b)
}

// want: unsafe-pointer-arith
func badUnsafeArith(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(uintptr(p) + 8)
}

// silent: unsafe-pointer-arith
func goodUnsafeSizeof(x int64) uintptr {
	return unsafe.Sizeof(x)
}

// ---- 10. Database: rows.Err() and interprocedural N+1 ----

// want: rows-err-unchecked
func badRowsNoErrCheck(rows *sql.Rows) error {
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
	}
	return nil
}

// silent: rows-err-unchecked
func goodRowsErrChecked(rows *sql.Rows) error {
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
	}
	return rows.Err()
}

func fetchUserByID(db *sql.DB, id int) error {
	rows, err := db.Query("SELECT name FROM users WHERE id = ?", id)
	if err != nil {
		return err
	}
	defer rows.Close()
	return rows.Err()
}

// want: n-plus-one-query
func badNPlusOne(db *sql.DB, ids []int) error {
	for _, id := range ids {
		if err := fetchUserByID(db, id); err != nil {
			return err
		}
	}
	return nil
}

// silent: n-plus-one-query
func goodSingleQuery(db *sql.DB, id int) error {
	return fetchUserByID(db, id)
}

// ---- 11. Loop hygiene: context-in-loop, readall-in-loop, loopvar-rebind-redundant ----

// want: context-in-loop
func badContextInLoop(ctx context.Context, n int) {
	for i := 0; i < n; i++ {
		c, cancel := context.WithTimeout(ctx, time.Second)
		_ = c
		cancel()
	}
}

// silent: context-in-loop
func goodContextOutsideLoop(ctx context.Context, n int) {
	c, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	for i := 0; i < n; i++ {
		_ = c
	}
}

// want: readall-in-loop
func badReadAllInLoop(rs []io.Reader) int {
	total := 0
	for _, r := range rs {
		b, _ := io.ReadAll(r)
		total += len(b)
	}
	return total
}

// silent: readall-in-loop
func goodReadAllOnce(r io.Reader) int {
	b, _ := io.ReadAll(r)
	return len(b)
}

// want: loopvar-rebind-redundant
func badLoopvarRebind(xs []int) int {
	sum := 0
	for _, v := range xs {
		v := v
		sum += v
	}
	return sum
}

// silent: loopvar-rebind-redundant
func goodNoLoopvarRebind(xs []int) int {
	sum := 0
	for _, v := range xs {
		sum += v
	}
	return sum
}

// ---- 12. init() side effects ----

// want: init-side-effects
func init() {
	_, _ = os.ReadFile("config.yaml")
}

var pureInitTable = map[string]int{}

// silent: init-side-effects
func init() {
	pureInitTable["ok"] = 1
}

// ---- 13. Receiver pointer/value mix ----

// want: receiver-pointer-mix
type MixedRecv struct{ n int }

func (m *MixedRecv) Set(v int) { m.n = v }
func (m MixedRecv) Get() int   { return m.n }

// silent: receiver-pointer-mix
type ConsistentRecv struct{ n int }

func (c *ConsistentRecv) Set(v int) { c.n = v }
func (c *ConsistentRecv) Get() int  { return c.n }

// ---- 14. Multi-hop error chain discarded ----

func errLeaf() error {
	return errors.New("leaf")
}

func errMid() error {
	if err := errLeaf(); err != nil {
		return fmt.Errorf("mid: %w", err)
	}
	return nil
}

func errTop() error {
	if err := errMid(); err != nil {
		return fmt.Errorf("top: %w", err)
	}
	return nil
}

// want: error-chain-discarded
func badDiscardErrorChain() {
	_ = errTop()
}

// silent: error-chain-discarded
func goodHandleErrorChain() error {
	return errTop()
}

func main() {}
