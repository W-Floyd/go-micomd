package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"net"
	"net/http"
	"sync"
	"testing"

	micom "github.com/W-Floyd/go-micomd"
)

type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *lockedBuf) bytes() []byte {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]byte(nil), l.b.Bytes()...)
}

func TestSend(t *testing.T) {
	v, err := micom.LoadVariant("kia-ev6-gen5w")
	if err != nil {
		t.Fatal(err)
	}
	lock := micom.Frame{Hdr: [4]byte{0xc1, 0x44, 0x00, 0x44}, Cmd: 0x04, Payload: []byte{1}}
	cases := []struct {
		name     string
		req      SendRequest
		allowRaw bool
		status   int // 0: sent
		wrote    []byte
	}{
		{"known message", SendRequest{Name: "body-precrank", Payload: "01", Confirm: true}, false, 0, micom.Frame{Hdr: [4]byte{0xc1, 0x44, 0x00, 0x44}, Cmd: 0x07, Payload: []byte{1}}.Encode()},
		{"dangerous needs a yes", SendRequest{Name: "body-door-lock", Payload: "01"}, false, http.StatusConflict, nil},
		{"dangerous confirmed", SendRequest{Name: "body-door-lock", Payload: "01", Confirm: true}, false, 0, lock.Encode()},
		{"wrong payload length", SendRequest{Name: "body-door-lock", Payload: "0102", Confirm: true}, false, http.StatusBadRequest, nil},
		{"unknown name", SendRequest{Name: "nope", Confirm: true}, false, http.StatusBadRequest, nil},
		{"raw is off", SendRequest{Hex: "ff"}, false, http.StatusForbidden, nil},
		{"raw bad checksum", SendRequest{Hex: "ffc144004404000200"}, true, http.StatusBadRequest, nil},
		{"raw whole frame", SendRequest{Hex: hex.EncodeToString((micom.Frame{Hdr: [4]byte{1, 2, 3, 4}, Cmd: 5}.Encode())), Confirm: true}, true, 0, micom.Frame{Hdr: [4]byte{1, 2, 3, 4}, Cmd: 5}.Encode()},
		{"link frames never", SendRequest{Hex: hex.EncodeToString((micom.Frame{Hdr: [4]byte{0x8a, 1, 1, 1}, Cmd: 0x0f, Payload: []byte{0x3c}}.Encode())), Confirm: true}, true, http.StatusForbidden, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			tty := &lockedBuf{}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			go serveInject(ctx, ln, tty, t.Logf)
			defer ln.Close()
			pol, _ := NewPolicy("", "monitor")
			p := NewProxy(v, "kia-ev6-gen5w", pol, &side{name: "soc"}, &side{name: "car"}, t.Logf)
			p.observe, p.inj, p.allowRaw = true, &injector{ln.Addr().String()}, c.allowRaw
			_, err = p.Send(c.req)
			got := 0
			if se, ok := err.(*sendError); ok {
				got = se.status
			} else if err != nil {
				t.Fatal(err)
			}
			if got != c.status {
				t.Fatalf("status %d (%v), want %d", got, err, c.status)
			}
			if !bytes.Equal(tty.bytes(), c.wrote) {
				t.Fatalf("tty got %x, want %x", tty.bytes(), c.wrote)
			}
			if c.status == 0 && p.txFrames.Load() != 1 {
				t.Fatalf("a sent frame is not recorded")
			}
		})
	}
}
