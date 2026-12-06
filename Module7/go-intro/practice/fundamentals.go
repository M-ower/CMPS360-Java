package main

import "fmt"

func main() {
	// Variables and data types
	studentName := "Ghaith"
	age := 25
	grade := 92.5

	// Constant
	const passingGrade = 60

	fmt.Println("Student Information")
	fmt.Println("Name:", studentName)
	fmt.Println("Age:", age)
	fmt.Println("Grade:", grade)
	fmt.Println("Passing Grade:", passingGrade)

	// If/else statement
	if grade >= passingGrade {
		fmt.Println("Result: Passing")
	} else {
		fmt.Println("Result: Not Passing")
	}

	// For loop
	fmt.Println("\nCounting from 1 to 5:")
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
}
