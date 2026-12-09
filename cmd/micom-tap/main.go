// Command micom-tap puts the stock head unit's software, run under QEMU on
// another machine, on the real micom: the unit it is in carries the micom
// link, and everything that crosses is logged and shown on a web panel, with
// the SoC's writes held back or let through as the panel says.
//
//	unit (Linux):   micom-tap relay -tty /dev/ttyTCC2 -listen 0.0.0.0:5577
//	Mac (QEMU):     micom-tap proxy -soc unix:$SOCK -car unit:5577 -web 127.0.0.1:8080
//
// The relay is a byte pipe. The proxy is the SoC's end of the link: it reads
// frames from the SoC side (QEMU's micom chardev), forwards the micom's bytes
// to it untouched, and decides for each SoC frame whether it reaches the car.
// By default nothing does but the link's own frames (preset monitor).
// See docs/tap.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	micom "github.com/W-Floyd/go-micomd"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	switch os.Args[1] {
	case "relay":
		err = runRelay(ctx, os.Args[2:])
	case "proxy":
		err = runProxy(ctx, os.Args[2:])
	case "inject":
		err = runInject(ctx, os.Args[2:])
	case "strace":
		err = runStrace(ctx, os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		log.Fatalf("micom-tap: %v", err)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: micom-tap relay|proxy|strace|inject [flags]   (-h after the command for its flags)")
	os.Exit(2)
}

func runRelay(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("relay", flag.ExitOnError)
	tty := fs.String("tty", "/dev/ttyTCC2", "the micom's serial device")
	baud := fs.Int("baud", 115200, "baud rate")
	listen := fs.String("listen", "127.0.0.1:5577", "where the proxy connects (an address on the unit's WiFi to reach it from the Mac, or keep loopback and use ssh -L); anyone who connects writes to the micom")
	fs.Parse(args)
	f, err := openTTY(*tty, *baud)
	if err != nil {
		return err
	}
	defer f.Close()
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	log.Printf("relay: %s at %d baud <-> %s", *tty, *baud, ln.Addr())
	return bridge(ctx, f, ln, log.Printf)
}

func runProxy(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("proxy", flag.ExitOnError)
	socDial := fs.String("soc", "", "the SoC side, dialled: QEMU's micom chardev as a server (unix:/tmp/m.sock or tcp:HOST:PORT)")
	socListen := fs.String("soc-listen", "", "the SoC side, listened on, for a QEMU chardev that dials (tcp:127.0.0.1:5578)")
	carDial := fs.String("car", "", "the car side, dialled: the unit's relay (HOST:PORT)")
	carListen := fs.String("car-listen", "", "the car side, listened on, for a relay that dials")
	web := fs.String("web", "127.0.0.1:8080", "the control panel's address (it can let writes through to the car: keep it on loopback or a network you trust)")
	variant := fs.String("variant", micom.DefaultVariantName, "the car's variant, which names the frames and says which are dangerous")
	variantFile := fs.String("variant-file", "", "a variant YAML file instead of an embedded one")
	preset := fs.String("preset", "monitor", "what the SoC's writes may do at start: monitor (none reach the car), normal (known ones, not the dangerous), passthrough (all)")
	policyFile := fs.String("policy", "", "keep the panel's choices in this file (read at start, so it wins over -preset)")
	logPath := fs.String("log", "", "log every frame, both ways, as JSON lines in -record's format")
	fs.Parse(args)

	var v *micom.Variant
	var err error
	if *variantFile != "" {
		v, err = micom.LoadVariantFile(*variantFile)
	} else {
		v, err = micom.LoadVariant(*variant)
	}
	if err != nil {
		return err
	}
	socEP, err := pick("soc", *socDial, *socListen)
	if err != nil {
		return err
	}
	carEP, err := pick("car", *carDial, *carListen)
	if err != nil {
		return err
	}
	pol, err := NewPolicy(*policyFile, *preset)
	if err != nil {
		return err
	}
	soc := &side{name: "soc", ep: socEP, logf: log.Printf}
	car := &side{name: "car", ep: carEP, logf: log.Printf}
	p := NewProxy(v, *variant, pol, soc, car, log.Printf)
	if *logPath != "" {
		if err := p.OpenLog(*logPath); err != nil {
			return err
		}
		defer p.CloseLog()
	}
	st := pol.State()
	log.Printf("proxy: variant %s, policy %s (block dangerous=%v known=%v unknown=%v)", *variant, st.Preset, st.BlockDangerous, st.BlockKnown, st.BlockUnknown)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errc := make(chan error, 3)
	go func() { errc <- soc.run(ctx, p.SocHandler) }()
	go func() { errc <- car.run(ctx, p.CarHandler) }()
	go func() { errc <- p.serveWeb(ctx, *web) }()
	select {
	case <-ctx.Done():
		return nil
	case err := <-errc:
		return err
	}
}

func pick(what, dial, listen string) (endpoint, error) {
	switch {
	case dial != "" && listen != "":
		return endpoint{}, fmt.Errorf("-%s and -%s-listen: one of them", what, what)
	case dial != "":
		return parseEndpoint(dial, false)
	case listen != "":
		return parseEndpoint(listen, true)
	}
	return endpoint{}, fmt.Errorf("-%s or -%s-listen is needed", what, what)
}
