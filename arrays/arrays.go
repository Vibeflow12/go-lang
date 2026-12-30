package main

import "fmt"

func main() {
	var name [4]string
	name[0] = "mani"
	fmt.Println(name)

	var kaneki [4]int
	kaneki[0] = 4
	fmt.Println(kaneki)

	var coffe [4]bool
	coffe[0] = true
	fmt.Println(coffe)

	marks := [4]int{34, 56, 78, 43}
	fmt.Println(marks)
	fmt.Println(marks[1])

	for i := 0; i < len(marks); i++ {
		fmt.Println(marks[i])
	}

	// You can also have the compiler count the number of elements for you with ...
	arr1 := [...]int{10, 20, 30, 40, 50}
	fmt.Println(arr1)
	fmt.Println("length", len(arr1))

	for i, arr := range arr1 {
		fmt.Println(i, arr)
	}

	// 2d array
	arr2 := [2][2]int{
		{3, 4},
		{5, 6},
	}

	fmt.Println(arr2)
	// accessing 2d array
	fmt.Println(arr2[0][1])

	// print each row
	for _, num := range arr2 {
		fmt.Println(num)
	}

}
