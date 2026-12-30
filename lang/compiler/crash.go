package main

import (
	"bytes"
	"io"
	"strings"
)

// crashes is a running program's error output. What the program or its runtime says passes
// through; where Go itself gives up, its dump of every goroutine is replaced by the reason.
type crashes struct {
	out     io.Writer
	partial []byte
	reason  string
}

// Write filters a crashing program's output line by line, so Go's dump is not shown to the user.
func (c *crashes) Write(data []byte) (int, error) {
	c.partial = append(c.partial, data...)
	for {
		end := bytes.IndexByte(c.partial, '\n')
		if end < 0 {
			return len(data), nil
		}
		c.line(c.partial[:end+1])
		c.partial = c.partial[end+1:]
	}
}

// line turns Go's panic text into a message in the language's own terms.
func (c *crashes) line(line []byte) {
	text := string(line)
	switch {
	case c.reason != "": // the rest of the dump
	case strings.HasPrefix(text, "runtime: goroutine stack exceeds"):
		c.reason = "stack overflow: the recursion is too deep. Make the recursive call the last thing done, which becomes a loop, or use `fold`"
	case strings.HasPrefix(text, "fatal error: all goroutines are asleep"):
		c.reason = "deadlock: every task is waiting for another, for instance a `receive` that nothing will send to, or a `retry` that nothing will wake"
	case strings.HasPrefix(text, "fatal error: runtime: out of memory"), strings.HasPrefix(text, "runtime: out of memory"):
		c.reason = "out of memory"
	default:
		c.out.Write(line)
	}
}

// finish writes what was held back and, after a crash, why.
func (c *crashes) finish() {
	if len(c.partial) > 0 {
		c.line(c.partial)
		c.partial = nil
	}
	if c.reason != "" {
		io.WriteString(c.out, "crash: "+c.reason+"\n")
	}
}
