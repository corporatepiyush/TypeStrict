package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// want: untrusted-path
func t1(w http.ResponseWriter, r *http.Request) {
	name := "files/" + r.FormValue("name")
	os.ReadFile(name)
}

// silent: untrusted-path
func t2(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if !filepath.IsLocal(name) {
		return
	}
	os.ReadFile(name)
	os.ReadFile(filepath.Base(r.URL.Path))
}

// want: untrusted-command
func t3(r *http.Request) {
	tool := r.URL.Query().Get("tool")
	exec.Command("sh", "-c", tool).Run()
}

// silent: untrusted-command
func t4(r *http.Request) {
	n, err := strconv.Atoi(r.FormValue("n"))
	if err != nil {
		return
	}
	exec.Command("seq", strconv.Itoa(n)).Run()
}

// want: untrusted-query
func t5(db *sql.DB, r *http.Request) {
	query := fmt.Sprintf("select * from t where id = '%s'", r.PathValue("id"))
	db.Query(query)
}

// silent: untrusted-query
func t6(db *sql.DB, r *http.Request) {
	id := r.PathValue("id")
	db.Query("select * from t where id = ?", id)
}

// silent: untrusted-path
func t7(own *url.URL, resp *http.Response) {
	os.ReadFile(own.Query().Get("cert"))
	os.ReadFile(resp.Header.Get("x"))
}

// want: untrusted-path
func t8(r *http.Request) {
	form := r.Form
	os.Remove(form.Get("name"))
	os.Remove(r.Header.Get("x"))
}

func main() {}
