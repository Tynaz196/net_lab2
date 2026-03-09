package main

import (
	"fmt"
	"time"
)

// Task 1.1: counter counts from 1 to max, printing each number
func counter(name string, max int) {
	for i := 1; i <= max; i++ {
		fmt.Printf("Counter %s: %d\n", name, i)
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Printf("Counter %s finished!\n", name)
}

func threeCounters() {
	fmt.Println("=== Three Counters ===")

	go counter("A", 3)
	go counter("B", 4)
	go counter("C", 5)

	time.Sleep(2 * time.Second)
	fmt.Println("All done!")
}

// Task 1.2: fetchWebsite simulates fetching data from a website
func fetchWebsite(name string, delayMs int) {
	fmt.Printf("Fetching %s...\n", name)
	time.Sleep(time.Duration(delayMs) * time.Millisecond)
	fmt.Printf("✓ Got data from %s\n", name)
}

func websiteFetcher() {
	fmt.Println("=== Fetching Websites ===")
	start := time.Now()

	go fetchWebsite("Google.com", 200)
	go fetchWebsite("Facebook.com", 400)
	go fetchWebsite("Amazon.com", 300)
	go fetchWebsite("Twitter.com", 150)

	time.Sleep(500 * time.Millisecond)
	fmt.Printf("\nCompleted in: %s\n", time.Since(start))
}
