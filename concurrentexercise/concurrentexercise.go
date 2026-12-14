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

	go func() {
		for i := range chnl {
			intSlice = append(intSlice, i)
		}
	}()

	wg.Add(len(values))
	for _, i := range values {
		go func() {
			time.Sleep(time.Duration(i) * time.Millisecond)
			chnl <- i
			wg.Done()
		}()
	}
	wg.Wait()
	close(chnl)
	time.Sleep(500 * time.Millisecond) // just testing to see if my problem was timing.  It is.

	return intSlice
}

func main() {
	//doneCh = make(chan bool)
	fmt.Println(sleepSort([]int{30, 20, 10}))
	//<-doneCh
	time.Sleep(1 * time.Second) // just testing to see if my problem was timing.  It is.
}
