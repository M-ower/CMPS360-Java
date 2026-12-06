package main

import "fmt"

func main() {
	// Array: fixed size of three subjects
	subjects := [3]string{"Math", "Science", "Programming"}

	fmt.Println("Subjects:")
	for _, subject := range subjects {
		fmt.Println(subject)
	}

	// Slice: five student grades
	grades := []float64{85, 92, 78, 96, 89}

	var total float64

	for _, grade := range grades {
		total += grade
	}

	average := total / float64(len(grades))

	fmt.Println("\nStudent Grades:", grades)
	fmt.Println("Total:", total)
	fmt.Printf("Average: %.2f\n", average)

	// Map: student names and grades
	studentGrades := map[string]float64{
		"Alex":  85,
		"Sarah": 92,
		"John":  78,
	}

	fmt.Println("\nStudent Grade Map:")
	for name, grade := range studentGrades {
		fmt.Printf("%s: %.2f\n", name, grade)
	}
}
