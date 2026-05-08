package binarytrees

import (
	"fmt"
	"sort"
)

func DepthBinaryTree(root *TreeNode) int {
	if root == nil {
		return 0
	}

	left := DepthBinaryTree(root.Left)
	right := DepthBinaryTree(root.Right)

	return 1 + max(left, right)
}

func abs(x int) int {
    if x < 0 {
        return -x
    }
    return x
}

func IsBalanced(root *TreeNode) bool {
	if root == nil {
		return true
	}

	var helper func(*TreeNode) int

	helper = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		left := helper(node.Left)
		if left == -1 {
			return -1
		}
		right := helper(node.Right)
		if right == -1 {
			return -1
		}

		if abs(left - right) > 1 {
			return -1;
		}

		return 1 + max(left, right)
	}

	if helper(root) == -1{
		return false
	}

	return true
}

func DiameterBinaryTree(root *TreeNode) int {
	if root == nil {
		return 0
	}

	maxi := -100_000
	
	var helper func(root *TreeNode) int 

	helper = func(root *TreeNode) int {
		if root == nil {
			return 0
		}
		
		left := helper(root.Left)
		right := helper(root.Right)

		maxi = max(maxi, left + right + 1)

		return 1 + max(left, right)
	}
	
	helper(root)

	return maxi
}

func MaximumPathSum(root *TreeNode) int {
	if root == nil {
		return 0
	}

	maxi := -100_000_000

	var helper func(root *TreeNode) int

	helper = func(root *TreeNode) int {
		if root == nil {
			return 0
		}

		left := max(helper(root.Left), 0)
		right := max(helper(root.Right), 0)

		maxi = max(maxi, (left + right + root.Data))

		return root.Data + max(left, right)
	}

	helper(root)

	return maxi
}

func TreesIdentical(p, q *TreeNode) bool {
	if p == nil && q == nil {
		return true
	}

	if p == nil || q == nil {
		return false
	}

	if p.Data != q.Data {
		return false
	}

	left := TreesIdentical(p.Left, q.Left)
	right := TreesIdentical(p.Right, q.Right)

	return left && right
}

func ZigZagTraversal(root *TreeNode) [][]int {
	var result [][]int
	if root == nil {
		return result
	}

	var que []*TreeNode
	que = append(que, root)
	
	reverse := false
	for len(que) != 0 {
		size := len(que)

		inner := make([]int, size)
		for i := 0; i < size; i++ {
			node := que[0]
			que = que[1:]

			if reverse {
				inner[size - 1 - i] = node.Data
			}else{
				inner[i] = node.Data
			}
			
			if node.Left != nil {
				que = append(que, node.Left)
			}

			if node.Right != nil {
				que = append(que, node.Right)
			}
		}

		reverse = !reverse

		result = append(result, inner)
	}

	return result
}

func isLeafNode(node *TreeNode) bool {
	return node != nil && node.Left == nil && node.Right == nil
}

func traverseLeftNodes(root *TreeNode, result *[]int) {
	curr := root.Left

	for curr != nil {
		if !isLeafNode(curr){
			*result = append(*result, curr.Data)
		}

		if curr.Left != nil{
			curr = curr.Left
		}else{
			curr = curr.Right
		}
	}
}

func traverseLeafNodes(root *TreeNode, result *[]int){
	if isLeafNode(root){
		*result = append(*result, root.Data)
		return
	}

	if root.Left != nil {
		traverseLeafNodes(root.Left, result)
	}

	if root.Right != nil {
		traverseLeafNodes(root.Right, result)
	}
}

func traverseRightNodes(root *TreeNode, result *[]int) {
	curr := root.Right
	var stack []int

	for curr != nil {
		if !isLeafNode(curr){
			stack = append(stack, curr.Data)
		}

		if curr.Right != nil{
			curr = curr.Right
		}else{
			curr = curr.Left
		}
	}

	for i := len(stack) - 1; i >= 0; i-- {
    	*result = append(*result, stack[i])
	}
}

func BoundaryTraversal(root *TreeNode) []int {
	var result []int
	if root == nil {
		return result
	}

	if(!isLeafNode(root)){
		result = append(result, root.Data)
	}

	traverseLeftNodes(root, &result)
	traverseLeafNodes(root, &result)
	traverseRightNodes(root, &result)

	return result
}

type nodeinfo struct {
	val int
	row int
}

type verticalItem struct {
	node *TreeNode
	row int
	col int
}

func VerticalOrderTraversal(root *TreeNode) [][]int {
	var result [][]int
	if root == nil {
		return result
	}

	colMap := make(map[int][]nodeinfo)

	que := []verticalItem{{root, 0, 0}}

	minCol, maxCol := 0, 0
	
	for len(que) != 0 {
		item := que[0]
		que = que[1:]

		node, row, col := item.node, item.row, item.col

		colMap[col] = append(colMap[col], nodeinfo{node.Data, row})
		
		if col < minCol {
			minCol = col
		}

		if col > maxCol {
			maxCol = col
		}

		if node.Left != nil {
			que = append(que, verticalItem{node.Left, row + 1, col - 1})
		}

		if node.Right != nil {
			que = append(que, verticalItem{node.Right, row + 1, col + 1})
		}
	}

	for i := minCol; i <= maxCol; i++ {
		nodes := colMap[i]

		sort.Slice(nodes, func(i,j int) bool {
			if nodes[i].row == nodes[j].row {
				return nodes[i].val < nodes[j].val
			}
			return nodes[i].row < nodes[j].row
		})

		var colVals []int
		for _,n := range nodes {
			colVals = append(colVals, n.val)
		}

		result = append(result, colVals)
	}
	
	return result
}

func RightSideView(root *TreeNode) []int {
	var result []int
	if root == nil {
		return result
	}

	que := []*TreeNode{root}
	
	for len(que) != 0 {
		size := len(que)

		for i := 0; i < size; i++ {
			node := que[0]
			que = que[1:]

			if i == size - 1 {
				result = append(result, node.Data)
			}

			if node.Left != nil {
				que = append(que, node.Left)
			}
			
			if node.Right != nil {
				que = append(que, node.Right)
			}
		}
	}
	
	return result
}

func SymmetricBinaryTree(root *TreeNode) bool {
	if root == nil {
		return true
	}

	var helper func(p, q *TreeNode) bool

	helper = func(p, q *TreeNode) bool {
		if p == nil && q == nil {
			return true
		}

		if p == nil || q == nil {
			return false
		}

		if p.Data != q.Data {
			return false
		}

		left := helper(p.Left, q.Right)
		right := helper(p.Right, q.Left)

		return left && right
	}

	return helper(root.Left, root.Right)
}


func MediumBTMain(){
	depthTreeString := "[3,9,20,null,null,15,7]"
	depthTree := TreeDeserialization(depthTreeString)

	fmt.Printf("Depth of Binary Tree: %d\n", DepthBinaryTree(depthTree))

	balancedTreeString := "[3,9,20,null,null,15,7]"
	balancedTree := TreeDeserialization(balancedTreeString)

	fmt.Printf("Is Tree Balanced: %t\n", IsBalanced(balancedTree))

	diameterTreeString := "[1,2,3,4,5]"
	diameterTree := TreeDeserialization(diameterTreeString)

	fmt.Printf("Diameter of Binary Tree: %v\n", DiameterBinaryTree(diameterTree))

	pathSumString := "[-10,9,20,null,null,15,7]"
	pathTree := TreeDeserialization(pathSumString)

	fmt.Printf("Maximum Path Sum: %d\n", MaximumPathSum(pathTree))

	identicalPathLeftString := "[1,2,1]"
	identicalPathRightString := "[1,1,2]"

	identicalPathLeftTree := TreeDeserialization(identicalPathLeftString)
	identicalPathRightTree := TreeDeserialization(identicalPathRightString)

	fmt.Printf("Are Trees Identical: %t\n", TreesIdentical(identicalPathLeftTree, identicalPathRightTree))

	zigzagString := "[3,9,20,null,null,15,7]"
	zigzagTree := TreeDeserialization(zigzagString)

	fmt.Printf("ZigZag Traversal: %v\n", ZigZagTraversal(zigzagTree))

	boundaryTreeString := "[1, 2, 3, 4, 5, 6, 7, null, null, 8, 9, null, null, null, null]"
	boundaryTree := TreeDeserialization(boundaryTreeString)

	fmt.Printf("Boundary Traversal: %v\n", BoundaryTraversal(boundaryTree))

	verticalOrderString := "[3,9,20,null,null,15,7]"
	verticalOrderTree := TreeDeserialization(verticalOrderString)

	fmt.Printf("Vertical Order Traversal: %v\n", VerticalOrderTraversal(verticalOrderTree))


	rightSideString := "[1,2,3,4,null,null,null,5]"
	rightSideTree := TreeDeserialization(rightSideString)

	fmt.Printf("Right Side View: %v\n", RightSideView(rightSideTree))

	symmetricTreeString := "[1, 2, 2, 3, 4, 4, 3]"
	symmetricTree := TreeDeserialization(symmetricTreeString)

	fmt.Printf("Is Tree Symmetric: %t\n", SymmetricBinaryTree(symmetricTree))
}