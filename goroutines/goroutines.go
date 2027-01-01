package main

import (
	"fmt"
	"time"
)

func task(id int) {
	fmt.Println("doing task", id)
}
func main() {
	startTime := time.Now()
	for i := 0; i < 100000; i++ {
		go task(i)
	}
	endTime := time.Now()
	total := endTime.Sub(startTime)
	fmt.Println(total)
}
