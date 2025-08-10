package cluster

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

type TCPServer struct {
	port     string
	listener net.Listener
	clients  map[net.Conn]bool
	quit     chan struct{}
	mu       sync.Mutex
}

func NewTCPServer(port string) *TCPServer {
	return &TCPServer{
		port:    port,
		clients: make(map[net.Conn]bool),
		quit:    make(chan struct{}),
	}
}

func (s *TCPServer) Start() error {
	listener, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		return fmt.Errorf("failed to start listener: %w", err)
	}
	s.listener = listener
	log.Printf("Server listening on %s", listener.Addr().String())

	// Handle graceful shutdown
	go s.handleShutdown()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return nil
			default:
				log.Printf("Failed to accept connection: %v", err)
			}
			continue
		}

		s.mu.Lock()
		s.clients[conn] = true
		s.mu.Unlock()
		log.Printf("New client connected: %s", conn.RemoteAddr().String())

		go s.handleClient(conn)
	}
}

func (s *TCPServer) Stop() {
	close(s.quit)
	if s.listener != nil {
		s.listener.Close()
	}

	s.mu.Lock()
	for conn := range s.clients {
		conn.Close()
	}
	s.mu.Unlock()
}

func (s *TCPServer) handleClient(conn net.Conn) {
	defer func() {
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
		conn.Close()
		log.Printf("Client disconnected: %s", conn.RemoteAddr().String())
	}()

	buffer := make([]byte, 1024)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			log.Printf("Error reading from client %s: %v", conn.RemoteAddr().String(), err)
			return
		}

		message := string(buffer[:n])
		log.Printf("Received from %s: %s", conn.RemoteAddr().String(), message)

		if message == "quit\n" || message == "quit\r\n" {
			return
		}

		response := fmt.Sprintf("Echo: %s", message)
		conn.Write([]byte(response))
	}
}

func (s *TCPServer) handleShutdown() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	log.Println("Shutting down server...")
	s.Stop()
	os.Exit(0)
}
