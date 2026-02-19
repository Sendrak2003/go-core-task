package main

import (
	"fmt"
	"math/rand"
	"time"
)

func sliceExample(originalSlice *[]int) ([]int, error) {
	if originalSlice == nil {
		return nil, fmt.Errorf("original slice pointer is nil")
	}
	if len(*originalSlice) == 0 {
		return nil, fmt.Errorf("original slice is empty")
	}

	resSlice := make([]int, 0)
	for _, v := range *originalSlice {
		if v%2 == 0 {
			resSlice = append(resSlice, v)
		}
	}
	return resSlice, nil
}

func addElements(originalSlice *[]int, num int) ([]int, error) {
	if originalSlice == nil {
		return nil, fmt.Errorf("slice pointer is nil")
	}
	return append(*originalSlice, num), nil
}

func copySlice(originalSlice *[]int) ([]int, error) {
	if originalSlice == nil {
		return nil, fmt.Errorf("original slice pointer is nil")
	}
	if len(*originalSlice) == 0 {
		return nil, fmt.Errorf("original slice is empty")
	}

	clone := make([]int, len(*originalSlice))
	copy(clone, *originalSlice)
	return clone, nil
}

func removeElement(originalSlice *[]int, index int) ([]int, error) {
	if originalSlice == nil {
		return nil, fmt.Errorf("original slice pointer is nil")
	}
	if len(*originalSlice) == 0 {
		return nil, fmt.Errorf("original slice is empty")
	}
	if index < 0 || index >= len(*originalSlice) {
		return nil, fmt.Errorf("index out of range")
	}

	resSlice := make([]int, 0, len(*originalSlice)-1)
	for i, v := range *originalSlice {
		if i != index {
			resSlice = append(resSlice, v)
		}
	}
	//или
	//resSlice = append(resSlice, (*originalSlice)[:index]...)
	//resSlice = append(resSlice, (*originalSlice)[index+1:]...)
	return resSlice, nil
}

func main() {
	fmt.Println("task 2")
	rand.Seed(time.Now().UnixNano())
	originalSlice := make([]int, 10)
	for i := range originalSlice {
		originalSlice[i] = rand.Intn(10)
	}
	fmt.Println("Original slice:", originalSlice)

	evenSlice, err := sliceExample(&originalSlice)
	if err != nil {
		fmt.Printf("sliceExample error: %v\n", err)
		return
	}
	fmt.Println("Sub task 1: Result slice:\r\n", evenSlice)

	addedSlice, err := addElements(&originalSlice, 222)
	if err != nil {
		fmt.Printf("addElements error: %v\n", err)
		return
	}
	fmt.Println("Sub Task 2:", addedSlice)

	copiedSlice, err := copySlice(&originalSlice)
	if err != nil {
		fmt.Printf("copySlice error: %v\n", err)
		return
	}
	fmt.Println("Sub Task 3: copy Slice:", copiedSlice)

	removedSlice, err := removeElement(&originalSlice, 0)
	if err != nil {
		fmt.Printf("removeElement error: %v\n", err)
		return
	}
	fmt.Println("Sub Task 4: remove by index 0:", removedSlice)
}
