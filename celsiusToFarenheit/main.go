package main

import (
	"fmt"
)

func main() {
	var quantity int
	var conversion_logs []float64
	var celsius_logs []float64

	fmt.Println("insert the amount of values to enter (temperature C°): ")
	fmt.Scanf("%d", &quantity)

	for i := 0; i < quantity; i++ {
		var val float64
		fmt.Printf("temperature[%d] C°: ", i)
		fmt.Scanf("%f", &val)
		celsius_logs = append(celsius_logs, val)
		conversion_logs = append(conversion_logs, (val*9/5)+32)
	}

	fmt.Println("CONVERSION TABLE: ")
	for i := 0; i < len(conversion_logs); i++ {
		fmt.Printf("C° %.2f ==> F° %.2f \n", celsius_logs[i], conversion_logs[i])
	}
}
