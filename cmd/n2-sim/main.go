package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/M1tsumi/Go5GSCTP/go5gsctp"
)

func main() {
	var (
		configPath = flag.String("config", "", "path to JSON config (overrides -mode/-ip/-port)")
		mode       = flag.String("mode", "server", "server or client")
		ip         = flag.String("ip", "127.0.0.1", "local ip for server; remote ip for client")
		port       = flag.Int("port", 38412, "SCTP port")
	)
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var cfg go5gsctp.AssociationConfig
	if *configPath != "" {
		c, err := go5gsctp.ReadAssociationConfigJSON(*configPath)
		if err != nil {
			log.Fatalf("read config: %v", err)
		}
		cfg = *c
	} else {
		cfg = go5gsctp.AssociationConfig{
			Mode:        go5gsctp.Mode(*mode),
			Network:     "sctp",
			LocalAddrs:  nil,
			RemoteAddrs: nil,
			Port:        *port,
			NumOStreams: 10,
			NumIStreams: 10,
			NGAPPpid:    60,
			PR: go5gsctp.PartialReliability{
				Enabled: false,
				TTL:     0,
			},
		}
	}

	switch cfg.Mode {
	case go5gsctp.ModeServer:
		if *configPath == "" {
			cfg.LocalAddrs = []string{*ip}
		}
		a, err := go5gsctp.NewAssociation(cfg)
		if err != nil {
			log.Fatalf("server NewAssociation: %v", err)
		}
		defer a.Close()
		log.Printf("listening on %v", a.LocalAddr())

		connCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		_, err = a.Accept(connCtx)
		if err != nil {
			log.Fatalf("accept: %v", err)
		}
		log.Printf("accepted from %v", a.RemoteAddr())

		buf := make([]byte, 64*1024)
		for {
			msg, n, err := a.ReceiveNGAPMessage(buf)
			if err != nil {
				log.Printf("receive: %v", err)
				return
			}
			log.Printf("rx NGAP ppid=%d stream=%d bytes=%d payload=%q", msg.PPID, msg.Stream, n, string(msg.Payload))
		}

	case go5gsctp.ModeClient:
		if *configPath == "" {
			cfg.RemoteAddrs = []string{*ip}
		}
		a, err := go5gsctp.NewAssociation(cfg)
		if err != nil {
			log.Fatalf("client NewAssociation: %v", err)
		}
		defer a.Close()
		log.Printf("connected local=%v remote=%v", a.LocalAddr(), a.RemoteAddr())

		payload := []byte(fmt.Sprintf("NGAP-UL: hello from %v at %s", a.LocalAddr(), time.Now().Format(time.RFC3339Nano)))
		if err := a.SendNGAPMessage(payload, 0); err != nil {
			log.Fatalf("send: %v", err)
		}
		log.Printf("sent %d bytes", len(payload))
		return

	default:
		log.Fatalf("invalid -mode: %q", *mode)
	}
}
