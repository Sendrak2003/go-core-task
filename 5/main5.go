package main

import (
	"fmt"
)

func intersection(a, b *[]int) (bool, []int, error) {
	if a == nil || len(*a) == 0 {
		return false, nil, fmt.Errorf("first slice is nil or empty")
	}
	if b == nil || len(*b) == 0 {
		return false, nil, fmt.Errorf("second slice is nil or empty")
	}

	setA := make(map[int]struct{}, len(*a))
	for _, v := range *a {
		setA[v] = struct{}{}
	}

	res := make([]int, 0)
	for _, v := range *b {
		if _, ok := setA[v]; ok {
			res = append(res, v)
		}
	}

	return len(res) > 0, res, nil
}

func main() {
	fmt.Println("task 5")

	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	has, res, err := intersection(&a, &b)
	fmt.Printf("Has %v Intersection: %v err=%v\n", has, res, err)
}
