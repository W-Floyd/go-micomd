package main

import (
	"context"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// bridge joins the micom's tty to whoever is connected to ln, byte for byte.
// One client at a time, the newest: a WiFi link that died without a FIN
// leaves nothing stale. With no client, the micom's bytes are dropped.
func bridge(ctx context.Context, tty io.ReadWriter, ln net.Listener, logf func(string, ...any)) error {
	var (
		mu     sync.Mutex
		cur    net.Conn
		wmu    sync.Mutex // writes to the tty
		toCar  atomic.Uint64
		toTTY  atomic.Uint64
		nobody atomic.Uint64
	)
	go func() { <-ctx.Done(); ln.Close() }()
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				logf("relay: micom -> client %d B, client -> micom %d B, %d B with no client", toCar.Load(), toTTY.Load(), nobody.Load())
			}
		}
	}()
	// The tty's reader runs for good, so its bytes are never left queued
	// against a client that arrives late.
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := tty.Read(buf)
			if n > 0 {
				mu.Lock()
				c := cur
				mu.Unlock()
				if c == nil {
					nobody.Add(uint64(n))
				} else {
					c.SetWriteDeadline(time.Now().Add(3 * time.Second))
					if _, werr := c.Write(buf[:n]); werr != nil {
						c.Close()
					} else {
						toCar.Add(uint64(n))
					}
				}
			}
			if err != nil {
				if ctx.Err() == nil {
					logf("relay: tty read: %v", err)
				}
				ln.Close()
				return
			}
		}
	}()
	for {
		c, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if tc, ok := c.(*net.TCPConn); ok {
			tc.SetNoDelay(true)
			tc.SetKeepAlive(true)
			tc.SetKeepAlivePeriod(15 * time.Second)
		}
		mu.Lock()
		old := cur
		cur = c
		mu.Unlock()
		if old != nil {
			old.Close()
		}
		logf("relay: client %s", c.RemoteAddr())
		go func(c net.Conn) {
			buf := make([]byte, 4096)
			for {
				n, err := c.Read(buf)
				if n > 0 {
					wmu.Lock()
					_, werr := tty.Write(buf[:n])
					wmu.Unlock()
					if werr != nil {
						logf("relay: tty write: %v", werr)
					} else {
						toTTY.Add(uint64(n))
					}
				}
				if err != nil {
					break
				}
			}
			c.Close()
			mu.Lock()
			if cur == c {
				cur = nil
			}
			mu.Unlock()
			logf("relay: client %s gone", c.RemoteAddr())
		}(c)
	}
}
