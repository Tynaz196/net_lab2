package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Student struct {
	ID         int
	StudyHours int
}

// Task 5.1: student simulates a student entering, studying, and leaving the library
func student(id int, studyHours int, library chan bool, wg *sync.WaitGroup) {
	defer wg.Done()

	// Enter library (blocks if full)
	library <- true
	fmt.Printf("Student %d entered library, will study for %d hours\n", id, studyHours)

	// Simulate studying
	time.Sleep(time.Duration(studyHours) * time.Second)

	// Leave library (free up a seat)
	<-library
	fmt.Printf("Student %d left library after %d hours\n", id, studyHours)
}

func librarySimulation() {
	fmt.Println("=== Library Simulation ===")
	fmt.Println("Library capacity: 30 students")
	fmt.Println("Total students today: 100")
	fmt.Println("Simulation: 1 second = 1 hour\n")

	library := make(chan bool, 30)
	var wg sync.WaitGroup

	start := time.Now()

	// Generate 100 students with random study hours (1-4)
	students := make([]Student, 100)
	for i := 0; i < 100; i++ {
		students[i] = Student{
			ID:         i + 1,
			StudyHours: rand.Intn(4) + 1,
		}
	}

	// Start all students as goroutines
	for _, s := range students {
		wg.Add(1)
		go student(s.ID, s.StudyHours, library, &wg)
	}

	wg.Wait()

	totalHours := time.Since(start)

	fmt.Println("\n=== Simulation Complete ===")
	fmt.Printf("Total students served: 100\n")
	fmt.Printf("Library was open for: %.0f hours\n", totalHours.Seconds())
	fmt.Printf("Peak occupancy: 30 students\n")
}
