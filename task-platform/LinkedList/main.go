package main

import "fmt"

type Node struct {
	Value   any
	Next    *Node
	Previos *Node
}

type LinkedList struct {
	Head *Node
	End  *Node
}

// Добавление элемента в начало списка
func (list *LinkedList) Prepend(value any) {
	newNode := &Node{Value: value, Next: list.Head}
	if list.Head != nil {
		list.Head.Previos = newNode
	} else {
		list.End = newNode
	}
	list.Head = newNode
}

// Search ищет первое вхождение элемента по значению
func (list *LinkedList) Search(value any) (*Node, bool) {
	for node := list.Head; node != nil; node = node.Next {
		if node.Value == value {
			return node, true
		}
	}
	return nil, false
}

// Remove удаляет первое вхождение элемента и возвращает true, если удаление выполнено
func (list *LinkedList) Remove(value any) bool {
	for node := list.Head; node != nil; node = node.Next {
		if node.Value != value {
			continue
		}

		if node.Previos != nil {
			node.Previos.Next = node.Next
		} else {
			list.Head = node.Next
		}

		if node.Next != nil {
			node.Next.Previos = node.Previos
		} else {
			list.End = node.Previos
		}

		return true
	}
	return false
}

// Reverse инвертирует список на месте
func (list *LinkedList) Reverse() {
	current := list.Head
	list.Head, list.End = list.End, list.Head

	for current != nil {
		current.Next, current.Previos = current.Previos, current.Next
		current = current.Previos
	}
}

func (list *LinkedList) PrintBack() {
	for node := list.End; node != nil; node = node.Previos {
		fmt.Printf("%v -> ", node.Value)
	}
	fmt.Println("nil")
}

// Печать всех элементов списка
func (list *LinkedList) Print() {
	for node := list.Head; node != nil; node = node.Next {
		fmt.Printf("%v -> ", node.Value)
	}
	fmt.Println("nil")
}

func main() {
	list := &LinkedList{}
	list.Prepend(1)
	list.Prepend(2)
	list.Prepend(3)
	list.Print() // 3 -> 2 -> 1 -> nil

	fmt.Println(list.Remove(2)) // true
	list.Print()                // 3 -> 1 -> nil
	list.PrintBack()            // 1 -> 3 -> nil

	if node, ok := list.Search(1); ok {
		fmt.Println("Найдено:", node.Value)
	}

	list.Reverse()
	list.Print()     // 1 -> 3 -> nil
	list.PrintBack() // 3 -> 1 -> nil
}
