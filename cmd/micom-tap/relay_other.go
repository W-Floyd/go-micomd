//go:build !linux

package main

import (
	"io"
	"os"
)

// Off Linux the device is opened as it is (a pty a test made, say): the
// termios setup is the unit's.
func openTTY(path string, baud int) (io.ReadWriteCloser, error) {
	return os.OpenFile(path, os.O_RDWR, 0)
}
