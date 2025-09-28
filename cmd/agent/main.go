package main

import (
	"flag"
	"log"

	"go-tunnel/pkg/agent"
)

func main() {
	tunnelName := flag.String("subdomain", "demo", "Tunnel name/subdomain")
	localAddr := flag.String("local", "localhost:3000", "Local app address")
	serverAddr := flag.String("server", "localhost:8080", "Tunnel server address")
	flag.Parse()

	a := &agent.Agent{
		ServerAddr: *serverAddr,
		LocalAddr:  *localAddr,
		Subdomain:  *tunnelName,
	}

	if err := a.Start(); err != nil {
		log.Fatal(err)
	}
}
