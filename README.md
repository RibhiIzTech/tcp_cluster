# TCP Cluster Server

A simple TCP connection server written in Go for learning and experimentation with network programming concepts.

## Features

- **Multi-client support** - Handle multiple concurrent TCP connections
- **Message broadcasting** - Messages from one client are broadcast to all other connected clients
- **Echo functionality** - Server echoes back received messages
- **Graceful shutdown** - Proper cleanup of connections and resources
- **Configurable port** - Run on any available port (default: 8080)

## Project Structure

```
tcp_cluster/
├── main.go              # TCP server implementation
├── client.go            # Simple TCP client for testing
├── go.mod              # Go module definition
└── README.md           # This file
```

## Getting Started

### Prerequisites

- Go 1.24.6 or later
- A terminal/command prompt

### Running the Server

1. **Start the TCP server:**
   ```bash
   go run main.go
   ```
   
   Or specify a custom port:
   ```bash
   go run main.go 9000
   ```

2. **The server will start and listen for connections:**
   ```
   Starting TCP server on port 8080
   TCP Server listening on [::]:8080
   ```

### Connecting Clients

#### Option 1: Use the included Go client
```bash
# In a new terminal window
go run client.go

# Or specify a custom port
go run client.go 9000
```

#### Option 2: Use telnet (macOS/Linux)
```bash
telnet localhost 8080
```

#### Option 3: Use netcat (nc)
```bash
nc localhost 8080
```

### Usage Example

1. Start the server:
   ```bash
   go run main.go
   ```

2. Connect multiple clients in separate terminals:
   ```bash
   go run client.go
   ```

3. Type messages in any client - they will be echoed back and broadcast to all other connected clients.

4. Type `quit` to disconnect a client gracefully.

5. Press `Ctrl+C` to shut down the server.

## Server Behavior

- **Welcome Message**: New clients receive a welcome message upon connection
- **Echo**: All messages are echoed back to the sender
- **Broadcast**: Messages are also sent to all other connected clients
- **Logging**: Server logs connection events and received messages
- **Graceful Disconnect**: Clients can type "quit" to disconnect cleanly

## Building the Project

### Build the server:
```bash
go build -o tcp-server main.go
./tcp-server
```

### Build the client:
```bash
go build -o tcp-client client.go
./tcp-client
```

## Development

### Code Structure

- **TCPServer struct**: Main server implementation with client management
- **handleClient()**: Goroutine function for processing individual client connections
- **broadcast()**: Function to send messages to all connected clients
- **Graceful shutdown**: Signal handling for clean server termination

### Key Concepts Demonstrated

- TCP socket programming in Go
- Concurrent client handling with goroutines
- Channel-based communication
- Signal handling for graceful shutdown
- Network error handling
- Client connection management

## Contributing

This is a learning project! Feel free to:
- Add new features (authentication, rooms, file transfer, etc.)
- Improve error handling
- Add configuration files
- Implement different message formats
- Add unit tests

## License

This project is for educational purposes. Feel free to use and modify as needed.

## Future Ideas

- [ ] Add authentication system
- [ ] Implement chat rooms/channels
- [ ] Add file transfer capability
- [ ] Create a web-based client interface
- [ ] Add message persistence
- [ ] Implement custom protocol commands
- [ ] Add connection limits and rate limiting
- [ ] Create configuration file support
