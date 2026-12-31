package main

import (
	"fmt"
	"time"
)

type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nano-second precision
}

func (o *order) changeStaus(status string) { //() after func is called reviver type, *(pointer) when we want to modify the value
	o.status = status
}

func (o order) getAmount() float32 { // we dont use *(pointer) when we are reading or returning a value
	return o.amount
}

func main() {
	myOrder := order{
		id:     "1",
		amount: 300.00,
		status: "placed",
	}

	myOrder.changeStaus("confirmed")

	fmt.Println(myOrder)
	fmt.Println(myOrder.getAmount())

	// myOrder.createdAt = time.Now()
	// fmt.Println(myOrder)

	// myOrder2 := order{
	// 	id:        "2",
	// 	amount:    400.00,
	// 	status:    "cooking",
	// 	createdAt: time.Now(),
	// }

	// fmt.Println(myOrder2)

}

// structs are like blueprint(like class in python), we can create any number of obj using struct ,also provides isolation
