package main

import (
	"fmt"
	"time"
)

func main() {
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

	// multiple condition switch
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
