package main

import (
	"fmt"
	"maps"
)

func main() {
	// creating a map
	// m := make(map[string]string)

	// // setting a element
	// m["name"] = "map"
	// m["video"] = "backend"

	// get an element
	// fmt.Println(m["name"], m["video"])

	//if key does not exist in the map then it will return zero
	// string -> empty string
	// int -> 0
	// boolean -> false
	// fmt.Println(m["phone"])

	k := make(map[string]int)
	k["phone_price"] = 3000
	k["phone_price2"] = 4000

	// fmt.Println(k["phone_price"])
	// fmt.Println(k["phone"])

	//deleting element from map
	delete(k, "phone_price2")

	// clear the map
	// clear(k)

	// fmt.Println(k)

	// m := map[string]int{"price": 40, "phone": 56}
	// fmt.Println(m)

	// to check whether an element is present or not
	// _, ok := m["price"]

	// if ok {
	// 	fmt.Println("all ok")
	// } else {
	// 	fmt.Println("not ok")
	// }

	m1 := map[string]int{"price": 40, "phone": 56}
	m2 := map[string]int{"price": 40, "phone": 56}

	// to check if two maps are same or not, we cant fdo m1 == m2 bcz they are objects we cant compair directly
	fmt.Println(maps.Equal(m1, m2))

}
