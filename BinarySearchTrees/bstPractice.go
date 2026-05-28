package binarysearchtrees

import (
	"fmt"
	"math"
)

// floor is root.data <= key
func FloorInBST(root *TreeNode, key int) int {
	ans := -1

	if root == nil {
		return -1
	}

	curr := root
	for curr != nil {
		if curr.Val <= key {
			ans = curr.Val
			curr = curr.Right
		}else{
			curr = curr.Left
		}
	}

	return ans
}

func CeilInBST(root *TreeNode, key int) int {
	ans := -1

	if root == nil {
		return -1
	}

	curr := root
	for curr != nil {
		if curr.Val >= key {
			ans = curr.Val
			curr = curr.Left
		}else {
			curr = curr.Right
		}
	}

	return ans
}

func floorCeilInBST(root *TreeNode, key int) []int{
	if root == nil {
		return []int{-1,-1}
	}

	floor := FloorInBST(root, key)
	ceil := CeilInBST(root, key)

	return []int{floor, ceil}
}

func InsertIntoBST(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return &TreeNode{Val: val}
	}

	if root.Val <= val {
		root.Right = InsertIntoBST(root.Right, val);
	}else{
		root.Left = InsertIntoBST(root.Left, val);
	}

	return root;
}

func InsertIntoBSTIterative(root *TreeNode, val int) *TreeNode{
	if root == nil {
		return &TreeNode{Val: val}
	}

	curr := root;

	for {
		if curr.Val <= val {
			if curr.Right != nil {
				curr = curr.Right
			}else{
				curr.Right = &TreeNode{Val: val}
				break;
			}
		}else{
			if curr.Left !=  nil {
				curr = curr.Left
			}else{
				curr.Left = &TreeNode{Val: val}
				break;
			}
		}
	}

	return root
}

func DeleteNodeInBST(root *TreeNode, key int) *TreeNode {
	if root == nil {
		return nil
	}
	
	if key < root.Val {
		root.Left = DeleteNodeInBST(root.Left, key)
	}else if key > root.Val {
		root.Right = DeleteNodeInBST(root.Right, key)
	}else{
		// node found

		if root.Left == nil {
			return root.Right
		}

		if root.Right == nil {
			return root.Left
		}

		min := root.Right
		for min.Left != nil {
			min = min.Left
		}

		root.Val = min.Val
		root.Right = DeleteNodeInBST(root.Right, min.Val)
	}

	return root
}

func BSTFromPreorder(preorder []int) *TreeNode {
	i := 0
	var build func(lower, upper int) *TreeNode

	build = func(lower, upper int) *TreeNode {
		if i >= len(preorder) {
			return nil 
		}

		val := preorder[i]

		if val < lower || val > upper {
			return nil
		}

		i++

		root := &TreeNode{Val: val}
		root.Left = build(lower, root.Val)
		root.Right = build(root.Val, upper)

		return root
	}

	return build(math.MinInt, math.MaxInt)
}

func isValidBST(root *TreeNode) bool {
	if root == nil {
		return true
	}

	var helper func(root *TreeNode, minVal, maxVal int64) bool

	helper = func(root *TreeNode, minVal, maxVal int64) bool {
		if root == nil {
			return true
		}

		if int64(root.Val) <= minVal || int64(root.Val) >= maxVal {
			return false
		}

		return helper(root.Left, minVal, int64(root.Val)) && helper(root.Right, int64(root.Val), maxVal)
	}

	return helper(root, math.MinInt64, math.MaxInt64)
}

func LowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	curr := root

	for curr != nil {
		if p.Val < curr.Val && q.Val < curr.Val {
			curr = curr.Left
		}else if p.Val > curr.Val && q.Val > curr.Val {
			curr = curr.Right
		}else{
			return curr
		}
	}

	return nil
}

func LowestCommonAncestorRecursive(root, p, q *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	if p.Val < root.Val && q.Val < root.Val {
		return LowestCommonAncestorRecursive(root.Left, p, q)
	}

	if p.Val > root.Val && q.Val > root.Val {
		return LowestCommonAncestorRecursive(root.Right, p, q)
	}

	return root
}

func inorderSuccessor(root *TreeNode, p *TreeNode) *TreeNode {
	var successor *TreeNode

	for root != nil {
		if root.Val > p.Val {
			successor = root
			root = root.Left
		}else{
			root = root.Right
		}
	}

	return successor
}

func inorderPredecessor(root *TreeNode, p *TreeNode) *TreeNode {
	var predecessor *TreeNode

	for root != nil {
		if root.Val < p.Val {
			predecessor = root
			root = root.Right
		}else{
			root = root.Left
		}
	}
	
	return predecessor
}

func TwoSumBST(root *TreeNode, k int) bool {
	var inorder []int

	var inorderTraversal func(root *TreeNode)
	inorderTraversal = func(root *TreeNode){
		if root == nil {
			return
		}

		inorderTraversal(root.Left)
		inorder = append(inorder, root.Val)
		inorderTraversal(root.Right)
	}

	inorderTraversal(root)

	i,j := 0,len(inorder) - 1

	for i < j {
		sum := inorder[i] + inorder[j]
		if sum == k {
			return true
		} else if sum < k {
			i++
		}else{
			j--
		}
	}

	return false
}

type BSTIterator struct {
	Stack []*TreeNode
}

func pushLeft(root *TreeNode, stack *[]*TreeNode) {
	for root != nil {
		*stack = append(*stack, root)
		root = root.Left
	}
}

func Constructor(root *TreeNode) BSTIterator {
	it := BSTIterator{
		Stack: []*TreeNode{},
	}

	pushLeft(root, &it.Stack)

	return it
}

func (this *BSTIterator) Next() int {
	n := len(this.Stack)
	node := this.Stack[n - 1]
	this.Stack = this.Stack[:n-1]

	pushLeft(node.Right, &this.Stack)

	return node.Val
}

func (this *BSTIterator) HasNext() bool {
	return len(this.Stack) > 0
}


func RecoverBST(root *TreeNode) {
	var first, second, prev *TreeNode

	var inorder func(*TreeNode)

	inorder = func(root *TreeNode) {
		if root == nil {
			return
		}

		inorder(root.Left)

		if prev != nil && prev.Val > root.Val {
			if first == nil {
				first = prev
			}
			second = root
		}

		prev = root
		
		inorder(root.Right)
	}

	inorder(root)

	first.Val, second.Val = second.Val, first.Val
}

type MaxSumBST struct {
	minVal int
	maxVal int
	sum int
	maxSum int
	isBST bool
}

func maxSumBST(root *TreeNode) int {
	var helper func(root *TreeNode) *MaxSumBST
	
	helper = func (root *TreeNode) *MaxSumBST {
		if root == nil {
			return &MaxSumBST{math.MaxInt, math.MinInt, 0, 0, true}
		}

		left := helper(root.Left)
		right := helper(root.Right)

		if left.isBST && right.isBST && left.maxVal < root.Val && right.minVal > root.Val {
			currSum := root.Val + left.sum + right.sum

			maxSum := max(currSum, max(left.maxSum, right.maxSum))

			minVal := min(root.Val, left.minVal)
			maxVal := max(root.Val, right.maxVal)

			return &MaxSumBST{minVal, maxVal, currSum, maxSum, true}
		}

		return &MaxSumBST{math.MaxInt, math.MinInt, 0, max(left.maxSum, right.maxSum), false}
	}

	return helper(root).maxSum
}


func BSTPracticeMain(){
	floorCeilBSTString := "[8, 4, 12, 2, 6, 10, 14]"
	floorCeilTree := TreeDeserialization(floorCeilBSTString)

	fmt.Printf("Floor and Ceil in BST: %v\n", floorCeilInBST(floorCeilTree, 15))

}