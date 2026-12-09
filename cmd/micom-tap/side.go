package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// endpoint is where one end of the tap is: "unix:PATH", "tcp:HOST:PORT" or
// HOST:PORT, dialled or listened on.
type endpoint struct {
	listen  bool
	network string
	addr    string
}

func parseEndpoint(s string, listen bool) (endpoint, error) {
	e := endpoint{listen: listen, network: "tcp", addr: s}
	switch {
	case strings.HasPrefix(s, "unix:"):
		e.network, e.addr = "unix", s[5:]
	case strings.HasPrefix(s, "tcp:"):
		e.addr = s[4:]
	}
	if e.addr == "" {
		return e, fmt.Errorf("empty address %q", s)
	}
	return e, nil
}

func (e endpoint) String() string {
	if e.network == "strace" {
		return e.addr
	}
	v := "dial"
	if e.listen {
		v = "listen"
	}
	return v + " " + e.network + ":" + e.addr
}

var errNoConn = errors.New("not connected")

// side is one end of the tap: it keeps a connection up (dialling again, or
// taking the newest one that arrives) and reads it.
type side struct {
	name string
	ep   endpoint
	logf func(string, ...any)

	mu    sync.Mutex
	conn  net.Conn
	since time.Time
	up    atomic.Bool

	bytesIn, bytesOut, connects atomic.Uint64

	// onUp is called when the connection comes or goes.
	onUp func(up bool)
}

// write sends b on the current connection, whole.
func (s *side) write(b []byte) error {
	s.mu.Lock()
	c := s.conn
	s.mu.Unlock()
	if c == nil {
		return errNoConn
	}
	c.SetWriteDeadline(time.Now().Add(3 * time.Second))
	n, err := c.Write(b)
	s.bytesOut.Add(uint64(n))
	if err != nil {
		c.Close() // the reader sees it and the side comes up again
	}
	return err
}

func (s *side) status() (up bool, since time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ep.network == "strace" {
		return true, time.Time{}
	}
	return s.conn != nil, s.since
}

// run keeps the side connected until ctx ends. handler is made afresh for
// each connection and gets every chunk read.
func (s *side) run(ctx context.Context, handler func() func([]byte)) error {
	if s.ep.listen {
		ln, err := net.Listen(s.ep.network, s.ep.addr)
		if err != nil {
			return err
		}
		go func() { <-ctx.Done(); ln.Close() }()
		s.logf("%s: listening on %s", s.name, ln.Addr())
		for {
			c, err := ln.Accept()
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
			s.mu.Lock()
			old := s.conn
			s.mu.Unlock()
			if old != nil {
				old.Close() // the newest wins: a dead WiFi link leaves no stale one
			}
			go s.serve(c, handler())
		}
	}
	for ctx.Err() == nil {
		d := net.Dialer{Timeout: 5 * time.Second, KeepAlive: 15 * time.Second}
		c, err := d.DialContext(ctx, s.ep.network, s.ep.addr)
		if err != nil {
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
			}
			continue
		}
		s.serve(c, handler())
	}
	return nil
}

func (s *side) serve(c net.Conn, handle func([]byte)) {
	if tc, ok := c.(*net.TCPConn); ok {
		tc.SetNoDelay(true)
		tc.SetKeepAlive(true)
		tc.SetKeepAlivePeriod(15 * time.Second)
	}
	s.mu.Lock()
	s.conn, s.since = c, time.Now()
	s.mu.Unlock()
	s.up.Store(true)
	s.connects.Add(1)
	s.logf("%s: connected (%s)", s.name, c.RemoteAddr())
	if s.onUp != nil {
		s.onUp(true)
	}
	buf := make([]byte, 4096)
	for {
		n, err := c.Read(buf)
		if n > 0 {
			s.bytesIn.Add(uint64(n))
			handle(buf[:n])
		}
		if err != nil {
			break
		}
	}
	c.Close()
	s.mu.Lock()
	if s.conn == c {
		s.conn = nil
		s.up.Store(false)
	}
	cur := s.conn != nil
	s.mu.Unlock()
	s.logf("%s: disconnected", s.name)
	if s.onUp != nil && !cur {
		s.onUp(false)
	}
}
