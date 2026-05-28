package binarysearchtrees

import (
	"fmt"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val int
	Left *TreeNode
	Right *TreeNode
}

func TreeDeserialization(data string) *TreeNode {
	if len(data) == 0 {
		return nil
	}

	data = strings.Trim(data, "[]")
	data = strings.TrimSuffix(data, ",")

	nodes := strings.Split(data, ",")

	val, _ := strconv.Atoi(nodes[0])

	root := &TreeNode{Val: val}
	queue := []*TreeNode{root}

	i := 1
	for i < len(nodes) && len(queue) != 0 {
		curr := queue[0]
		queue = queue[1:]

		if i < len(nodes) && strings.TrimSpace(nodes[i]) != "null" {
			val, _ = strconv.Atoi(strings.TrimSpace(nodes[i]))
			curr.Left = &TreeNode{Val: val}
			queue = append(queue, curr.Left)
		}
		i++

		if i < len(nodes) && strings.TrimSpace(nodes[i]) != "null" {
			val, _ = strconv.Atoi(strings.TrimSpace(nodes[i]))
			curr.Right = &TreeNode{Val: val}
			queue = append(queue, curr.Right)
		}
		i++
	}

	return root
}

func SearchInBST(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return nil
	}

	curr := root

	for curr != nil {
		if curr.Val == val {
			return curr
		}

		if curr.Val > val {
			curr = curr.Left
		}else{
			curr = curr.Right
		}
	}

	return nil
}

func MinInBST(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	curr := root
	for curr.Left != nil {
		curr = curr.Left
	}

	return curr
}

func MaxInBST(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	curr := root
	for curr.Right != nil {
		curr = curr.Right
	}

	return curr
}



func BinarySearchTreesConecptMain(){
	bstSearchTreeString := "[4,2,7,1,3]"
	bstSearchTree := TreeDeserialization(bstSearchTreeString)

	fmt.Printf("Binary Search in BST: %d\n", SearchInBST(bstSearchTree, 2).Val)
	fmt.Printf("Min in BST: %d\n", MinInBST(bstSearchTree).Val)
	fmt.Printf("Max in BST: %d\n", MaxInBST(bstSearchTree).Val)

}