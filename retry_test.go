package sse

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/tmaxmax/go-sse/internal/tests"
)

func TestConnectionRetryFields(t *testing.T) {
	const stream = "retry: 000120\nretry: +8\nretry: -0\nretry: ７\nretry: 42ms\nretry:\n" +
		"retry: 0\nretry: 9223372036854\nretry: 9223372036855\nretry: 18446744073710\n\n"

	var c Connection
	var got []time.Duration
	err := c.read(strings.NewReader(stream), func(d time.Duration) { got = append(got, d) })

	tests.ErrorIs(t, err, io.EOF, "unexpected stream error")
	tests.DeepEqual(t, got, []time.Duration{120 * time.Millisecond, 0, 9223372036854 * time.Millisecond}, "unexpected retry intervals")
}
