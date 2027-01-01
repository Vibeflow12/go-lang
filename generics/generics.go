package main

import "fmt"

// we can use any(easy for dev) or specify what perticular type we want or comparable
// func printSlice[T int | string](items []T) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }
//
func printSlice[T comparable](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

// we can use on struct also
// LIFO
// type stack[T any] struct {
// 	element []T
// }

func main() {
	// nums := []int{1, 2, 3}
	words := []string{"amd", "intel"}
	printSlice(words)

	// myStack := stack[string]{
	// 	// element: []int{1, 2, 3},
	// 	element: []string{"golang"},
	// }
	// fmt.Println(myStack)
}
