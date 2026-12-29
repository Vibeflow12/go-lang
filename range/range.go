package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5}

	for i, num := range nums {
		fmt.Println(i, num)
	}

	m := map[string]string{"name": "john"}

	for k, v := range m {

		fmt.Println(k, v)
	}

	// unicode code point rune
	// i is staring byte of rune
	for i, c := range "golang" {
		fmt.Println(i, c)
		fmt.Println(i, string(c))
	}

}
