package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vpn-client/session"
	"vpn-client/tun"
	"vpn-client/transport"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C gracefully
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		log.Println("Shutting down...")
		cancel()
	}()

	// 1. Create the Tunnel
	iface, err := tun.NewInterface("vpn0", "10.0.0.1", 1500)
	if err != nil {
		log.Fatalf("TUN error: %v", err)
	}
	defer iface.Close()

	// 2. Create the session manager
	manager := session.NewManager(2 * time.Minute)
	manager.Run(ctx)

	// 3. Transport
	transport, err := transport.NewUDPTransport(":5555", "127.0.0.1:5555")
	if err != nil {
		log.Fatalf("Transport error: %v", err)
	}

	// Wire the channels
	go iface.ReadLoop(ctx, manager.FromTun)
	go iface.WriteLoop(ctx, manager.ToTun)

	go transport.ReadLoop(ctx, manager.FromNet)
	go transport.WriteLoop(ctx, manager.ToNet)

	log.Println("VPN test harness running")

	<-ctx.Done()
	log.Println("Process terminated successfully")
}
