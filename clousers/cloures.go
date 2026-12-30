package main

import "fmt"

func newCounter() func() int {
	GFG := 0
	return func() int {
		GFG += 1
		return GFG
	}
}

func main() {
	counter := newCounter()

	fmt.Println(counter())
	fmt.Println(counter())
}
