package main

import "fmt"

type Stack struct {
	elements []any
}

// Push добавляет элемент в стек
func (s *Stack) Push(value any) {
	s.elements = append(s.elements, value)
}

// Pop удаляет верхний элемент из стека и возвращает его
func (s *Stack) Pop() (any, bool) {
	if len(s.elements) == 0 {
		return nil, false
	}

	index := len(s.elements) - 1
	element := s.elements[index]
	s.elements = s.elements[:index]
	return element, true
}

// Peek возвращает верхний элемент стека без его удаления
func (s *Stack) Peek() (any, bool) {
	if len(s.elements) == 0 {
		return nil, false
	}

	index := len(s.elements) - 1
	element := s.elements[index]
	return element, true
}

type Queue struct {
	elements []any
}

// Enqueue добавляет элемент в конец очереди
func (q *Queue) Enqueue(value any) {
	q.elements = append(q.elements, value)
}

// Dequeue удаляет элемент из начала очереди и возвращает его
func (q *Queue) Dequeue() (any, bool) {
	if len(q.elements) == 0 {
		return nil, false
	}

	element := q.elements[0]
	q.elements = q.elements[1:]
	return element, true
}

// Peek возвращает первый элемент очереди без его удаления
func (q *Queue) Peek() (any, bool) {
	if len(q.elements) == 0 {
		return nil, false
	}

	element := q.elements[0]
	return element, true
}

func main() {
	queue := &Queue{}
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)
	queue.Enqueue("Hi")

	fmt.Println(queue.Peek())    // Вывод: 1 true
	fmt.Println(queue.Dequeue()) // Вывод: 1 true
	fmt.Println(queue.Dequeue()) // Вывод: 2 true
	fmt.Println(queue.Dequeue()) // Вывод: 3 true
	fmt.Println(queue.Peek())    // Вывод: Hi true

	fmt.Println("Example Stack")
	stack := &Stack{}
	stack.Push("Hi")
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)

	fmt.Println(stack.Pop())  // Вывод: 3 true
	fmt.Println(stack.Pop())  // Вывод: 2 true
	fmt.Println(stack.Pop())  // Вывод: 1 true
	fmt.Println(stack.Peek()) // Вывод: Hi true
}
