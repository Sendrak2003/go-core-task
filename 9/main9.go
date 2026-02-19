package main

import (
	"fmt"
	"math/rand"
	"time"
)

func GenerateUint8(count int) (<-chan uint8, error) {
	if count <= 0 {
		return nil, fmt.Errorf("count must be > 0")
	}

	out := make(chan uint8)
	rand.Seed(time.Now().UnixNano())

	go func() {
		defer close(out)
		for i := 0; i < count; i++ {
			out <- uint8(rand.Intn(256))
		}
	}()

	return out, nil
}

func CubePipeline(in <-chan uint8) (<-chan float64, error) {
	if in == nil {
		return nil, fmt.Errorf("input channel is nil")
	}

	out := make(chan float64)
	go func() {
		defer close(out)
		for v := range in {
			f := float64(v)
			out <- f * f * f
		}
	}()

	return out, nil
}

func main() {
	fmt.Println("task 9")

	in, err := GenerateUint8(10)
	if err != nil {
		fmt.Println("generate error:", err)
		return
	}

	out, err := CubePipeline(in)
	if err != nil {
		fmt.Println("pipeline error:", err)
		return
	}

	for v := range out {
		fmt.Println(v)
	}
}
