package main

import "fmt"

func main() {
	age := 44

	if age >= 18 {
		fmt.Println("adult")
	} else if age >= 12 {
		fmt.Println("teenager")
	} else {
		fmt.Println("kid")
	}
	// go does not have ternary operator, u will have to use normal if else

}
