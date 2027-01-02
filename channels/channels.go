package main

import (
	"fmt"
	"math/rand"
	"time"
)

func processNum(numChan chan int) {
	for num := range numChan {
		fmt.Println("processing num", num)
		time.Sleep(time.Second)
	}
}
func main() {

	numChan := make(chan int)

	go processNum(numChan)

	for {
		numChan <- rand.Intn(100)
	}
	// msgChan := make(chan string)

	// msgChan <- "ping" // data in or send data

	// msg := <-msgChan // data out or recive data

	// fmt.Println(msg)

}

// if go routine want to send data to each other we use channels
