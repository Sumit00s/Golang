package main

import (
	"fmt"
	"time"
)

func main() {

	// i := 3

	// switch i {
	// case 1:
	// 	fmt.Println("ONE")
	// case 2:
	// 	fmt.Println("TWO")
	// case 3:
	// 	fmt.Println("THREE")
	// default:
	// 	fmt.Println("INVALID")
	// }

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("Its Weekend")
	default:
		fmt.Println("Its WeekDay")
	}

}
