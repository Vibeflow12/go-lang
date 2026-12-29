package main

// func add(a int, b int) int {
// 	return (a + b)
// }

// if both the param are of smae type we can do
// func add(a, b int) int {
// 	return (a + b)
// }

// return multiple parms,return type should be same as return parma type string->gplang, int -> 10
// func lang() (string, int) {
// 	return "golang", 10
// }

// passing a func as prams
// func faa(fn func(a int) int) {
// 	fn(4)
// }

// returning a function as retun value
func faa() func(a int) int {
	return func(a int) int {
		return 4
	}
}

func main() {

	// a := add(3, 5)
	// fmt.Println(a)
	// fmt.Println(lang())
	// f1, f2 := lang()
	// fmt.Println(f1, f2)

	// functions are first class citizens in golang
	// 1. they can be assign to a variavle
	// 2. they can be passed to other functions as argument
	// 3. we can return a function from other function

	// passing a func as prams
	// fn := func(a int) int {
	// 	return 2
	// }

	// faa(fn)

	// return fn
	fn := faa()
	fn(3)
}
