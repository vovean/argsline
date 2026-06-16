package main

import "fmt"

func main() {
	greet("hello",
		"world")

	fmt.Println(add(
		1, 2,
		3,
	))
}

func greet(a string,
	b string) {
	fmt.Println(a, b)
}

func add(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}
