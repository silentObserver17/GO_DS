package binarytrees

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type TreeNode struct {
	Data int
	Left *TreeNode
	Right *TreeNode
}

func TreeSerialization(root *TreeNode) string {
	if root == nil {
		return ""
	}

	var sb strings.Builder
	
	que := []*TreeNode{root}

	for len(que) != 0 {
		node := que[0]
		que = que[1:]

		if node == nil {
			sb.WriteString("null,")
		}else {
			sb.WriteString(strconv.Itoa(node.Data))
			sb.WriteString(",")
			que = append(que, node.Left)
			que = append(que, node.Right)
		}
	}

	
	return sb.String()
}

func TreeDeserialization(data string) *TreeNode {
	if(len(data) == 0 || data == "[]"){
		return nil
	}

	data = strings.Trim(data, "[]")
	data = strings.TrimSuffix(data, ",")

	nodes := strings.Split(data, ",")
	
	// root
	val, _ := strconv.Atoi(nodes[0])
	root := &TreeNode{Data: val}

	que := []*TreeNode{root}
	i := 1

	for len(que) != 0 && i < len(nodes) {
		curr := que[0]
		que = que[1:]

		if(i < len(nodes) && strings.TrimSpace(nodes[i]) != "null"){
			val, _ = strconv.Atoi(strings.TrimSpace(nodes[i]))
			curr.Left = &TreeNode{Data: val}
			que = append(que, curr.Left)
		}
		i++

		if(i < len(nodes) && strings.TrimSpace(nodes[i]) != "null"){
			val, _ = strconv.Atoi(strings.TrimSpace(nodes[i]))
			curr.Right = &TreeNode{Data: val}
			que = append(que, curr.Right)
		}
		i++
	}

	return root
}

func InorderTraversalRecursion(root *TreeNode) {
	if root == nil {
		return
	}

	InorderTraversalRecursion(root.Left)
	fmt.Printf("%d -> ", root.Data)
	InorderTraversalRecursion(root.Right)
}

func InorderTraversalIterative(root *TreeNode) []int {
	var result []int
	
	if root == nil {
		return result
	}

	stack := []*TreeNode{}
	curr := root
	
	for curr != nil || len(stack) > 0 {
		if curr != nil {
			stack = append(stack, curr)
			curr = curr.Left
		}else{
			if len(stack) == 0{
				break
			}
			
			curr = stack[len(stack) - 1]
			stack = stack[:len(stack) - 1]

			result = append(result, curr.Data)
			curr = curr.Right
		}
		
	}

	return result
}

func PreorderTraversalRecursion(root *TreeNode) {
	if root == nil {
		return
	}

	fmt.Printf("%d -> ", root.Data)
	PreorderTraversalRecursion(root.Left)
	PreorderTraversalRecursion(root.Right)
}

func PreorderTraversalIterative(root *TreeNode) []int {
	var result []int
	if root == nil {
		return result
	}

	stack := []*TreeNode{root}

	for len(stack) != 0 {
		node := stack[len(stack) - 1]
		stack = stack[:len(stack) - 1]
		result = append(result, node.Data)
		
		if node.Right != nil {
			stack = append(stack, node.Right)
		}

		if node.Left != nil {
			stack = append(stack, node.Left)
		}
	}

	return result
}

func PostorderTraversalRecursion(root *TreeNode) {
	if root == nil {
		return
	}

	PostorderTraversalRecursion(root.Left)
	PostorderTraversalRecursion(root.Right)
	fmt.Printf("%d -> ", root.Data)
}

func PostorderTraversalIterative(root *TreeNode) []int {
	var result []int
	if root == nil {
		return result
	}

	stack := []*TreeNode{root}
	stack2 := []*TreeNode{}

	for len(stack) != 0 {
		node := stack[len(stack) - 1]
		stack = stack[:len(stack) - 1]
		
		stack2 = append(stack2, node)

		if node.Left != nil {
			stack = append(stack, node.Left)
		}
		
		if node.Right != nil {
			stack = append(stack, node.Right)
		}
	}

	for i := len(stack2) - 1; i >= 0; i-- {
		result = append(result, stack2[i].Data)
	}

	return result
}

func LevelOrderTraversal(root *TreeNode) [][]int {
	var result [][]int
	if root == nil {
		return result
	}

	que := []*TreeNode{root}

	for len(que) != 0 {
		size := len(que)

		var level []int
		for i:= 0; i < size; i++ {
			node := que[0]
			que = que[1:]

			level = append(level, node.Data)

			if node.Left != nil {
				que = append(que, node.Left)
			}

			if node.Right != nil {
				que = append(que, node.Right)
			}
		}

		result = append(result, level)
	}

	return result
}

func MorrisInorderTraversal(root *TreeNode) []int {
	var result []int
	if root == nil {
		return result
	}

	curr := root

	for curr != nil {
		if(curr.Left == nil){
			result = append(result, curr.Data)
			curr = curr.Right
		}else{
			prev := curr.Left

			for prev.Right != nil && prev.Right != curr {
				prev = prev.Right
			}

			if(prev.Right == nil){
				prev.Right = curr
				curr = curr.Left
			}else{
				prev.Right = nil
				result = append(result, curr.Data)
				curr = curr.Right
			}
		}
	}

	return result;
}

func MorrisPostorderTraversal(root *TreeNode) []int {
	var result []int
	if root == nil {
		return result
	}

	curr := root

	for curr != nil {
		if curr.Right == nil {
			result = append(result, curr.Data)
			curr = curr.Left
		}else{
			prev := curr.Right

			for prev.Left != nil && prev.Left != curr {
				prev = prev.Left
			}

			if prev.Left == nil {
				result = append(result, curr.Data)
				prev.Left = curr
				curr = curr.Right
			}else{
				prev.Left = nil
				curr = curr.Left
			}
		}
	}

	slices.Reverse(result)
	return result
}

func TraversalMain(){
	inorderTraversalString := "[4,2,5,3,null,7,6,null,9,null,null,8,null,1,null]"
	traversalTree := TreeDeserialization(inorderTraversalString)

	fmt.Print("INORDER TRAVERSAL: ") 
	InorderTraversalRecursion(traversalTree)
	fmt.Println()
	fmt.Print("PREORDER TRAVERSAL: ") 
	PreorderTraversalRecursion(traversalTree)
	fmt.Println()
	fmt.Print("POSTORDER TRAVERSAL: ") 
	PostorderTraversalRecursion(traversalTree)
	fmt.Println()

	fmt.Printf("INORDER ITERATIVE: %v\n", InorderTraversalIterative(traversalTree))
	fmt.Printf("PREORDER ITERATIVE: %v\n", PreorderTraversalIterative(traversalTree))
	fmt.Printf("POSTORDER ITERATIVE: %v\n", PostorderTraversalIterative(traversalTree))
	fmt.Printf("LEVELORDER TRAVERSAL: %v\n", LevelOrderTraversal(traversalTree))
	fmt.Printf("MORRIS INORDER TRAVERSAL: %v\n", MorrisInorderTraversal(traversalTree))
	fmt.Printf("MORRIS POSTORDER TRAVERSAL: %v\n", MorrisPostorderTraversal(traversalTree))
}