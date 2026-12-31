package main

import "fmt"

func main() {
	// someData := "hehe"
	// hmm := &someData
	// fmt.Println(hmm)

	// *hmm = "changed data"

	// fmt.Println(hmm)
	//
	// =========example-2==========
	// * use to create pointer
	// createing a pointer and referencing the memory &
	num := 23

	var ptr = &num //referencer &

	*ptr = *ptr + 2 // *ptr is the actual value i.e 23

	fmt.Println(*ptr)
}

// when ever we create variable or any data it is stored as reference and pass it on as a copy, this creates irregularity ,with pointers we get gaurenty that we are referencing actual data
