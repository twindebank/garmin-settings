package main

import (
	"fmt"
	"io"
)

// output is a writer that remembers its first failure.
//
// Every fmt.Fprintf returns an error, and checking each of a dozen result-reporting lines would
// drown the command logic — but discarding them means a closed stdout (a broken pipe from `| head`,
// a full disk) silently produces a command that reports success while having printed nothing. The
// sticky error keeps every failure visible at one checked point: commands return Err() at the end.
//
// This is the same approach text/tabwriter takes, which is why writes into a tabwriter are already
// covered by its checked Flush.
type output struct {
	writer io.Writer
	err    error
}

func newOutput(writer io.Writer) *output {
	return &output{writer: writer}
}

// printf writes a formatted line, keeping the first error.
func (o *output) printf(format string, args ...any) {
	if o.err != nil {
		// Already broken; further writes would only produce the same error.
		return
	}
	if _, err := fmt.Fprintf(o.writer, format, args...); err != nil {
		o.err = fmt.Errorf("write output: %w", err)
	}
}

// println writes a line, keeping the first error.
func (o *output) println(args ...any) {
	if o.err != nil {
		return
	}
	if _, err := fmt.Fprintln(o.writer, args...); err != nil {
		o.err = fmt.Errorf("write output: %w", err)
	}
}

// Err returns the first write failure, if any.
func (o *output) Err() error { return o.err }
