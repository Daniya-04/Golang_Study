package main

import (
	"fmt"
	"time"
)

func performLongOperation(resultChan chan<- string) {
	// Simulate a long operation that takes 3 seconds.
	time.Sleep(3 * time.Second)

	// Send the result to the channel.
	resultChan <- "Operation completed successfully"
}

func main() {
	resultChan := make(chan string)

	// Start the long operation in a goroutine.
	go performLongOperation(resultChan)
	// Use select to wait for the result or timeout.
	select {
	case result := <-resultChan:
		fmt.Println(result)
	case <-time.After(2 * time.Second):
		fmt.Println("Operation timed out")
	}
}
