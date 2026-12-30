// The `tsc --api` client: JSON-RPC with Content-Length framing over stdio.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type client struct {
	in  io.Writer
	out *bufio.Reader
	id  int
}

func newClient(in io.Writer, out io.Reader) *client {
	return &client{in: in, out: bufio.NewReader(out)}
}

// call sends one JSON-RPC request with Content-Length framing and reads the reply.
func (c *client) call(method string, params any) json.RawMessage {
	c.id++
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.id, "method": method, "params": params})
	check(err)
	_, err = fmt.Fprintf(c.in, "Content-Length: %d\r\n\r\n%s", len(body), body)
	check(err)
	length := 0
	for {
		line, err := c.out.ReadString('\n')
		check(err)
		if line = strings.TrimSpace(line); line == "" {
			break
		}
		if v, ok := strings.CutPrefix(line, "Content-Length: "); ok {
			length, err = strconv.Atoi(v)
			check(err)
		}
	}
	buf := make([]byte, length)
	_, err = io.ReadFull(c.out, buf)
	check(err)
	var reply struct {
		Result json.RawMessage
		Error  *struct{ Message string }
	}
	check(json.Unmarshal(buf, &reply))
	if reply.Error != nil {
		check(fmt.Errorf("%s: %s", method, reply.Error.Message))
	}
	return reply.Result
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
