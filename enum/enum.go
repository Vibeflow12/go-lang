package main

import "fmt"

type OrderStatus int

const (
	Reveived  OrderStatus = iota
	Confirmed OrderStatus = iota
	Prepared  OrderStatus = iota
	Delivered OrderStatus = iota
)

func changeOrderStatus(status OrderStatus) {
	fmt.Println("changing order status", status)
}

func main() {
	changeOrderStatus(Confirmed)
}

// enum is not native to go lang so we use ,const and type
