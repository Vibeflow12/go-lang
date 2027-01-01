package main

import (
	"fmt"
	"sync"
	"time"
)

// defer will execute thing inside defer at last
func task(id int, w *sync.WaitGroup) {
	defer w.Done()
	fmt.Println("doing task", id)
}
func main() {
	startTime := time.Now()

	var wg sync.WaitGroup

	for i := 0; i < 100000; i++ {
		wg.Add(1)
		go task(i, &wg)
	}
	wg.Wait()

	endTime := time.Now()
	total := endTime.Sub(startTime)

	fmt.Println(total)
}
