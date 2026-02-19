package main

import (
	"fmt"
	"math/rand"
	"time"
)

func GeneratorRandomNumber(count, max int) (<-chan int, error) {
	if count <= 0 || max <= 0 {
		return nil, fmt.Errorf("invalid arguments: count and max must be > 0")
	}

	ch := make(chan int)

	rand.Seed(time.Now().UnixNano())

	go func() {
		defer close(ch)
		for i := 0; i < count; i++ {
			ch <- rand.Intn(max)
		}
	}()

	return ch, nil
}

func main() {
	fmt.Println("task 6")

	ch, err := GeneratorRandomNumber(5, 10)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	for v := range ch {
		fmt.Println(v)
	}
}
