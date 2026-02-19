package main

import (
	"fmt"
)

func difference(slice1, slice2 *[]string) ([]string, error) {
	if slice1 == nil || len(*slice1) == 0 {
		return nil, fmt.Errorf("first slice is nil or empty")
	}
	if slice2 == nil || len(*slice2) == 0 {
		return nil, fmt.Errorf("second slice is nil or empty")
	}

	m := make(map[string]struct{}, len(*slice2))
	for _, v := range *slice2 {
		m[v] = struct{}{}
	}

	resSlice := make([]string, 0, len(*slice1))
	for _, v := range *slice1 {
		if _, ok := m[v]; !ok {
			resSlice = append(resSlice, v)
		}
	}

	return resSlice, nil
}

func main() {
	fmt.Println("task 4")

	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	result, err := difference(&slice1, &slice2)
	fmt.Printf("Result => %v err=%v\n", result, err)
}
