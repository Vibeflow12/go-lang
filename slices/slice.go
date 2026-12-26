package main

import (
	"fmt"
	"slices"
)

func main() {

	// ============slices==============
	// var smt []int
	// fmt.Println(smt == nil)
	// fmt.Println(len(smt))
	//
	// second value is how much initial size should be and third param is total capcity if u know in advance
	// var nums = make([]int, 2, 5)

	// fmt.Println(cap(nums))
	// fmt.Println(nums)

	// nums = append(nums, 1, 2, 3, 4, 5)
	// nums[0] = 99
	// fmt.Println(nums)
	// fmt.Println(cap(nums))

	// nums := []int{}
	// nums = append(nums, 1)
	// fmt.Println(nums)
	// fmt.Println(cap(nums))
	// fmt.Println(len(nums))
	//
	// copying a slice
	// var a = make([]int, 0, 5)
	// a = append(a, 2)
	// var a2 = make([]int, len(a))
	// //dist,src
	// copy(a2, a)

	// fmt.Println(a, a2)
	//
	// slice operator
	// var demo = []int{1, 2, 3}
	// fmt.Println(demo[0:2])
	// fmt.Println(demo[:1])
	// fmt.Println(demo[0:])
	// fmt.Println(demo[:])
	//
	// slice package
	var b = []int{2, 3}
	var b2 = []int{2, 3}

	fmt.Println(slices.Equal(b, b2))

	// 2d slice
	var sl = [][]int{{2, 3, 4}, {2, 3, 4}}
	fmt.Println(sl)
}
