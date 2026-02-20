package main

import "fmt"

// MaxHeap структура, представляющая максимальную кучу
type MaxHeap struct {
	array []int
}

// Insert добавляет элемент в кучу
func (h *MaxHeap) Insert(key int) {
	h.array = append(h.array, key)
	h.maxHeapifyUp(len(h.array) - 1)
}

// ExtractMax извлекает и возвращает максимальный элемент из кучи
func (h *MaxHeap) ExtractMax() (int, bool) {
	if len(h.array) == 0 {
		return 0, false
	}

	max := h.array[0]
	lastIndex := len(h.array) - 1
	h.array[0] = h.array[lastIndex]
	h.array = h.array[:lastIndex]

	if len(h.array) > 0 {
		h.maxHeapifyDown(0)
	}

	return max, true
}

// Peek возвращает максимальный элемент без его удаления
func (h *MaxHeap) Peek() (int, bool) {
	if len(h.array) == 0 {
		return 0, false
	}
	return h.array[0], true
}

// Remove удаляет первое вхождение значения key из кучи
func (h *MaxHeap) Remove(key int) bool {
	index := -1
	for i, v := range h.array {
		if v == key {
			index = i
			break
		}
	}
	if index == -1 {
		return false
	}

	lastIndex := len(h.array) - 1
	h.array[index] = h.array[lastIndex]
	h.array = h.array[:lastIndex]

	if index < len(h.array) {
		if index > 0 && h.array[index] > h.array[parent(index)] {
			h.maxHeapifyUp(index)
		} else {
			h.maxHeapifyDown(index)
		}
	}

	return true
}

// UpdatePriority изменяет значение по индексу и восстанавливает свойства кучи
func (h *MaxHeap) UpdatePriority(index int, newValue int) bool {
	if index < 0 || index >= len(h.array) {
		return false
	}

	oldValue := h.array[index]
	h.array[index] = newValue

	if newValue > oldValue {
		h.maxHeapifyUp(index)
	} else if newValue < oldValue {
		h.maxHeapifyDown(index)
	}

	return true
}

// maxHeapifyUp восстанавливает свойства максимальной кучи после вставки/повышения приоритета
func (h *MaxHeap) maxHeapifyUp(index int) {
	for index > 0 && h.array[index] > h.array[parent(index)] {
		h.swap(index, parent(index))
		index = parent(index)
	}
}

// maxHeapifyDown восстанавливает свойства максимальной кучи после извлечения/понижения приоритета
func (h *MaxHeap) maxHeapifyDown(index int) {
	for {
		lastIndex := len(h.array) - 1
		l, r, largest := left(index), right(index), index

		if l <= lastIndex && h.array[l] > h.array[largest] {
			largest = l
		}
		if r <= lastIndex && h.array[r] > h.array[largest] {
			largest = r
		}

		if largest == index {
			break
		}

		h.swap(index, largest)
		index = largest
	}
}

func parent(i int) int { return (i - 1) / 2 }
func left(i int) int   { return 2*i + 1 }
func right(i int) int  { return 2*i + 2 }

func (h *MaxHeap) swap(i1, i2 int) {
	h.array[i1], h.array[i2] = h.array[i2], h.array[i1]
}

func printExtractAll(h *MaxHeap) {
	for {
		v, ok := h.ExtractMax()
		if !ok {
			break
		}
		fmt.Print(v, " ")
	}
	fmt.Println()
}

func main() {
	fmt.Println("Case 1: base operations")
	h1 := &MaxHeap{}
	for _, v := range []int{3, 2, 15, 5, 4, 45} {
		h1.Insert(v)
	}

	if max, ok := h1.ExtractMax(); ok {
		fmt.Println("ExtractMax:", max) // 45
	}
	if top, ok := h1.Peek(); ok {
		fmt.Println("Peek:", top) // 15
	}
	if max, ok := h1.ExtractMax(); ok {
		fmt.Println("ExtractMax:", max) // 15
	}

	fmt.Println("Case 2: remove concrete element")
	h2 := &MaxHeap{}
	for _, v := range []int{10, 30, 20, 8, 9, 7} {
		h2.Insert(v)
	}
	fmt.Println("Remove 20:", h2.Remove(20))
	fmt.Print("Extract sequence: ")
	printExtractAll(h2)

	fmt.Println("Case 3: update priority")
	h3 := &MaxHeap{}
	for _, v := range []int{12, 7, 25, 3, 17, 1} {
		h3.Insert(v)
	}
	fmt.Println("Heap array before update:", h3.array)
	fmt.Println("Update index 3 -> 40:", h3.UpdatePriority(3, 40))
	fmt.Println("Heap array after update:", h3.array)
	fmt.Print("Extract sequence: ")
	printExtractAll(h3)

	fmt.Println("Case 4: duplicates and negatives")
	h4 := &MaxHeap{}
	for _, v := range []int{-1, 5, 5, -3, 2, 9, 9} {
		h4.Insert(v)
	}
	fmt.Println("Remove 5:", h4.Remove(5))
	fmt.Print("Extract sequence: ")
	printExtractAll(h4)
}
