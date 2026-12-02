package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

const (
	ListenAddr = "127.0.0.1:8079"
	TargetAddr = "127.0.0.1:8080"
	FakePing   = 500 * time.Millisecond // Adjust your fake latency here
)

func main() {
	listener, err := net.Listen("tcp", ListenAddr)
	if err != nil {
		fmt.Printf("Error starting TCP listener: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = listener.Close() }()

	fmt.Printf("[*] TCP Proxy running: %s <---> %s (Fake Ping: %v)\n", ListenAddr, TargetAddr, FakePing)

	for {
		clientConn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Error accepting client connection: %v\n", err)
			continue
		}

		// Handle each client connection concurrently
		go handleConnection(clientConn)
	}
}

func handleConnection(clientConn net.Conn) {
	defer func() { _ = clientConn.Close() }()

	// Connect to the actual target application on port 8080
	targetConn, err := net.Dial("tcp", TargetAddr)
	if err != nil {
		fmt.Printf("Error connecting to target %s: %v\n", TargetAddr, err)
		return
	}
	defer func() { _ = targetConn.Close() }()

	// Use a channel or wait group to close both sides when one disconnects
	done := make(chan struct{})

	// Direction 1: Client -> Target (8079 to 8080) with fake ping delay
	go func() {
		defer close(done)
		proxyWithDelay(clientConn, targetConn, FakePing)
	}()

	// Direction 2: Target -> Client (8080 to 8079) with fake ping delay
	go func() {
		proxyWithDelay(targetConn, clientConn, FakePing)
	}()

	<-done
}

// proxyWithDelay reads from source, sleeps for the fake ping duration, and writes to destination
func proxyWithDelay(src net.Conn, dst net.Conn, delay time.Duration) {
	buf := make([]byte, 32*1024)
	for {
		n, err := src.Read(buf)
		if err != nil {
			// if err != io.EOF {
			// Connection closed or reset
			// }
			break
		}

		if n > 0 {
			// Copy data chunk to prevent race conditions during sleep
			data := make([]byte, n)
			copy(data, buf[:n])

			// Simulate fake ping/latency
			time.Sleep(delay)

			_, err = dst.Write(data)
			if err != nil {
				break
			}
		}
	}
}
