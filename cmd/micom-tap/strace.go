package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	micom "github.com/W-Floyd/go-micomd"
)

var straceLine = regexp.MustCompile(`^(?:\[pid +\d+\] |\d+ +)?(\d+\.\d+) (read|write)\((\d+), "((?:[^"\\]|\\.)*)"(\.\.\.)?, \d+\)\s+= (\d+)`)

// unescapeC reads strace's C-style string escapes back into bytes.
func unescapeC(s string) []byte {
	var out []byte
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			out = append(out, s[i])
			continue
		}
		i++
		switch c := s[i]; {
		case c == 'x' && i+1 < len(s):
			n, err := strconv.ParseUint(s[i+1:min(i+3, len(s))], 16, 8)
			if err != nil {
				out = append(out, c)
				continue
			}
			out = append(out, byte(n))
			i += 2
		case c >= '0' && c <= '7':
			j := i
			for j < len(s) && j < i+3 && s[j] >= '0' && s[j] <= '7' {
				j++
			}
			n, _ := strconv.ParseUint(s[i:j], 8, 16)
			out = append(out, byte(n))
			i = j - 1
		default:
			if r, ok := map[byte]byte{'n': '\n', 't': '\t', 'r': '\r', 'f': '\f', 'a': 7, 'b': 8, 'v': 11}[c]; ok {
				c = r
			}
			out = append(out, c)
		}
	}
	return out
}

type stKey struct {
	dir      string
	hdr      [4]byte
	cmd      byte
	name     string
	sample   string
	count    int
	firstSeq int
}

// runStrace decodes `strace -ttt -s N -e trace=read,write` logs of the stock
// micomd (see scratch/micom-strace.sh) through a variant: the micom tty's fd
// carries the link, read() is micom to SoC and write() the reverse.
func runStrace(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("strace", flag.ExitOnError)
	fd := fs.Int("fd", 9, "micomd's micom tty fd (the one whose reads are micom frames)")
	variant := fs.String("variant", micom.DefaultVariantName, "the car's variant, which names and reads the frames")
	summary := fs.Bool("summary", false, "only the table of distinct frames, not each one")
	web := fs.String("web", "", "serve the panel here (127.0.0.1:8080) and show the frames in it; the log is read as it grows if it is - (stdin)")
	inject := fs.String("inject", "", "with -web: a micom-tap inject on the unit (adb forward to it) that the panel's Send writes through")
	allowRaw := fs.Bool("allow-raw", false, "with -inject: the panel may also send any whole frame in hex")
	logPath := fs.String("log", "", "with -web: log every frame, and every send, as JSON lines (t: when it reached here, st: strace's own time)")
	fs.Parse(args)
	if fs.NArg() == 0 {
		return fmt.Errorf("usage: micom-tap strace [-fd N] [-variant V] [-summary] [-web ADDR] LOG|-...")
	}
	v, err := micom.LoadVariant(*variant)
	if err != nil {
		return err
	}
	var p *Proxy
	if *web != "" {
		pol, err := NewPolicy("", "monitor")
		if err != nil {
			return err
		}
		soc := &side{name: "soc", ep: endpoint{network: "strace", addr: fmt.Sprintf("micomd fd %d writes", *fd)}}
		car := &side{name: "car", ep: endpoint{network: "strace", addr: fmt.Sprintf("micomd fd %d reads", *fd)}}
		p = NewProxy(v, *variant, pol, soc, car, log.Printf)
		p.observe = true
		if *logPath != "" {
			if err := p.OpenLog(*logPath); err != nil {
				return err
			}
			defer p.CloseLog()
		}
		if *inject != "" {
			p.inj, p.allowRaw = &injector{*inject}, *allowRaw
		}
		go func() {
			if err := p.serveWeb(ctx, *web); err != nil {
				log.Printf("panel: %v", err)
			}
		}()
	}
	var lines, onFD, odd atomic.Int64
	if p != nil {
		go func() {
			for t := time.NewTicker(5 * time.Second); ; {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					log.Printf("input: %d lines, %d on fd %d, %d frames", lines.Load(), onFD.Load(), *fd, p.rxFrames.Load()+p.txFrames.Load())
				}
			}
		}()
	}
	rx, tx := &micom.Decoder{}, &micom.Decoder{}
	seen := map[string]*stKey{}
	seq, trunc := 0, 0
	for _, path := range fs.Args() {
		var f io.ReadCloser = os.Stdin
		if path != "-" {
			var err error
			if f, err = os.Open(path); err != nil {
				return err
			}
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			lines.Add(1)
			m := straceLine.FindStringSubmatch(sc.Text())
			if m == nil {
				if p != nil && odd.Add(1) <= 5 {
					log.Printf("unparsed: %.200q", sc.Text())
				}
				if l := sc.Text(); p != nil && (strings.Contains(l, "strace:") || strings.Contains(l, "not found")) {
					log.Print(strings.TrimSpace(l))
				}
				continue
			}
			if m[3] != strconv.Itoa(*fd) {
				continue
			}
			onFD.Add(1)
			if m[5] != "" {
				trunc++
				continue
			}
			dir, d := "rx", rx
			if m[2] == "write" {
				dir, d = "tx", tx
			}
			for _, fr := range d.Write(unescapeC(m[4])) {
				seq++
				var name, text string
				if dir == "rx" {
					name, text = v.FrameName(fr), v.Describe(fr)
				} else {
					name, text = v.SentName(fr), v.DescribeSent(fr)
				}
				k := fmt.Sprintf("%s %x %02x", dir, fr.Hdr, fr.Cmd)
				e := seen[k]
				if e == nil {
					e = &stKey{dir: dir, hdr: fr.Hdr, cmd: fr.Cmd, name: name, sample: fmt.Sprintf("%x", fr.Payload), firstSeq: seq}
					seen[k] = e
				}
				e.count++
				if p != nil {
					st, _ := strconv.ParseFloat(m[1], 64)
					if dir == "rx" {
						p.fromCarST(fr, st)
					} else {
						p.fromSocAs(fr, st, "")
					}
				}
				if !*summary && p == nil {
					if text == "" {
						text = name
					}
					fmt.Printf("%s %s %x/%02x %s [%x]\n", m[1], dir, fr.Hdr, fr.Cmd, text, fr.Payload)
				}
			}
		}
		if path != "-" {
			f.Close()
		}
		if err := sc.Err(); err != nil {
			return err
		}
	}
	if p != nil {
		log.Printf("input ended; panel stays up, Ctrl-C quits")
		<-ctx.Done()
	}
	keys := make([]*stKey, 0, len(seen))
	for _, e := range seen {
		keys = append(keys, e)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].firstSeq < keys[j].firstSeq })
	fmt.Printf("\n%d frames, %d distinct; rx dropped %d bad %d, tx dropped %d bad %d, %d truncated reads skipped\n",
		seq, len(keys), rx.Dropped, rx.BadSum, tx.Dropped, tx.BadSum, trunc)
	for _, e := range keys {
		n := e.name
		if n == "" {
			n = "?"
		}
		fmt.Printf("%6d %s %x/%02x %-28s first payload %s\n", e.count, e.dir, e.hdr, e.cmd, n, e.sample)
	}
	return nil
}
