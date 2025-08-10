package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	host := "localhost"
	port := "8080"
	
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	
	// Connect to the server
	conn, err := net.Dial("tcp", host+":"+port)
	if err != nil {
		log.Fatal("Failed to connect to server:", err)
	}
	defer conn.Close()
	
	fmt.Printf("Connected to server at %s:%s\n", host, port)
	fmt.Println("Type messages to send to server. Type 'quit' to exit.")
	
	// Start a goroutine to read messages from server
	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			fmt.Printf("Server: %s\n", scanner.Text())
		}
	}()
	
	// Read input from user and send to server
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("You: ")
		if !scanner.Scan() {
			break
		}
		
		message := strings.TrimSpace(scanner.Text())
		if message == "" {
			continue
		}
		
		_, err := conn.Write([]byte(message + "\n"))
		if err != nil {
			log.Printf("Failed to send message: %v", err)
			break
		}
		
		if message == "quit" {
			break
		}
	}
	
	fmt.Println("Disconnected from server.")
}
