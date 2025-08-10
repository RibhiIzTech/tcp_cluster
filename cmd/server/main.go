package main

import (
	"log"
	"tcp_cluster/pkg/cluster"
)

func main() {
	server := cluster.NewTCPServer("8080")
	log.Println("Starting server on port 8080...")
	if err := server.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
