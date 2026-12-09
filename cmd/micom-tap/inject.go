package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	micom "github.com/W-Floyd/go-micomd"
)

// runInject is for the unit, beside the stock micomd: it opens the micom's tty
// for writing only and never reads or reconfigures it, so micomd keeps the
// link. Each line a client sends is one whole frame in hex; it is checked and
// written in a single write, so it cannot land inside micomd's own frame.
func runInject(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("inject", flag.ExitOnError)
	tty := fs.String("tty", "/dev/ttyTCC2", "the micom's serial device, which micomd has open and configured")
	listen := fs.String("listen", "127.0.0.1:5578", "where the panel connects; keep loopback and adb forward to it: whoever connects writes to the micom")
	fs.Parse(args)
	w, err := openTTYWrite(*tty)
	if err != nil {
		return err
	}
	defer w.Close()
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	log.Printf("inject: frames from %s into %s (write only)", ln.Addr(), *tty)
	go func() { <-ctx.Done(); ln.Close() }()
	return serveInject(ctx, ln, w, log.Printf)
}

// parseFrameHex reads one whole frame (leading ff, checksum) from hex.
func parseFrameHex(s string) (micom.Frame, error) {
	b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		return micom.Frame{}, err
	}
	d := &micom.Decoder{}
	fr := d.Write(b)
	if len(fr) != 1 || d.Dropped != 0 || d.BadSum != 0 || !bytes.Equal(fr[0].Encode(), b) {
		return micom.Frame{}, fmt.Errorf("not exactly one whole frame with a good checksum")
	}
	return fr[0], nil
}

func serveInject(ctx context.Context, ln net.Listener, w io.Writer, logf func(string, ...any)) error {
	var wmu sync.Mutex
	for {
		c, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		go func(c net.Conn) {
			defer c.Close()
			sc := bufio.NewScanner(c)
			for sc.Scan() {
				f, err := parseFrameHex(sc.Text())
				if err == nil {
					wmu.Lock()
					_, err = w.Write(f.Encode())
					wmu.Unlock()
				}
				c.SetWriteDeadline(time.Now().Add(3 * time.Second))
				if err != nil {
					logf("inject: refused %q: %v", sc.Text(), err)
					fmt.Fprintf(c, "err %v\n", err)
					continue
				}
				logf("inject: wrote %s", f)
				fmt.Fprint(c, "ok\n")
			}
		}(c)
	}
}
