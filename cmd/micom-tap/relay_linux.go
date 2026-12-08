//go:build linux

package main

import (
	"io"

	micom "github.com/W-Floyd/go-micomd"
)

func openTTY(path string, baud int) (io.ReadWriteCloser, error) { return micom.OpenTTY(path, baud) }
