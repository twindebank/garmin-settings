package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOutput(t *testing.T) {
	t.Run("writes through to the underlying writer", func(t *testing.T) {
		var buffer bytes.Buffer
		out := newOutput(&buffer)

		out.printf("%s = %d\n", "steps", 2500)
		out.println("done")

		require.NoError(t, out.Err())
		require.Equal(t, "steps = 2500\ndone\n", buffer.String())
	})

	t.Run("surfaces a write failure instead of discarding it", func(t *testing.T) {
		// A closed stdout must not leave the command reporting success having printed nothing.
		out := newOutput(failingWriter{err: errors.New("broken pipe")})

		out.println("this cannot be written")

		require.Error(t, out.Err())
		require.Contains(t, out.Err().Error(), "broken pipe")
	})

	t.Run("keeps the first failure and stops writing", func(t *testing.T) {
		writer := &countingFailingWriter{err: errors.New("first failure")}
		out := newOutput(writer)

		out.println("one")
		out.println("two")
		out.printf("three\n")

		require.Error(t, out.Err())
		require.Contains(t, out.Err().Error(), "first failure")
		require.Equal(t, 1, writer.attempts, "should stop writing after the first failure")
	})

	t.Run("reports no error when nothing was written", func(t *testing.T) {
		require.NoError(t, newOutput(&bytes.Buffer{}).Err())
	})
}

// --- helpers ---

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

type countingFailingWriter struct {
	err      error
	attempts int
}

func (w *countingFailingWriter) Write([]byte) (int, error) {
	w.attempts++
	return 0, w.err
}
