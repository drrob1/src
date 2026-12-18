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

	//  codex said to move the receiving loop into the main calling go routine.  When it didn't work, it then said to move these lines to here.
	//  Where I first had them, they blocked (as I first thought they would).  Until I had the Wait() and Done() calls in their own goroutine.
	//  Conclusion, the sending calls are in their own goroutines, the Wait() and Done() calls are in its own goroutine, and only the receiving loop is here in the main goroutine.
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

/*
  So I had a chat with codex, asking why the wg.Wait() call only worked when it was in its own goroutine.  It said:
There are actually two different concurrency problems that your current implementation solves.
The key to understanding both is that wg.Wait() waits for the senders to finish. It knows nothing about whether the receiver has finished processing the values.

1. Why your original implementation needed time.Sleep()
	In your previous Git revision (0689df25), you had the receiving loop in its own goroutine.
		go func() {
			for i := range chnl {
				intSlice = append(intSlice, i)
			}
		}()

And at the end of sleepSort() you had:
		wg.Wait()
		close(chnl)
		time.Sleep(500 * time.Millisecond)

		return intSlice

Consider what happens when the last worker executes:
	fmt.Println(sleepSort([]int{50, 40, 30, 20, 10}))

You could return intSlice before the last value was appended.

Moreover, accessing intSlice while another goroutine is modifying it without synchronization constitutes a data race.

Your time.Sleep() gave the receiving goroutine enough time to finish, but provided no guarantee that it would finish.

2. Why moving the receiving loop caused a deadlock
Suppose you moved the receiving loop into the calling goroutine while leaving everything else in place.
		wg.Wait()
		close(chnl)

		for i := range chnl {
			intSlice = append(intSlice, i)
		}
The critical detail is line 12 of your current file.
	chnl := make(chan int, 1)
Your channel has a buffer capacity of one.

Let's walk through your first example.
Assuming the workers wake in the expected order:
Time	Event						Channel contents	WaitGroup count
0 ms	All workers started			[]						3
10 ms	Sends 10 and calls Done()	[10]					2
20 ms	Attempts to send 20, blocks	[10]					2
30 ms	Attempts to send 30, blocks	[10]					2
Forever	Calling goroutine waits		[10]					2

 Neither remaining worker can reach wg.Done() because both are blocked here:

	chnl <- i  // Blocked because the channel is full
	wg.Done()  // Never reached

You now have a circular dependency.
        wg.Wait()
            │
            ▼
    Waiting for wg.Done()
            │
            ▼
    Waiting for sends to complete
            │
            ▼
    Waiting for channel space
            │
            ▼
    Waiting for receiving loop
            │
            ▼
    Waiting for wg.Wait() to return
            │
            └──────────► Deadlock
Likewise, putting the receiving loop before wg.Wait() in the same goroutine would deadlock because the loop would wait for the channel to close,
and execution could never reach close(chnl).

3. Why your current implementation works
	Your current code, lines 24–33, is:
		go func() {
			wg.Wait()
			close(chnl)
		}()

		for i := range chnl {
			intSlice = append(intSlice, i)
		}

You now have three independent responsibilities running concurrently.

  Goroutine 		| Responsibility |
 ---				|---|
  Worker goroutines | Sleep, send a value, call `Done()` |
  Closing goroutine | Wait for all workers, then close the channel |
  Calling goroutine | Receive values and append them to the slice |

The execution looks like this:
 Workers           Closing goroutine       Calling goroutine
                        │                        │
                    wg.Wait()              range chnl
                        │                        │
 send 10 ──────────────────────────────────► append 10
 Done()                 │                        │
                        │                        │
 send 20 ──────────────────────────────────► append 20
 Done()                 │                        │
                        │                        │
 send 30 ──────────────────────────────────► append 30
 Done()                 │                        │
                        ▼                        │
                  Wait returns                   │
                  close(chnl) ─────────────► range exits
                                                 │
                                                 ▼
                                          return intSlice

The important point is that wg.Wait() only blocks the goroutine that calls it. All the other goroutines remain free to execute.

Even if the channel closes before the last buffered value is received, Go allows the receiver to drain the remaining buffered values.

A for ... range loop over a channel terminates when both conditions are satisfied:
	- The channel has been closed.
	- All buffered values have been received.  (ie, the channel has been drained)

4. Why you don't need a spin loop
	You wrote this comment in your current code:

// Doesn't look like I need something like
// for len(intSlice) < len(values) {} which would just spin
// waiting for all numbers to be placed into intSlice.

You're correct.

Your receiving loop already provides the synchronization you need.

	for i := range chnl {
		intSlice = append(intSlice, i)
	}

	return intSlice

Because these statements execute in the same goroutine, every append must finish before return intSlice can execute.

There's no need for polling, sleeping, a mutex, or an additional completion channel.


5. An interesting experiment
If you changed just line 12 to:

	chnl := make(chan int, len(values))

Then this arrangement would also work:
		wg.Wait()
		close(chnl)

		for i := range chnl {
			intSlice = append(intSlice, i)
		}

Why? Because the channel would have enough capacity to hold every value. All workers could complete their sends without a receiver running.

Your current implementation, however, works with any of these channel configurations:
	chnl := make(chan int)              // Unbuffered
	chnl := make(chan int, 1)           // Your current implementation
	chnl := make(chan int, len(values)) // Fully buffered

I'd keep your current implementation. It's an idiomatic Go concurrency pattern.

The takeaway is that you have two distinct completion events.
- wg.Wait() guarantees that all workers have completed their sends.
- The termination of for i := range chnl guarantees that your calling goroutine has finished receiving and appending every value.
Your current design correctly accounts for both.

One separate caveat is that sleep sort itself cannot guarantee sorted output because Go's scheduler doesn't guarantee goroutines will resume in timer expiration order.
Your synchronization logic is sound regardless of that limitation.

I made no changes to your source file.
*/
