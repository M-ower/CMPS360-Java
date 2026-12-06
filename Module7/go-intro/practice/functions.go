package main

import (
	"fmt"
	"strconv"
	"strings"
)

func calculateAverage(grades []float64) float64 {
	var total float64

	for _, grade := range grades {
		total += grade
	}

	return total / float64(len(grades))
}

func main() {
	grades := []float64{85, 92, 78, 96, 89}

	average := calculateAverage(grades)

	fmt.Printf("Average Grade: %.2f\n", average)

	// Read and validate user input
	var input string

	fmt.Print("Enter a number: ")
	fmt.Scanln(&input)

	number, err := strconv.Atoi(strings.TrimSpace(input))

	if err != nil {
		fmt.Println("Invalid input. Please enter a whole number.")
	} else {
		fmt.Println("You entered:", number)
	}
}
