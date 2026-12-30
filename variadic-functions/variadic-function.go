package main

import "fmt"

func sums(nums ...int) int {
	sum := 0

	for _, num := range nums {
		sum += num
	}
	return sum
}

// func names(name string, words ...string) {
// 	for _, name := range words {
// 		fmt.Println(name, words)
// 	}
// }
func names(name string, words ...string) {
	fmt.Println(name)

	for _, word := range words {
		fmt.Println(name, word)
	}
}

func greet(greeting string, names ...string) {
	for _, name := range names {
		fmt.Println(greeting, name)
	}
}
func main() {
	// fmt.Println(sums(1, 2, 3, 4, 5))
	// fmt.Println(sums(1, 2, 3))

	// names("tokyo", "ghol")
	// names("tokyo")

	names("Tokyo", "Delhi", "London", "Paris")
	names("Tokyo", "Delhi", "London")

	greet("Hello", "Mike", "Liam")
	greet("Welcome", "Himanshu")
}

// A variadic function in Go accepts a variable number of arguments of a specified type using the ... syntax. It is useful when the number of inputs is unknown beforehand.

// Accepts zero or more arguments for the variadic parameter.
// Treats the variadic parameter as a slice inside the function.
