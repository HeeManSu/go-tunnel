package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
)

type TunnelServer struct {
	mu                sync.RWMutex
	activeConnections map[string]net.Conn
}

func NewTunnelServer() *TunnelServer {
	return &TunnelServer{
		activeConnections: make(map[string]net.Conn),
	}
}

func (s *TunnelServer) handleAgentConnection(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 256)
	n, err := conn.Read(buf)
	if err != nil {
		log.Println("failed to read subdomain:", err)
		return
	}
	subdomain := strings.TrimSpace(string(buf[:n]))

	s.mu.Lock()
	s.activeConnections[subdomain] = conn
	s.mu.Unlock()
	log.Printf("Registered tunnel: %s\n", subdomain)

	select {}
}

func (s *TunnelServer) handleHTTP(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/"), "/", 2)
	if len(pathParts) == 0 || pathParts[0] == "" {
		http.Error(w, "Missing tunnel name", http.StatusBadRequest)
		return
	}

	subdomain := pathParts[0]
	restPath := "/"
	if len(pathParts) == 2 {
		restPath += pathParts[1]
	}

	s.mu.RLock()
	agentConn, ok := s.activeConnections[subdomain]
	s.mu.RUnlock()
	if !ok {
		http.Error(w, "Tunnel not found", http.StatusNotFound)
		return
	}

	requestLine := fmt.Sprintf("%s %s %s\r\n", r.Method, restPath, r.Proto)
	headers := ""
	for name, values := range r.Header {
		for _, v := range values {
			headers += fmt.Sprintf("%s: %s\r\n", name, v)
		}
	}
	fullRequest := requestLine + headers + "\r\n"

	_, err := agentConn.Write([]byte(fullRequest))
	if err != nil {
		http.Error(w, "Failed to forward to agent", http.StatusBadGateway)
		return
	}

	respBuf := make([]byte, 4096)
	n, err := agentConn.Read(respBuf)
	if err != nil && err != io.EOF {
		http.Error(w, "Failed to read from agent", http.StatusBadGateway)
		return
	}

	w.Write(respBuf[:n])
}

func (s *TunnelServer) ListenForAgents(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Println("Listening for agents on", addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("Accept error:", err)
			continue
		}
		go s.handleAgentConnection(conn)
	}
}

func (s *TunnelServer) ListenHTTP(addr string) error {
	http.HandleFunc("/", s.handleHTTP)
	log.Println("Listening for public HTTP on", addr)
	return http.ListenAndServe(addr, nil)
}
