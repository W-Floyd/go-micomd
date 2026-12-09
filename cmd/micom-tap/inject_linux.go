//go:build linux

package main

import (
	"io"
	"os"

	"golang.org/x/sys/unix"
)

func openTTYWrite(path string) (io.WriteCloser, error) {
	return os.OpenFile(path, unix.O_WRONLY|unix.O_NOCTTY, 0)
}
