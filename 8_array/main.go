package main

import "fmt"

func main() {
	var nums [4]int

	// array length
	fmt.Println(len(nums))

	nums[0] = 1

	// INdex base access
	fmt.Println(nums[0])

	//Access all array
	fmt.Println(nums)

	arr := [3]int{1, 2, 3}
	fmt.Println(arr)

	// Multidimentional array
	mul := [2][2]int{{1, 2}, {3, 4}}
	fmt.Println(mul)
}
