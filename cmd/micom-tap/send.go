package main

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	micom "github.com/W-Floyd/go-micomd"
)

// injector writes frames to a micom-tap inject on the unit.
type injector struct{ addr string }

func (j *injector) send(f micom.Frame) error {
	c, err := net.DialTimeout("tcp", j.addr, 3*time.Second)
	if err != nil {
		return fmt.Errorf("inject %s: %w", j.addr, err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := fmt.Fprintf(c, "%x\n", f.Encode()); err != nil {
		return err
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		return fmt.Errorf("inject %s: %w", j.addr, err)
	}
	if line = strings.TrimSpace(line); line != "ok" {
		return errors.New(line)
	}
	return nil
}

// SendRequest is a frame the panel asks to send: a message of the variant by
// name with its payload in hex, or, with -allow-raw, a whole frame in hex.
type SendRequest struct {
	Name    string `json:"name"`
	Payload string `json:"payload"`
	Hex     string `json:"hex"`
	// Confirm is the person's yes to a frame the variant marks dangerous.
	Confirm bool `json:"confirm"`
}

type sendError struct {
	status int
	msg    string
}

func (e *sendError) Error() string { return e.msg }

// Send builds the frame, refuses the link's own and any dangerous one not
// confirmed, writes it through the injector and records it as sent.
func (p *Proxy) Send(r SendRequest) (micom.Frame, error) {
	if p.inj == nil {
		return micom.Frame{}, &sendError{http.StatusNotImplemented, "no injector: start with -inject HOST:PORT"}
	}
	var f micom.Frame
	var err error
	switch {
	case r.Hex != "":
		if !p.allowRaw {
			return f, &sendError{http.StatusForbidden, "raw frames are off: start with -allow-raw"}
		}
		f, err = parseFrameHex(r.Hex)
	default:
		var pl []byte
		if pl, err = hex.DecodeString(strings.Join(strings.Fields(r.Payload), "")); err == nil {
			f, err = p.v.BuildSent(r.Name, pl)
		}
	}
	if err != nil {
		return f, &sendError{http.StatusBadRequest, err.Error()}
	}
	if isLink(f) {
		return f, &sendError{http.StatusForbidden, "the link's own frames are not sent from here"}
	}
	if name, danger := p.v.ClassifyWrite(f); danger != "" && !r.Confirm {
		if name == "" {
			name = fmt.Sprintf("%x/%02x", f.Hdr, f.Cmd)
		}
		return f, &sendError{http.StatusConflict, name + " is dangerous: " + danger}
	}
	if err := p.inj.send(f); err != nil {
		return f, &sendError{http.StatusBadGateway, err.Error()}
	}
	p.logf("sent %s", f)
	p.fromSocAs(f, 0, "sent")
	return f, nil
}
