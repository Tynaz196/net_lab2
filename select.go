package main

import (
	"fmt"
	"time"
)

// Task 4.1: searchEngineA simulates Engine A search (300ms)
func searchEngineA(query string, ch chan string) {
	time.Sleep(300 * time.Millisecond)
	ch <- fmt.Sprintf("Results from Engine A for '%s'", query)
}

// Task 4.1: searchEngineB simulates Engine B search (200ms)
func searchEngineB(query string, ch chan string) {
	time.Sleep(200 * time.Millisecond)
	ch <- fmt.Sprintf("Results from Engine B for '%s'", query)
}

func searchRace() {
	fmt.Println("=== Search Race ===")
	query := "golang concurrency"

	chA := make(chan string)
	chB := make(chan string)

	start := time.Now()

	go searchEngineA(query, chA)
	go searchEngineB(query, chB)

	select {
	case result := <-chA:
		fmt.Printf("Engine A won! (%s)\n", time.Since(start))
		fmt.Println(result)
	case result := <-chB:
		fmt.Printf("Engine B won! (%s)\n", time.Since(start))
		fmt.Println(result)
	}
}
