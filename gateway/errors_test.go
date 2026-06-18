package gateway

import (
	"errors"
	"io"
	"net"
	"testing"
)

func TestIsClosedError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"net.ErrClosed", net.ErrClosed, true},
		{"wrapped net.ErrClosed", errors.Join(io.EOF, net.ErrClosed), true},
		{"io.EOF", io.EOF, true},
		{"io.ErrUnexpectedEOF", io.ErrUnexpectedEOF, true},
		{"random error", errors.New("something failed"), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isClosedError(tc.err); got != tc.want {
				t.Fatalf("isClosedError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
