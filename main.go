package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Go Concurrency Lab ===")
		fmt.Println("1. Task 1.1 - Three Counters")
		fmt.Println("2. Task 1.2 - Website Fetcher")
		fmt.Println("3. Task 2.1 - Calculator with Channels")
		fmt.Println("4. Task 2.2 - Message Queue")
		fmt.Println("5. Task 3.1 - File Downloader")
		fmt.Println("6. Task 3.2 - Number Processor")
		fmt.Println("7. Task 4.1 - Search Race")
		fmt.Println("8. Task 5.1 - Library Simulation")
		fmt.Println("0. Exit")
		fmt.Print("Choose: ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			threeCounters()
		case "2":
			websiteFetcher()
		case "3":
			concurrentCalculator()
		case "4":
			messageQueue()
		case "5":
			fileDownloader()
		case "6":
			numberProcessor()
		case "7":
			searchRace()
		case "8":
			librarySimulation()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
