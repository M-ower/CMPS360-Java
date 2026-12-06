package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// calculateAverage returns the average of all grades.
func calculateAverage(grades []float64) float64 {
	var total float64

	for _, grade := range grades {
		total += grade
	}

	return total / float64(len(grades))
}

// findHighest returns the highest grade.
func findHighest(grades []float64) float64 {
	highest := grades[0]

	for _, grade := range grades {
		if grade > highest {
			highest = grade
		}
	}

	return highest
}

// findLowest returns the lowest grade.
func findLowest(grades []float64) float64 {
	lowest := grades[0]

	for _, grade := range grades {
		if grade < lowest {
			lowest = grade
		}
	}

	return lowest
}

// getLetterGrade returns a letter grade based on the average.
func getLetterGrade(average float64) string {
	if average >= 90 {
		return "A"
	} else if average >= 80 {
		return "B"
	} else if average >= 70 {
		return "C"
	} else if average >= 60 {
		return "D"
	}

	return "F"
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	grades := []float64{}

	fmt.Println("Student Grade Analyzer")
	fmt.Println("Enter five grades (0-100):")

	// Collect five valid grades.
	for len(grades) < 5 {
		fmt.Printf("Enter grade %d: ", len(grades)+1)

		if !scanner.Scan() {
			fmt.Println("\nInput ended before five valid grades were entered.")
			return
		}

		input := strings.TrimSpace(scanner.Text())

		grade, err := strconv.ParseFloat(input, 64)

		if err != nil || grade < 0 || grade > 100 {
			fmt.Println("Invalid grade. Enter a number between 0 and 100.")
			continue
		}

		grades = append(grades, grade)
	}

	// Calculate the grade summary.
	average := calculateAverage(grades)
	highest := findHighest(grades)
	lowest := findLowest(grades)
	letterGrade := getLetterGrade(average)

	// Display the final report.
	fmt.Println("\nStudent Grade Report")
	fmt.Printf("Average: %.2f\n", average)
	fmt.Printf("Highest: %.2f\n", highest)
	fmt.Printf("Lowest: %.2f\n", lowest)
	fmt.Printf("Letter Grade: %s\n", letterGrade)
}
