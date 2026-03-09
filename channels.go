package main

import (
	"fmt"
	"time"
)

// Task 2.1: calculateSum loops through numbers and sends sum to channel
func calculateSum(numbers []int, result chan int) {
	sum := 0
	for _, n := range numbers {
		sum += n
		time.Sleep(100 * time.Millisecond)
	}
	result <- sum
}

// Task 2.1: calculateAverage loops through numbers and sends average to channel
func calculateAverage(numbers []int, result chan float64) {
	sum := 0
	for _, n := range numbers {
		sum += n
		time.Sleep(100 * time.Millisecond)
	}
	result <- float64(sum) / float64(len(numbers))
}

func concurrentCalculator() {
	fmt.Println("=== Concurrent Calculator ===")
	numbers := []int{10, 20, 30, 40, 50}
	fmt.Printf("Numbers: %v\n", numbers)

	sumChan := make(chan int)
	avgChan := make(chan float64)

	start := time.Now()

	go calculateSum(numbers, sumChan)
	go calculateAverage(numbers, avgChan)

	sum := <-sumChan
	avg := <-avgChan

	fmt.Printf("Sum: %d\n", sum)
	fmt.Printf("Average: %.1f\n", avg)
	fmt.Printf("Time: %s (concurrent)\n", time.Since(start))
	fmt.Println("Sequential would take 1000ms")
}

// Task 2.2: sender sends `count` messages to the messages channel
func sender(name string, messages chan string, count int) {
	for i := 1; i <= count; i++ {
		msg := fmt.Sprintf("Message %d from %s", i, name)
		messages <- msg
		time.Sleep(150 * time.Millisecond)
	}
}

func messageQueue() {
	fmt.Println("=== Message Queue ===")

	// Buffered channel with capacity 10
	messages := make(chan string, 10)

	// Start 3 senders concurrently
	go sender("Alice", messages, 3)
	go sender("Bob", messages, 2)
	go sender("Charlie", messages, 4)

	// Receive all 9 messages (3+2+4)
	for i := 0; i < 9; i++ {
		fmt.Println(<-messages)
	}

	fmt.Println("\nAll messages received!")
}
