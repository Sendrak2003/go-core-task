package main

import (
	"fmt"
	"sync/atomic"
)

func FanIn(channels ...<-chan *any) (<-chan any, error) {
	if len(channels) == 0 {
		return nil, fmt.Errorf("Slice is empty")
	}

	resChannel := make(chan any)
	var remaining int32 = int32(len(channels))

	for _, ch := range channels {
		go func(c <-chan *any) {
			for v := range c {
				if v != nil {
					resChannel <- *v
				}
			}

			if atomic.AddInt32(&remaining, -1) == 0 {
				close(resChannel)
			}
		}(ch)
	}

	return resChannel, nil
}

func main() {
	fmt.Println("task 7")

	ch1 := make(chan *any)
	ch2 := make(chan *any)

	val1 := any("Hello")
	val2 := any(42)
	val3 := any(3.14)

	go func() {
		ch1 <- &val1
		ch1 <- &val2
		close(ch1)
	}()

	go func() {
		ch2 <- &val3
		close(ch2)
	}()

	merged, err := FanIn(ch1, ch2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	for val := range merged {
		fmt.Printf("Received: %v\n", val)
	}
}
