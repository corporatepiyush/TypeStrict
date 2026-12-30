// End-to-end tests of the two applications: each is built from source, driven over real sockets,
// restarted or has its database restarted, loaded with concurrent requests, and removed again.
package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// drive is one server under test and the results of what was asked of it.
type drive struct {
	base   string
	client *http.Client
	failed int
}

// ok prints the outcome of one check.
func (d *drive) ok(passed bool, name, detail string) {
	if passed {
		fmt.Println("ok   " + name)
		return
	}
	d.failed++
	fmt.Println("FAIL " + name + ": " + detail)
}

// ask is one request: method, path, body and headers as name, value pairs.
type ask struct {
	method, path, body string
	headers            []string
	chunked            bool
}

// send makes a request and gives the whole response as text, head and body.
func (d *drive) send(a ask) (string, *http.Response, error) {
	var body io.Reader
	if a.body != "" {
		body = strings.NewReader(a.body)
	}
	method := a.method
	if method == "" {
		method = http.MethodGet
		if a.body != "" {
			method = http.MethodPost
		}
	}
	req, err := http.NewRequest(method, d.base+a.path, body)
	if err != nil {
		return "", nil, err
	}
	if a.body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if a.chunked {
		req.ContentLength = -1
	}
	for i := 0; i+1 < len(a.headers); i += 2 {
		req.Header.Set(a.headers[i], a.headers[i+1])
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	dump, err := httputil.DumpResponse(resp, true)
	return strings.ReplaceAll(string(dump), "\r", ""), resp, err
}

// expect makes a request and looks for text in the response.
func (d *drive) expect(name, want string, a ask) {
	got, _, err := d.send(a)
	if err != nil {
		got = err.Error()
	}
	d.ok(strings.Contains(got, want), name, "wanted "+want+", got "+strings.ReplaceAll(got, "\n", " "))
}

// reused reports whether a second request goes over the first one's connection.
func (d *drive) reused(path string) bool {
	again := false
	trace := &httptrace.ClientTrace{GotConn: func(i httptrace.GotConnInfo) { again = i.Reused }}
	for range 2 {
		req, err := http.NewRequestWithContext(httptrace.WithClientTrace(context.Background(), trace), http.MethodGet, d.base+path, nil)
		if err != nil {
			return false
		}
		resp, err := d.client.Do(req)
		if err != nil {
			return false
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	return again
}

// flood posts many documents, fifty at a time, and counts those not answered with a success.
func (d *drive) flood(n int, path string, body func(i int) string) int {
	var refused atomic.Int64
	var wg sync.WaitGroup
	slots := make(chan struct{}, 50)
	for i := range n {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			if _, resp, err := d.send(ask{path: path, body: body(i)}); err != nil || resp.StatusCode >= 300 {
				refused.Add(1)
			}
		})
	}
	wg.Wait()
	return int(refused.Load())
}

// raw sends bytes as they are and reads until the server closes or falls silent.
func raw(address, request string) (string, error) {
	c, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return "", err
	}
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return "", err
	}
	if _, err := io.WriteString(c, request); err != nil {
		return "", err
	}
	got, err := io.ReadAll(c)
	if len(got) > 0 {
		err = nil // a connection kept open ends at the deadline, with its replies read
	}
	return string(got), err
}

// server is a started application and the file its output goes to.
type server struct {
	cmd *exec.Cmd
	log string
}

// start runs a built server in a folder and waits until it answers.
func (d *drive) start(binary, dir string, env []string) (server, error) {
	log := filepath.Join(dir, "server.log")
	out, err := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return server{}, err
	}
	defer out.Close()
	c := exec.Command(binary)
	c.Dir, c.Env, c.Stdout, c.Stderr = dir, append(os.Environ(), env...), out, out
	if err := c.Start(); err != nil {
		return server{}, err
	}
	s := server{c, log}
	for range 50 {
		if _, _, err := d.send(ask{path: "/health"}); err == nil {
			return s, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	s.stop()
	said, _ := os.ReadFile(log)
	return server{}, fmt.Errorf("the server did not start:\n%s", said)
}

// stop ends a server this test started.
func (s server) stop() {
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Signal(os.Interrupt)
		done := make(chan struct{})
		go func() { _, _ = s.cmd.Process.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			_ = s.cmd.Process.Kill()
			<-done
		}
	}
}

// buildApp compiles an application's source and gives the path of the program.
func buildApp(root, name, work string) (string, error) {
	langc, err := compiler(root)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, ".build", name)
	if _, _, err := built(root, langc, filepath.Join(root, "..", "apps", name, "main.ts"), dir, nil); err != nil {
		return "", err
	}
	binary := filepath.Join(work, "server")
	if said, err := command(root, nil, "go", "build", "-o", binary, filepath.Join(dir, "main.go")); err != nil {
		return "", fmt.Errorf("%s", said)
	}
	return binary, nil
}

// bench runs ApacheBench when BENCH is set, printing its rate and failures.
func bench(label string, args ...string) {
	out, _ := command(".", nil, "ab", append([]string{"-q", "-k"}, args...)...)
	var kept []string
	for l := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(l, "Requests per second") || strings.HasPrefix(l, "Failed requests") {
			kept = append(kept, strings.Join(strings.Fields(l), " "))
		}
	}
	fmt.Println(label, strings.Join(kept, " "))
}

// query turns names and values into a query string.
func query(path string, pairs ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		v.Set(pairs[i], pairs[i+1])
	}
	return path + "?" + v.Encode()
}

// docstore drives the document server and restarts it to see that the data is still there.
func docstore(root string) error {
	work, err := os.MkdirTemp("", "docstore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	binary, err := buildApp(root, "docstore", work)
	if err != nil {
		return err
	}
	const web = "18090"
	d := &drive{base: "http://127.0.0.1:" + web, client: &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 64, DisableCompression: true}}}
	env := []string{"LANG_CPUPROFILE=" + os.Getenv("PROFILE"), "PORT=" + web, "DATA=store.log"}
	s, err := d.start(binary, work, env)
	if err != nil {
		return err
	}
	defer func() { s.stop() }()
	const docs, people = "/collections/people/docs", "/collections/people"
	city := func(path string) string { return query(path, "filter", `{"city":"Pune"}`) }
	d.expect("health", `{"ok":true}`, ask{path: "/health"})
	d.expect("insert", "201 Created", ask{path: docs, body: `{"name":"ada","age":36,"tags":["math"],"city":"Pune"}`})
	d.expect("second insert", `{"id":2}`, ask{path: docs, body: `{"name":"bob","age":17,"city":"Delhi"}`})
	d.expect("third insert", `{"id":3}`, ask{path: docs, body: `{"name":"eve","age":52,"tags":["ops"],"city":"Pune"}`})
	d.expect("not an object", "a document is an object", ask{path: docs, body: `[1]`})
	d.expect("bad json", "expected a name at 1", ask{path: docs, body: `{nope`})
	d.expect("by id", `{"name":"bob"`, ask{path: docs + "/2"})
	d.expect("missing id", "404 Not Found", ask{path: docs + "/99"})
	d.expect("filter", `[{"name":"ada"`, ask{path: query(docs, "filter", `{"age":{"$gt":20},"city":"Pune"}`, "sort", `{"age":1}`)})
	d.expect("percent decoding", `[{"name":"eve"`, ask{path: docs + "?filter=%7B%22tags%22%3A%22ops%22%7D"})
	d.expect("skip and limit", `[{"name":"bob"`, ask{path: docs + "?skip=1&limit=1"})
	d.expect("query body", `[{"name":"eve","age":52},{"name":"ada","age":36}]`, ask{path: people + "/query", body: `{"filter":{"city":"Pune"},"sort":{"age":-1},"projection":{"name":1,"age":1}}`})
	d.expect("scan plan", "scan of 3", ask{path: city(people + "/explain")})
	d.expect("make index", `{"indexed":"city"}`, ask{method: http.MethodPut, path: people + "/indexes/city"})
	d.expect("index plan", "index, 2 candidates", ask{path: city(people + "/explain")})
	d.expect("update", `{"matched":2}`, ask{method: http.MethodPatch, path: docs, body: `{"filter":{"city":"Pune"},"update":{"$inc":{"age":1}}}`})
	d.expect("updated", `"age":37`, ask{path: docs + "/1"})
	d.expect("aggregate", `{"_id":"Delhi","n":1,"total":17},{"_id":"Pune","n":2,"total":90}`, ask{path: people + "/aggregate", body: `{"pipeline":[{"$group":{"_id":"$city","n":{"$sum":1},"total":{"$sum":"$age"}}}]}`})
	d.expect("delete", `{"deleted":1}`, ask{method: http.MethodDelete, path: query(docs, "filter", `{"name":"bob"}`)})
	d.expect("delete needs a filter", "say which documents", ask{method: http.MethodDelete, path: docs})
	d.expect("collections", `{"people":2}`, ask{path: "/collections"})
	d.expect("chunked upload", `{"id":4}`, ask{path: docs, body: `{"name":"chunk","city":"Goa"}`, chunked: true})
	d.expect("head", "Content-Length: 11", ask{method: http.MethodHead, path: "/health"})
	d.expect("options", "Allow: GET, OPTIONS", ask{method: http.MethodOptions, path: "/health"})
	d.expect("wrong method", "405 Method Not Allowed", ask{method: http.MethodPut, path: "/health"})
	d.expect("unknown path", "404 Not Found", ask{path: "/nothing/here"})
	_, resp, err := d.send(ask{path: docs + "/1"})
	if err != nil {
		return err
	}
	d.expect("not modified", "304 Not Modified", ask{path: docs + "/1", headers: []string{"If-None-Match", resp.Header.Get("ETag")}})
	d.expect("modified", "200 OK", ask{path: docs + "/1", headers: []string{"If-None-Match", `"other"`}})
	d.ok(d.reused("/health"), "keep-alive", "the second request opened a new connection")
	// requests a lenient server would read one way and a proxy in front another
	const post = "POST /collections/raw/docs HTTP/1.1\r\nHost: x\r\n"
	const chunk = post + "Transfer-Encoding: chunked\r\n\r\n"
	for _, c := range []struct{ name, request, want string }{
		{"two lengths", post + "Content-Length: 2\r\nContent-Length: 3\r\n\r\n{}x", "400"},
		{"length and chunked", post + "Content-Length: 2\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n", "400"},
		{"space before the colon", post + "Content-Length : 2\r\n\r\n{}", "400"},
		{"signed length", post + "Content-Length: +2\r\n\r\n{}", "400"},
		{"a line that is no header", post + "nonsense\r\n\r\n", "400"},
		{"chunk size with junk", chunk + "2zz\r\n{}\r\n0\r\n\r\n", "400"},
		{"chunk without its end", chunk + "2\r\n{}xx0\r\n\r\n", "400"},
		{"trailers then another request", chunk + "2;a=b\r\n{}\r\n0\r\nX-Sum: 1\r\n\r\nGET /health HTTP/1.1\r\nHost: x\r\nConnection: close\r\n\r\n", "HTTP/1.1 200 OK"},
	} {
		got, err := raw("127.0.0.1:"+web, c.request)
		passed := err == nil && strings.Contains(got, c.want)
		if c.want == "HTTP/1.1 200 OK" {
			passed = strings.HasSuffix(strings.TrimSpace(got), `{"ok":true}`)
		}
		d.ok(passed, c.name, fmt.Sprintf("%q %v", got, err))
	}
	refused := d.flood(200, "/collections/load/docs", func(i int) string { return fmt.Sprintf(`{"n":%d}`, i) })
	d.ok(refused == 0, "200 inserts answered", fmt.Sprintf("%d were not", refused))
	d.expect("200 concurrent inserts", `"load":200`, ask{path: "/collections"})

	s.stop()
	d.client.CloseIdleConnections()
	if s, err = d.start(binary, work, env); err != nil {
		return err
	}
	d.expect("still there after a restart", `{"load":200,"people":3,"raw":1}`, ask{path: "/collections"})
	d.expect("index survives", "index, 2 candidates", ask{path: city(people + "/explain")})
	d.expect("numbering continues", `{"id":5}`, ask{path: docs, body: `{"name":"after"}`})

	if os.Getenv("BENCH") != "" {
		for _, path := range []string{"health", "collections/people/docs/1", "collections/load/docs?limit=10"} {
			bench(path, "-n", "20000", "-c", "50", d.base+"/"+path)
		}
		doc := filepath.Join(work, "doc.json")
		if err := os.WriteFile(doc, []byte(`{"name":"x","city":"Pune"}`), 0o644); err != nil {
			return err
		}
		bench("inserts", "-l", "-n", "2000", "-c", "20", "-p", doc, "-T", "application/json", d.base+"/collections/bench/docs")
	}
	said, _ := os.ReadFile(s.log)
	fmt.Println("--- server log")
	fmt.Println(head(string(said), 5))
	if d.failed > 0 {
		return fmt.Errorf("%d checks of the document server failed", d.failed)
	}
	return nil
}

// notes drives the note server against a throwaway PostgreSQL cluster (SCRAM passwords,
// loopback only). PGBIN names the folder of the PostgreSQL programs.
func notes(root string) error {
	bin := os.Getenv("PGBIN")
	if bin == "" {
		bin = "/opt/homebrew/opt/postgresql@18/bin"
	}
	work, err := os.MkdirTemp("", "notes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	web, db := "18080", "54329"
	if p := os.Getenv("WEB_PORT"); p != "" {
		web = p
	}
	if p := os.Getenv("DB_PORT"); p != "" {
		db = p
	}
	password := rand.Text()
	env := []string{"PGPASSWORD=" + password}
	if os.Getenv("LC_ALL") == "" {
		env = append(env, "LC_ALL=C")
	}
	pg := func(name string, args ...string) (string, error) {
		return command(work, env, filepath.Join(bin, name), args...)
	}
	data, pwfile := filepath.Join(work, "data"), filepath.Join(work, "pw")
	if err := os.WriteFile(pwfile, []byte(password), 0o600); err != nil {
		return err
	}
	if said, err := pg("initdb", "-D", data, "-U", "notes", "--pwfile="+pwfile, "--auth=scram-sha-256"); err != nil {
		return fmt.Errorf("initdb: %s %w", said, err)
	}
	options := "-p " + db + " -c listen_addresses=127.0.0.1 -c unix_socket_directories="
	// control starts or restarts the cluster; its output goes to files, so that the server's
	// processes do not hold this one's pipes open.
	control := func(args ...string) error {
		c := exec.Command(filepath.Join(bin, "pg_ctl"), append([]string{"-D", data, "-l", filepath.Join(work, "pg.log"), "-o", options, "-w"}, args...)...)
		c.Env = append(os.Environ(), env...)
		if err := c.Run(); err != nil {
			said, _ := os.ReadFile(filepath.Join(work, "pg.log"))
			return fmt.Errorf("pg_ctl %s: %w\n%s", args[len(args)-1], err, said)
		}
		return nil
	}
	if err := control("start"); err != nil {
		return err
	}
	defer func() { _, _ = pg("pg_ctl", "-D", data, "-m", "immediate", "stop") }()
	at := []string{"-h", "127.0.0.1", "-p", db, "-U", "notes"}
	sql := func(flags []string, statement string) (string, error) {
		return pg("psql", append(append(append(flags, at...), "notes"), "-c", statement)...)
	}
	if said, err := pg("createdb", append(at, "notes")...); err != nil {
		return fmt.Errorf("createdb: %s", said)
	}
	if said, err := sql([]string{"-q"}, "create table notes (id serial primary key, title text not null, body text not null, created timestamptz not null default now())"); err != nil {
		return fmt.Errorf("psql: %s", said)
	}
	binary, err := buildApp(root, "notes", work)
	if err != nil {
		return err
	}
	d := &drive{base: "http://127.0.0.1:" + web, client: &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 64, DisableCompression: true}}}
	s, err := d.start(binary, work, append(env, "LANG_CPUPROFILE="+os.Getenv("PROFILE"), "PORT="+web, "PGPORT="+db, "PGUSER=notes", "PGDATABASE=notes"))
	if err != nil {
		return err
	}
	defer s.stop()
	d.expect("health", `{"ok":true}`, ask{path: "/health"})
	d.expect("empty list", `[]`, ask{path: "/notes"})
	d.expect("create", "201 Created", ask{path: "/notes", body: `{"title":"first","body":"hello"}`})
	d.expect("unicode and quotes", "it's", ask{path: "/notes", body: `{"title":"ünï 'q'","body":"it's; drop table notes"}`})
	d.expect("read", `"title":"first"`, ask{path: "/notes/1"})
	d.expect("list", `"id":2`, ask{path: "/notes"})
	d.expect("missing note", "404", ask{path: "/notes/99"})
	d.expect("not a number", "404", ask{path: "/notes/abc"})
	d.expect("bad json", "400", ask{path: "/notes", body: `{"title":1}`})
	d.expect("unknown field", "400", ask{path: "/notes", body: `{"title":"a","body":"b","admin":true}`})
	d.expect("delete", `{"deleted":1}`, ask{method: http.MethodDelete, path: "/notes/1"})
	d.expect("delete again", "404", ask{method: http.MethodDelete, path: "/notes/1"})
	d.expect("wrong method", "405", ask{method: http.MethodPut, path: "/notes"})
	d.expect("unknown path", "404", ask{path: "/nothing"})
	d.expect("chunked refused", "501", ask{path: "/notes", body: "x", chunked: true})
	for _, c := range []struct{ name, headers string }{
		{"two lengths", "Content-Length: 2\r\nContent-Length: 3"},
		{"space before the colon", "Content-Length : 2"},
		{"signed length", "Content-Length: +2"},
	} {
		got, err := raw("127.0.0.1:"+web, "POST /notes HTTP/1.1\r\nHost: x\r\n"+c.headers+"\r\n\r\n{}x")
		d.ok(err == nil && strings.Contains(got, "400"), c.name, fmt.Sprintf("%q %v", got, err))
	}
	d.client.CloseIdleConnections()
	d.ok(d.reused("/health"), "keep-alive", "the second request opened a new connection")
	// many clients at once, over the four database connections
	refused := d.flood(200, "/notes", func(i int) string { return fmt.Sprintf(`{"title":"n%d","body":"b"}`, i) })
	count, _ := sql([]string{"-t", "-A"}, "select count(*) from notes")
	d.ok(refused == 0 && strings.TrimSpace(count) == "201", "200 concurrent inserts", fmt.Sprintf("%d refused, %s rows", refused, strings.TrimSpace(count)))
	// the database goes away and comes back
	if err := control("-m", "fast", "restart"); err != nil {
		return err
	}
	time.Sleep(time.Second)
	for range 4 {
		_, _, _ = d.send(ask{path: "/notes/2"})
	}
	d.expect("reconnects after a database restart", `"id":2`, ask{path: "/notes/2"})
	if os.Getenv("BENCH") != "" {
		if _, err := sql([]string{"-q"}, "delete from notes where id > 10"); err != nil {
			return err
		}
		for _, path := range []string{"health", "notes/2"} {
			bench(path, "-n", "20000", "-c", "32", d.base+"/"+path)
		}
	}
	said, _ := os.ReadFile(s.log)
	fmt.Println("--- server log")
	fmt.Println(head(string(said), 12))
	if d.failed > 0 {
		return fmt.Errorf("%d checks of the note server failed", d.failed)
	}
	return nil
}

// apps tests the applications named, or both.
func apps(root string, args []string) error {
	if len(args) == 0 {
		args = []string{"docstore", "notes"}
	}
	tests := map[string]func(string) error{"docstore": docstore, "notes": notes}
	var failed []string
	for _, name := range args {
		test := tests[name]
		if test == nil {
			return fmt.Errorf("no application called %s", name)
		}
		fmt.Println("== " + name)
		if err := test(root); err != nil {
			failed = append(failed, name+": "+err.Error())
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%s", strings.Join(failed, "; "))
	}
	return nil
}
