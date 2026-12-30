// The `tsc --api` client: JSON-RPC with Content-Length framing over stdio.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

// client talks to the TypeScript checker process over its JSON protocol.
type client struct {
	in  io.Writer
	out *bufio.Reader
	id  int
	buf []byte // the last reply, reused
	// kept holds the trees of files as last sent, so that a round that changed other files does
	// not unpack them again
	kept map[string]keptTree // the last tree read of each file
}

// keptTree is a decoded tree and the digest of the bytes it came from: the bytes themselves,
// megabytes of them, are not held.
type keptTree struct {
	digest [sha256.Size]byte
	tree   tree
}

// newClient wraps the pipes of a running checker.
func newClient(in io.Writer, out io.Reader) *client {
	return &client{in: in, out: bufio.NewReader(out)}
}

// call sends one JSON-RPC request with Content-Length framing and reads the reply.
func (c *client) call(method string, params any) json.RawMessage {
	c.request(method, params)
	return result(method, c.receive())
}

// callAll sends many calls of one method before reading any answer, so that the checker is not
// waited for between them; the answers come back in the order of the calls.
func (c *client) callAll(method string, params []any) []json.RawMessage {
	first := c.id + 1
	var out bytes.Buffer
	for _, p := range params {
		c.id++
		body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.id, "method": method, "params": p})
		check(err)
		fmt.Fprintf(&out, "Content-Length: %d\r\n\r\n%s", len(body), body)
	}
	// written beside the reading: the checker may answer before it has read them all
	written := make(chan error, 1)
	go func() {
		_, err := c.in.Write(out.Bytes())
		written <- err
	}()
	answers := make([]json.RawMessage, len(params))
	for range params {
		var reply struct {
			ID     int
			Result json.RawMessage
			Error  *struct{ Message string }
		}
		check(json.Unmarshal(c.receive(), &reply))
		if reply.Error != nil {
			check(fmt.Errorf("%s: %s", method, reply.Error.Message))
		}
		if at := reply.ID - first; at >= 0 && at < len(answers) {
			answers[at] = reply.Result
		}
	}
	check(<-written)
	return answers
}

// request numbers and sends one call.
func (c *client) request(method string, params any) {
	c.id++
	c.send(map[string]any{"jsonrpc": "2.0", "id": c.id, "method": method, "params": params})
}

// result takes the answer out of a reply, ending the compiler on an error.
func result(method string, message []byte) json.RawMessage {
	var reply struct {
		Result json.RawMessage
		Error  *struct{ Message string }
	}
	check(json.Unmarshal(message, &reply))
	if reply.Error != nil {
		check(fmt.Errorf("%s: %s", method, reply.Error.Message))
	}
	return reply.Result
}

// readTree is syntaxTree for a tree the caller only reads: the same bytes give the same tree.
func (c *client) readTree(file, method string, params any) tree {
	c.request(method, params)
	reply := c.receive()
	_, rest, ok := bytes.Cut(reply, []byte(`"result":{"data":"`))
	data, _, quoted := bytes.Cut(rest, []byte(`"`))
	if !ok || !quoted || bytes.IndexByte(data, '\\') >= 0 {
		return c.unpack(method, reply)
	}
	digest := sha256.Sum256(data)
	if k, ok := c.kept[file]; ok && k.digest == digest {
		return k.tree
	}
	t := decode(data)
	if c.kept == nil {
		c.kept = map[string]keptTree{}
	}
	c.kept[file] = keptTree{digest, t}
	return t
}

// syntaxTree asks for a file's tree and decodes it where it lies in the reply, since copying
// megabytes of it through JSON strings was a large part of all the compiler allocated.
func (c *client) syntaxTree(method string, params any) tree {
	c.request(method, params)
	return c.unpack(method, c.receive())
}

// unpack reads the tree out of a reply.
func (c *client) unpack(method string, reply []byte) tree {
	if _, rest, ok := bytes.Cut(reply, []byte(`"result":{"data":"`)); ok {
		// base64 holds nothing JSON would escape; anything else is read the long way
		if data, _, ok := bytes.Cut(rest, []byte(`"`)); ok && bytes.IndexByte(data, '\\') < 0 {
			return decode(data)
		}
	}
	var r struct{ Data string }
	check(json.Unmarshal(result(method, reply), &r))
	return decode([]byte(r.Data))
}

// receive reads one length-prefixed reply from the checker.
func (c *client) receive() []byte {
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
	// valid until the next reply: whatever is kept is copied out while decoding
	c.buf = slices.Grow(c.buf[:0], length)
	buf := c.buf[:length]
	_, err := io.ReadFull(c.out, buf)
	check(err)
	return buf
}

// send writes one length-prefixed request to the checker.
func (c *client) send(message any) {
	body, err := json.Marshal(message)
	check(err)
	_, err = fmt.Fprintf(c.in, "Content-Length: %d\r\n\r\n%s", len(body), body)
	check(err)
}

// check ends the compiler on a failure the user cannot act on, such as a broken pipe.
func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
