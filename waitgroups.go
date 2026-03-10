package main

import (
	"fmt"
	"sync"
	"time"
)

// Task 3.1: downloadFile simulates downloading a file using WaitGroup
func downloadFile(filename string, sizeMB int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Downloading %s (%dMB)...\n", filename, sizeMB)
	time.Sleep(time.Duration(sizeMB*100) * time.Millisecond)
	fmt.Printf("✓ %s complete!\n", filename)
}

func fileDownloader() {
	fmt.Println("=== File Downloader ===")
	start := time.Now()

	files := map[string]int{
		"video.mp4":   8,
		"song.mp3":    4,
		"photo.jpg":   2,
		"doc.pdf":     5,
		"archive.zip": 6,
	}

	var wg sync.WaitGroup

	for filename, size := range files {
		wg.Add(1)
		go downloadFile(filename, size, &wg)
	}

	wg.Wait()
	fmt.Printf("\n✓ All downloads complete! (%s)\n", time.Since(start))
	fmt.Println("Sequential would take 2500ms")
}

// Task 3.2: findEvens finds even numbers and sends them to result channel
func findEvens(numbers []int, result chan []int, wg *sync.WaitGroup) {
	defer wg.Done()
	var evens []int
	for _, num := range numbers {
		if num%2 == 0 {
			evens = append(evens, num)
		}
		time.Sleep(50 * time.Millisecond)
	}
	result <- evens
}

// Task 3.2: findOdds finds odd numbers and sends them to result channel
func findOdds(numbers []int, result chan []int, wg *sync.WaitGroup) {
	defer wg.Done()
	var odds []int
	for _, num := range numbers {
		if num%2 != 0 {
			odds = append(odds, num)
		}
		time.Sleep(50 * time.Millisecond)
	}
	result <- odds
}

// Task 3.2: findSquares calculates squares and sends them to result channel
func findSquares(numbers []int, result chan []int, wg *sync.WaitGroup) {
	defer wg.Done()
	var squares []int
	for _, num := range numbers {
		squares = append(squares, num*num)
		time.Sleep(50 * time.Millisecond)
	}
	result <- squares
}

func numberProcessor() {
	fmt.Println("=== Number Processor ===")
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Printf("Numbers: %v\n", numbers)

	evenChan := make(chan []int)
	oddChan := make(chan []int)
	squareChan := make(chan []int)

	var wg sync.WaitGroup
	wg.Add(3)

	start := time.Now()

	go findEvens(numbers, evenChan, &wg)
	go findOdds(numbers, oddChan, &wg)
	go findSquares(numbers, squareChan, &wg)

	// Close channels once all goroutines finish
	go func() {
		wg.Wait()
		close(evenChan)
		close(oddChan)
		close(squareChan)
	}()

	evens := <-evenChan
	odds := <-oddChan
	squares := <-squareChan

	fmt.Printf("Evens: %v\n", evens)
	fmt.Printf("Odds: %v\n", odds)
	fmt.Printf("Squares: %v\n", squares)
	fmt.Printf("\nTime: %s (concurrent)\n", time.Since(start))
	fmt.Println("Sequential would take ~1500ms")
}
