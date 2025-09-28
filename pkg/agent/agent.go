package agent

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
)

type Agent struct {
	ServerAddr string
	LocalAddr  string
	Subdomain  string
}

// Start runs the agent
func (a *Agent) Start() error {
	conn, err := net.Dial("tcp", a.ServerAddr)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	defer conn.Close()

	_, err = conn.Write([]byte(a.Subdomain))
	if err != nil {
		return fmt.Errorf("failed to send subdomain: %w", err)
	}
	log.Println("Connected to tunnel server with subdomain:", a.Subdomain)

	reader := bufio.NewReader(conn)
	for {
		reqLine, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				log.Println("Server closed connection")
				return nil
			}
			log.Println("Error reading from server:", err)
			continue
		}
		reqLine = strings.TrimSpace(reqLine)
		if reqLine == "" {
			continue
		}

		parts := strings.SplitN(reqLine, " ", 3)
		if len(parts) < 3 {
			log.Println("Invalid request line:", reqLine)
			continue
		}
		method, path := parts[0], parts[1]

		headers := http.Header{}
		for {
			line, _ := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			hParts := strings.SplitN(line, ": ", 2)
			if len(hParts) == 2 {
				headers.Add(hParts[0], hParts[1])
			}
		}

		localURL := fmt.Sprintf("http://%s%s", a.LocalAddr, path)
		req, _ := http.NewRequest(method, localURL, nil)
		req.Header = headers

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Println("Error forwarding to local app:", err)
			conn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
			continue
		}

		// Read response body
		body := make([]byte, 0)
		if resp.Body != nil {
			body, _ = io.ReadAll(resp.Body)
			resp.Body.Close()
		}

		// Send response back to server
		responseText := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Length: %d\r\n\r\n%s",
			resp.Status, len(body), string(body))
		conn.Write([]byte(responseText))
	}
}
