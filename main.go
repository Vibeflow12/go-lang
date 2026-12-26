package main

import (
	"fmt"
	"time"
)

func main() {
	// ========for-loop=============
	// fmt.Println("hello world")
	// i := 1
	// for i < 10 {
	// 	fmt.Println(i)
	// 	i = i + 1
	// }
	//
	// for i := range 10 {
	// 	fmt.Println(i)
	// }
	//
	// ========if-else=============
	// age := 44

	// if age >= 18 {
	// 	fmt.Println("adult")
	// } else if age >= 12 {
	// 	fmt.Println("teenager")
	// } else {
	// 	fmt.Println("kid")
	// }
	// go does not have ternary operator, u will have to use normal if else
	//
	//========switch-statement=============
	// simple switch
	i := 4

	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	case 4:
		fmt.Println("four")
	default:
		fmt.Println("other")
	}
	// default is optional, and we don't have to write break in switch statement it handels behind the scene
	//
	// multiple condition swithc

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("it's weekend")
	default:
		fmt.Println("it's workday")
	}

	// type switch (type checking in go)
	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println(("its a integer"))
		case string:
			fmt.Println("its a string")
		default:
			fmt.Println("other", t)
		}
	}

	whoAmI(1.00)
}
