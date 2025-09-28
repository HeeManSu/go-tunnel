# Go Tunnel

A simple tunnel/proxy tool written in Go that lets you expose your local web server to the internet through a tunnel server. Think of it as a basic version of ngrok, but much simpler.

## What it does

This tool helps you share your local development server (like a React app running on `localhost:3000`) with others by creating a public URL. Instead of dealing with port forwarding or complex networking, you just run an agent that connects to a tunnel server and your local app is accessible via a public URL.

## How it works

The system has three main parts:

1. **Your local app** - Any web server running on your machine (default: `localhost:3000`)
2. **Tunnel server** - A server that handles incoming requests and routes them to the right agent
3. **Agent** - A small program that connects your local app to the tunnel server

Here's the flow:

```
Your Local App ←→ Agent ←→ Tunnel Server ←→ Internet
```

## Quick start

### 1. Start the tunnel server

```bash
go run cmd/server/main.go
```

This will start the server listening on:

- Port 8080 for agent connections
- Port 9090 for public HTTP requests

### 2. Start an agent

```bash
go run cmd/agent/main.go -subdomain=myapp -local=localhost:3000
```

This connects an agent with the subdomain "myapp" to your local app running on port 3000.

### 3. Access your app

Once both are running, you can access your local app at:

```
http://localhost:9090/myapp/
```

Any path you add after `/myapp/` will be forwarded to your local app. So if your local app has a route at `/api/users`, you'd access it via `http://localhost:9090/myapp/api/users`.

## Example

Let's say you have a simple web server running locally:

```bash
# Terminal 1: Start your local app
python -m http.server 3000

# Terminal 2: Start the tunnel server
go run cmd/server/main.go

# Terminal 3: Start the agent
go run cmd/agent/main.go -subdomain=mysite
```

Now you can visit `http://localhost:9090/mysite/` and see your local web server's content!

## Command line options

The agent accepts a few flags:

- `-subdomain`: The name for your tunnel (default: "demo")
- `-local`: Your local app's address (default: "localhost:3000")
- `-server`: The tunnel server address (default: "localhost:8080")

## How the magic happens

1. **Agent connects**: The agent opens a TCP connection to the server and sends its subdomain name
2. **Server remembers**: The server stores which agent handles which subdomain
3. **Request comes in**: Someone visits `http://localhost:9090/mysite/some/path`
4. **Server routes**: The server looks up "mysite" and finds the right agent
5. **Agent forwards**: The agent sends the request to your local app
6. **Response flows back**: Your app's response travels back through the agent and server to the user

## What's missing (future improvements)

This is a basic prototype, so there's plenty of room for improvement:

- **Real domain names**: Right now you need to use `localhost:9090`. A real version would use actual domains like `myapp.tunnel.com`
- **HTTPS support**: Everything is HTTP right now
- **Multiple requests**: Currently handles one request at a time per agent
- **Authentication**: Anyone can create tunnels - you'd want some security
- **Better error handling**: More robust error messages and recovery
- **Web dashboard**: A nice UI to see active tunnels and manage them

## Why I built this

I wanted to understand how tunneling tools like ngrok work under the hood. This is a simplified version that demonstrates the core concepts without all the production features. It's been a great learning project for understanding TCP connections, HTTP proxying, and Go networking.

## License

This is just a learning project, so feel free to use it however you want.
