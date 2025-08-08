package main

import "fmt"

func main() {
	var age = 18

	if age >= 18 {
		fmt.Println("Person is an adult")
	} else if age >= 12 {
		fmt.Println("Person is an Teneager")
	} else {
		fmt.Println("Person is an Kid")
	}
}
