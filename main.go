package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

const (
	DefaultPort = "8080"
	Network     = "tcp"
)

func main() {
	port := DefaultPort
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	server := NewTCPServer(port)
	
	// Handle graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-c
		fmt.Println("\nShutting down server...")
		server.Stop()
		os.Exit(0)
	}()

	log.Printf("Starting TCP server on port %s", port)
	if err := server.Start(); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

type TCPServer struct {
	port     string
	listener net.Listener
	clients  map[net.Conn]bool
	quit     chan bool
}

func NewTCPServer(port string) *TCPServer {
	return &TCPServer{
		port:    port,
		clients: make(map[net.Conn]bool),
		quit:    make(chan bool),
	}
}

func (s *TCPServer) Start() error {
	listener, err := net.Listen(Network, ":"+s.port)
	if err != nil {
		return fmt.Errorf("failed to start listener: %w", err)
	}
	
	s.listener = listener
	log.Printf("TCP Server listening on %s", listener.Addr().String())
	
	for {
		select {
		case <-s.quit:
			return nil
		default:
			conn, err := listener.Accept()
			if err != nil {
				log.Printf("Failed to accept connection: %v", err)
				continue
			}
			
			s.clients[conn] = true
			log.Printf("New client connected: %s", conn.RemoteAddr().String())
			
			// Handle client in a separate goroutine
			go s.handleClient(conn)
		}
	}
}

func (s *TCPServer) Stop() {
	close(s.quit)
	
	if s.listener != nil {
		s.listener.Close()
	}
	
	// Close all client connections
	for conn := range s.clients {
		conn.Close()
	}
}

func (s *TCPServer) handleClient(conn net.Conn) {
	defer func() {
		conn.Close()
		delete(s.clients, conn)
		log.Printf("Client disconnected: %s", conn.RemoteAddr().String())
	}()
	
	// Send welcome message
	welcome := "Welcome to TCP Cluster Server!\nType 'quit' to disconnect.\n"
	conn.Write([]byte(welcome))
	
	buffer := make([]byte, 1024)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			log.Printf("Error reading from client %s: %v", conn.RemoteAddr().String(), err)
			return
		}
		
		message := string(buffer[:n])
		log.Printf("Received from %s: %s", conn.RemoteAddr().String(), message)
		
		// Check if client wants to quit
		if message == "quit\n" || message == "quit\r\n" {
			conn.Write([]byte("Goodbye!\n"))
			return
		}
		
		// Echo the message back
		response := fmt.Sprintf("Echo: %s", message)
		conn.Write([]byte(response))
		
		// Broadcast to all other clients
		s.broadcast(fmt.Sprintf("[%s]: %s", conn.RemoteAddr().String(), message), conn)
	}
}

func (s *TCPServer) broadcast(message string, sender net.Conn) {
	for conn := range s.clients {
		if conn != sender {
			conn.Write([]byte(message))
		}
	}
}
