package main

import "fmt"

type TreeNode struct {
	Value int
	Left  *TreeNode
	Right *TreeNode
}

type BinarySearchTree struct {
	Root *TreeNode
}

// Insert вставляет новое значение в дерево
func (bst *BinarySearchTree) Insert(value int) {
	newNode := &TreeNode{Value: value}
	if bst.Root == nil {
		bst.Root = newNode
		return
	}
	bst.Root.insert(newNode)
}

func (node *TreeNode) insert(newNode *TreeNode) {
	if newNode.Value < node.Value {
		if node.Left == nil {
			node.Left = newNode
			return
		}
		node.Left.insert(newNode)
		return
	}

	if node.Right == nil {
		node.Right = newNode
		return
	}
	node.Right.insert(newNode)
}

// Search ищет значение в дереве и возвращает true, если оно найдено
func (bst *BinarySearchTree) Search(value int) bool {
	return bst.Root != nil && bst.Root.search(value)
}

func (node *TreeNode) search(value int) bool {
	if node == nil {
		return false
	}
	if value < node.Value {
		return node.Left.search(value)
	}
	if value > node.Value {
		return node.Right.search(value)
	}
	return true
}

// Delete удаляет узел со значением value и возвращает true, если удаление выполнено
func (bst *BinarySearchTree) Delete(value int) bool {
	var deleted bool
	bst.Root, deleted = deleteNode(bst.Root, value)
	return deleted
}

func deleteNode(node *TreeNode, value int) (*TreeNode, bool) {
	if node == nil {
		return nil, false
	}

	if value < node.Value {
		var deleted bool
		node.Left, deleted = deleteNode(node.Left, value)
		return node, deleted
	}

	if value > node.Value {
		var deleted bool
		node.Right, deleted = deleteNode(node.Right, value)
		return node, deleted
	}

	if node.Left == nil && node.Right == nil {
		return nil, true
	}

	if node.Left == nil {
		return node.Right, true
	}
	if node.Right == nil {
		return node.Left, true
	}

	successor := minNode(node.Right)
	node.Value = successor.Value
	var deleted bool
	node.Right, deleted = deleteNode(node.Right, successor.Value)
	return node, deleted
}

func minNode(node *TreeNode) *TreeNode {
	for node.Left != nil {
		node = node.Left
	}
	return node
}

// Preorder: root -> left -> right
func (bst *BinarySearchTree) Preorder() []int {
	result := make([]int, 0)
	preorder(bst.Root, &result)
	return result
}

func preorder(node *TreeNode, result *[]int) {
	if node == nil {
		return
	}
	*result = append(*result, node.Value)
	preorder(node.Left, result)
	preorder(node.Right, result)
}

// Inorder: left -> root -> right
func (bst *BinarySearchTree) Inorder() []int {
	result := make([]int, 0)
	inorder(bst.Root, &result)
	return result
}

func inorder(node *TreeNode, result *[]int) {
	if node == nil {
		return
	}
	inorder(node.Left, result)
	*result = append(*result, node.Value)
	inorder(node.Right, result)
}

// Postorder: left -> right -> root
func (bst *BinarySearchTree) Postorder() []int {
	result := make([]int, 0)
	postorder(bst.Root, &result)
	return result
}

func postorder(node *TreeNode, result *[]int) {
	if node == nil {
		return
	}
	postorder(node.Left, result)
	postorder(node.Right, result)
	*result = append(*result, node.Value)
}

func main() {
	bst := &BinarySearchTree{}
	for _, v := range []int{50, 30, 20, 40, 70, 60, 80} {
		bst.Insert(v)
	}

	fmt.Println("Search 40:", bst.Search(40))
	fmt.Println("Search 100:", bst.Search(100))

	fmt.Println("Preorder:", bst.Preorder())
	fmt.Println("Inorder:", bst.Inorder())
	fmt.Println("Postorder:", bst.Postorder())

	fmt.Println("Delete 20:", bst.Delete(20))
	fmt.Println("Delete 30:", bst.Delete(30))
	fmt.Println("Delete 50:", bst.Delete(50))
	fmt.Println("Inorder after delete:", bst.Inorder())
}
