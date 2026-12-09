//go:build !linux

package main

import (
	"errors"
	"io"
)

func openTTYWrite(string) (io.WriteCloser, error) {
	return nil, errors.New("inject runs on the unit (linux)")
}
