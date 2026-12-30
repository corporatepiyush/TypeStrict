package main

// want: ioutil broken-cipher
import (
	"crypto/aes"
	"crypto/des"
	"encoding/json"
	"io"
	"io/ioutil"
	"maps"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	_ "unsafe"
)

type held struct{ n int }

var (
	ready bool
	setup sync.Once
	lock  sync.Mutex
	alone sync.Mutex
	count int
)

// want: finalizer collector-off processors-fixed
func p1(h *held) {
	runtime.SetFinalizer(h, func(*held) {})
	debug.SetGCPercent(-1)
	runtime.GOMAXPROCS(4)
}

// silent: finalizer collector-off processors-fixed
func p2() {
	debug.SetGCPercent(200)
	_ = runtime.GOMAXPROCS(0)
}

// want: linkname
//
//go:linkname p3 example.com/elsewhere.p3
func p3() {}

// silent: cipher-in-loop copy-buffer-per-turn
func p4b(keys [][]byte, w *os.File, r io.Reader) {
	for _, k := range keys {
		aes.NewCipher(k)
		io.Copy(w, r)
	}
}

// want: stat-in-loop cipher-in-loop copy-buffer-per-turn
func p4(names []string, key []byte, w io.Writer, r io.Reader) {
	for _, name := range names {
		os.Stat(name)
		aes.NewCipher(key)
		io.Copy(w, r)
	}
}

// silent: stat-in-loop cipher-in-loop copy-buffer-per-turn
func p5(name string, key []byte, w io.Writer, r io.Reader) {
	os.Stat(name)
	aes.NewCipher(key)
	io.Copy(w, r)
	des.NewCipher(key)
	ioutil.ReadFile(name)
}

// want: client-per-request
func p6(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{}
	client.Do(r)
}

// silent: client-per-request
var shared = &http.Client{}

// want: map-copy-by-hand
func p7(from, to map[string]int) {
	for k, v := range from {
		to[k] = v
	}
}

// silent: map-copy-by-hand
func p8(from, to map[string]int) {
	maps.Copy(to, from)
	for k, v := range from {
		to[k] = v + 1
	}
}

// want: mutex-for-one-count once-by-flag
func p9() {
	alone.Lock()
	count++
	alone.Unlock()
	if !ready {
		ready = true
	}
}

// silent: mutex-for-one-count once-by-flag
func p10(other int) {
	lock.Lock()
	count = other
	lock.Unlock()
	setup.Do(func() {})
}

// want: narrow-loop-counter
func p11(s []int) (total int) {
	for i := int16(0); i < int16(len(s)); i++ {
		total += s[i]
	}
	return total
}

// want: narrow-loop-counter
func p11b(n int) (total int) {
	for i := uint8(0); int(i) < n; i++ {
		total++
	}
	return total
}

// silent: mutex-for-one-count
func p9b(other *held, guarded *sync.Mutex) {
	guarded.Lock()
	count++
	guarded.Unlock()
	guarded.Lock()
	other.n = count
	guarded.Unlock()
}

// silent: narrow-loop-counter
func p12(s []int, n int32) (total int) {
	for i := uint8(0); i < 10; i++ {
		total++
	}
	for i := int32(0); i < n; i++ {
		total++
	}
	return total
}

// want: bool-signal-channel
func p13() {
	done := make(chan bool)
	go func() { done <- true }()
	<-done
}

// silent: bool-signal-channel
func p14(ok bool) bool {
	answer := make(chan bool)
	go func() { answer <- ok }()
	return <-answer
}

// silent: bool-signal-channel
func p14b(elsewhere func(chan bool)) {
	shared := make(chan bool, 1)
	elsewhere(shared)
	shared <- true
}

// want: decode-after-read-all
func p15(r io.Reader, into *held) {
	data, _ := io.ReadAll(r)
	json.Unmarshal(data, into)
}

// silent: decode-after-read-all
func p16(data []byte, r io.Reader, into *held) {
	json.Unmarshal(data, into)
	json.NewDecoder(r).Decode(into)
}

func main() {}
