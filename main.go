package main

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
	// i := 4

	// switch i {
	// case 1:
	// 	fmt.Println("one")
	// case 2:
	// 	fmt.Println("two")
	// case 3:
	// 	fmt.Println("three")
	// case 4:
	// 	fmt.Println("four")
	// default:
	// 	fmt.Println("other")
	// }
	// // default is optional, and we don't have to write break in switch statement it handels behind the scene
	// //
	// // multiple condition swithc

	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("it's weekend")
	// default:
	// 	fmt.Println("it's workday")
	// }

	// // type switch (type checking in go)
	// whoAmI := func(i interface{}) {
	// 	switch t := i.(type) {
	// 	case int:
	// 		fmt.Println(("its a integer"))
	// 	case string:
	// 		fmt.Println("its a string")
	// 	default:
	// 		fmt.Println("other", t)
	// 	}
	// }

	// whoAmI(1.00)
	//
	// ===========arrays============
	// var name [4]string
	// name[0] = "mani"
	// fmt.Println(name)

	// var kaneki [4]int
	// kaneki[0] = 4
	// fmt.Println(kaneki)

	// var coffe [4]bool
	// coffe[0] = true
	// fmt.Println(coffe)

	// marks := [4]int{34, 56, 78, 43}
	// fmt.Println(marks)
	// fmt.Println(marks[1])

	// for i := 0; i < len(marks); i++ {
	// 	fmt.Println(marks[i])
	// }

	// //You can also have the compiler count the number of elements for you with ...
	// arr1 := [...]int{10, 20, 30, 40, 50}
	// fmt.Println(arr1)
	// fmt.Println("length", len(arr1))

	// for i, arr := range arr1 {
	// 	fmt.Println(i, arr)
	// }

	// // 2d array
	// arr2 := [2][2]int{
	// 	{3, 4},
	// 	{5, 6},
	// }

	// fmt.Println(arr2)
	// fmt.Println(arr2[0][1]) //accessing 2d array

	// //print each row
	// for _, num := range arr2 {
	// 	fmt.Println(num)
	// }
	//

}
