package main

import (
	"fmt"
)

// struct embedding(part of oops)
type customer struct {
	name string
	age  int
}

// struct embedding(part of oops)
type details struct {
	id       string
	isMember bool
	customer
}

// type order struct {
// 	id        string
// 	amount    float32
// 	status    string
// 	createdAt time.Time // nano-second precision
// }

// // oops
// func newOrder(id string, amount float32, status string) *order {
// 	myOrder := order{
// 		id:     id,
// 		amount: amount,
// 		status: status,
// 	}

// 	return &myOrder
// }

// receiver type
// func (o *order) changeStaus(status string) { //() after func is called reviver type, *(pointer) when we want to modify the value
// 	o.status = status
// }

// func (o order) getAmount() float32 { // we dont use *(pointer) when we are reading or returning a valu
// 	return o.amount
// }

func main() {
	// oops
	// myOrder := newOrder("1", 30.50, "recived ")
	// fmt.Println(myOrder)
	// fmt.Println(myOrder.amount)

	// myOrder := order{
	// 	id:     "1",
	// 	amount: 300.00,
	// 	status: "placed",
	// }

	// myOrder.changeStaus("confirmed")

	// fmt.Println(myOrder)
	// fmt.Println(myOrder.getAmount())

	// myOrder.createdAt = time.Now()
	// fmt.Println(myOrder)

	// myOrder2 := order{
	// 	id:        "2",
	// 	amount:    400.00,
	// 	status:    "cooking",
	// 	createdAt: time.Now(),
	// }

	// fmt.Println(myOrder2)

	// ==============================================

	//if we want to use struct only ince we can directly use it by not mentioning its name
	// lang := struct {
	// 	name   string
	// 	isGood bool
	// }{"golang", true}

	// fmt.Println(lang)

	// ============================================
	// struct embedding(part of oops)
	// composition
	// inheritance
	newCustomer := customer{
		name: "jhon",
		age:  34,
	}
	newComapany := details{
		id:       "1",
		isMember: true,
		customer: newCustomer,
	}

	fmt.Println(newComapany.customer)

}

// structs are like blueprint(like class in python), we can create any number of obj using struct ,also provides isolation (myOrder2 example)
