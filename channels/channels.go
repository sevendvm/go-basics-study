package main

import (
	"fmt"
)

func main() {
	fmt.Println("1. Goroutines")
	goroutineExample()

	// fmt.Println("2. Buffered channels")
	// bufferedChannelExample() // 2

	// fmt.Println("3. Select example")
	// selectExample() // 3
}

func bufferedChannelExample() {
	ch2 := make(chan int)
	ch2 <- 1
	// ch2 <- 2
	// ch2 <- 36
	fmt.Println(<-ch2) // 1
	fmt.Println(<-ch2)
}

func selectExample() {
	ch3 := make(chan string)
	ch4 := make(chan string)
	go func() {
		ch3 <- "Message from ch3"
	}()
	go func() {
		ch4 <- "Message from ch4"
	}()
	select {
	case msg1 := <-ch3:
		fmt.Println(msg1)
	case msg2 := <-ch4:
		fmt.Println(msg2)
	}
}

func goroutineExample() {
	ch1 := make(chan string, 3)
	msg := <-ch1
	// go func() {
	ch1 <- "Hello from goroutine"
	// }()

	// msg := <-ch1
	fmt.Println(msg)
}
