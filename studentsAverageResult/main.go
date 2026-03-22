package main

import (
	"fmt"
)

type Student struct {
	Name, Status string
	Average      float64
}

func main() {
	var counter int
	students := []Student{}

	fmt.Println("Insert the quantity of students to sign in: ")
	fmt.Scanf("%d", &counter)
	fmt.Println()

	for i := 1; i <= counter; i++ {
		var name string
		var p1, p2, p3 float64
		var current_student = new(Student)

		fmt.Printf("insert the %d student name: ", i)
		fmt.Scanf("%s", &name)

		fmt.Println("insert the 3 scores for the student tests: (p1 p2 p3): ")
		fmt.Scanf("%f %f %f", &p1, &p2, &p3)
		current_student.Name = name
		current_student.Average = averageResult(p1, p2, p3)
		if current_student.Average > 6.0 {
			current_student.Status = "Approved"
		} else {
			current_student.Status = "Failed"
		}
		students = append(students, *current_student)
	}

	for i := 0; i < len(students); i++ {
		fmt.Printf("student: %s || average: %.2f || status: %s\n", students[i].Name, students[i].Average, students[i].Status)
	}
}
