package main

import (
	pkg "go-tunnel/pkg/server"
	"log"
)

func main() {
	// Create a new Tunnel Server instance
	tunnelServer := pkg.NewTunnelServer()

	// Listen for agent connections (TCP)
	go func() {
		if err := tunnelServer.ListenForAgents(":8080"); err != nil {
			log.Fatal("Agent listener error:", err)
		}
	}()

	// Listen for public HTTP requests
	if err := tunnelServer.ListenHTTP(":9090"); err != nil {
		log.Fatal("HTTP listener error:", err)
	}
}
