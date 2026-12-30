package main

import "fmt"

func main() {
	fmt.Println("hello world")
	i := 1
	for i < 10 {
		fmt.Println(i)
		i = i + 1
	}

	for i := range 10 {
		fmt.Println(i)
	}

}
