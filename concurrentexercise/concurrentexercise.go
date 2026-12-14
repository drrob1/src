package main

import (
	"fmt"
	"sync"
	"time"
)

//var doneCh chan bool

func sleepSort(values []int) []int {
	chnl := make(chan int, 1)
	intSlice := make([]int, 0, len(values))
	wg := new(sync.WaitGroup)

	wg.Add(len(values))
	for _, i := range values {
		go func() {
			time.Sleep(time.Duration(i) * time.Millisecond)
			chnl <- i
			wg.Done()
		}()
	}
	go func() { // codex said to move these calls into a separate go routine
		wg.Wait()
		close(chnl)
	}()

	//go func() {}()  codex said to move the receiving loop into the calling go routine.  When it didn't work, it then said to move these lines to here.
	//                Where I first had them, they blocked (as I first thought they would.
	for i := range chnl {
		intSlice = append(intSlice, i)
	}

	// Doesn't look like I need something like
	// for len(intSlice) < len(values) {} which would just spin waiting for all numbers to be placed into intSlice.  Having the separate goroutine call wait and close is working.

	return intSlice
}

func main() {
	fmt.Println(sleepSort([]int{30, 20, 10}))
	fmt.Println(sleepSort([]int{40, 30, 20, 10}))
	fmt.Println(sleepSort([]int{50, 40, 30, 20, 10}))
	fmt.Println(sleepSort([]int{60, 50, 40, 30, 20, 10}))
}
