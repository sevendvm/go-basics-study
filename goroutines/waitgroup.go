package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := &sync.WaitGroup{}

	wg.Go(func() {

		fmt.Println("func 1 call")

	})

	wg.Go(func() {
		fmt.Println("wg func 2 call")
	})

	wg.Wait()
}
