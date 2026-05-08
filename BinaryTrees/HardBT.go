package binarytrees

import (
	"fmt"
)

func RootToLeafPath(root *TreeNode, x int) []int {
	var path []int
	if root == nil {
		return path
	}

	var helper func(root *TreeNode) bool

	helper = func(root *TreeNode) bool {
		if root == nil {
			return false
		}

		path = append(path, root.Data)

		if root.Data == x {
			return true
		}
		
		if helper(root.Left) || helper(root.Right) {
			return true
		}
		
		path = path[:len(path) - 1]

		return false
	}

	if !helper(root){
		return []int{}
	}
	
	return path
}

func LCA(root, p, q *TreeNode) *TreeNode {
	if root == p || root == q || root == nil {
		return root
	}

	left := LCA(root.Left, p, q)
	right := LCA(root.Right, p, q)

	if left == nil {
		return right
	}else if right == nil {
		return left
	}else{
		return root;
	}
}

type WidthSaver struct {
	root *TreeNode
	index int
}

func MaximumWidthBinaryTree(root *TreeNode) int {
	if root == nil {
		return 0
	}

	ans := 0
	que := []WidthSaver{{root, 0}}

	for len(que) != 0 {
		size := len(que)
		left, right := 0, 0
		minInd := que[0].index
		
		for i := 0; i < size; i++ {
			item := que[0]
			que = que[1:]

			node, index := item.root, item.index
			currIndex := index - minInd

			if i == 0 {
				left = currIndex
			}

			if i == size - 1{
				right = currIndex
			}

			if node.Left != nil {
				que = append(que, WidthSaver{node.Left, 2*currIndex+1})
			}

			if node.Right != nil {
				que = append(que, WidthSaver{node.Right, 2*currIndex+2})
			}
		}

		ans = max(ans, right - left + 1)
	}

	return ans
}

func parentMapping(root *TreeNode, parentMap map[*TreeNode]*TreeNode) {
	que := []*TreeNode{root}

	for len(que) != 0{
		node := que[0]
		que = que[1:]

		if node.Left != nil {
			parentMap[node.Left] = node
			que = append(que, node.Left)
		}

		if node.Right != nil {
			parentMap[node.Right] = node
			que = append(que, node.Right)
		}
	}
}


func distanceK(root *TreeNode, target *TreeNode, k int) []int {
	var result []int
	if root == nil || target == nil {
		return result
	}

	parentMap := make(map[*TreeNode]*TreeNode)
	parentMapping(root, parentMap)

	visited := make(map[*TreeNode]struct{})
	que := []*TreeNode{target}
	visited[target] = struct{}{}
	level := 0
	
	for len(que) != 0 {
		if level == k {
			break
		}
		
		size := len(que)
		for i := 0; i < size; i++ {
			node := que[0]
			que = que[1:]

			if node.Left != nil{
				if _,ok := visited[node.Left]; !ok {
					que = append(que, node.Left)
					visited[node.Left] = struct{}{}
				}
			}

			if node.Right != nil{
				if _,ok := visited[node.Right]; !ok {
					que = append(que, node.Right)
					visited[node.Right] = struct{}{}
				}
			}

			val,exists := parentMap[node]
			if exists {
				if _, ok := visited[val]; !ok {
					que = append(que, val)
					visited[val] = struct{}{}
				}
			}
		}
		level++
	}

	for _,val := range que {
		result = append(result, val.Data)
	}

	return result
}

func burnTree(root *TreeNode, target *TreeNode) int {
	if root == nil || target == nil {
		return 0
	}

	parentMap := make(map[*TreeNode]*TreeNode)
	parentMapping(root, parentMap)

	visited := make(map[*TreeNode]struct{})
	que := []*TreeNode{target}
	visited[target] = struct{}{}
	level := 0

	for len(que) != 0 {
		size := len(que)
		burnedNewNodes := false

		for i := 0; i < size; i++ {
			node := que[0]
			que = que[1:]

			if node.Left != nil{
				if _,ok := visited[node.Left]; !ok {
					que = append(que, node.Left)
					visited[node.Left] = struct{}{}
					burnedNewNodes = true
				}
			}

			if node.Right != nil{
				if _,ok := visited[node.Right]; !ok {
					que = append(que, node.Right)
					visited[node.Right] = struct{}{}
					burnedNewNodes = true
				}
			}

			val,exists := parentMap[node]
			if exists {
				if _, ok := visited[val]; !ok {
					que = append(que, val)
					visited[val] = struct{}{}
					burnedNewNodes = true
				}
			}
		}

		if burnedNewNodes {
			level++	
		}
	}

	return level
}

func findLeftHeight(root *TreeNode) int {
	curr := root
	height := 0
	
	for curr != nil {
		height++
		curr = curr.Left
	}

	return height
}

func findRightHeight(root *TreeNode) int {
	curr := root
	height := 0
	
	for curr != nil {
		height++
		curr = curr.Right
	}

	return height
}

func countNodes(root *TreeNode) int {
	if root == nil {
		return 0
	}

	left := findLeftHeight(root)
	right := findRightHeight(root)

	if left == right {
		return 1 << left - 1
	}

	return 1 + countNodes(root.Left) + countNodes(root.Right)
}

func buildTree(preorder, inorder []int) *TreeNode {
	inorderMap := make(map[int]int)

	for ind, val := range inorder {
		inorderMap[val] = ind
	}

	var helper func(int, int, int, int) *TreeNode
	helper = func(preStart, preEnd, inStart, inEnd int) *TreeNode{
		if preStart > preEnd || inStart > inEnd {
			return nil
		}

		root := &TreeNode{
			Data: preorder[preStart],
		}

		inRoot := inorderMap[root.Data]
		numsLeft := inRoot - inStart

		root.Left = helper(preStart + 1, preStart + numsLeft, inStart, inRoot - 1)
		root.Right = helper(preStart + numsLeft + 1, preEnd, inRoot + 1, inEnd)

		return root
	}

	return helper(0, len(preorder) - 1, 0, len(inorder) - 1)
}

func buildTreePostorder(inorder, postorder []int) *TreeNode {
	inorderMap := make(map[int]int)

	for ind, val := range inorder {
		inorderMap[val] = ind
	}

	var helper func(int, int, int, int) *TreeNode
	helper = func(inStart, inEnd, postStart, postEnd int) *TreeNode{
		if postStart > postEnd || inStart > inEnd {
			return nil
		}

		root := &TreeNode{
			Data: postorder[postEnd],
		}

		inRoot := inorderMap[root.Data]
		numsLeft := inRoot - inStart

		root.Left = helper(inStart, inRoot - 1, postStart, postStart + numsLeft - 1)
		root.Right = helper(inRoot + 1, inEnd, postStart + numsLeft, postEnd - 1)

		return root
	}

	return helper(0, len(inorder) - 1, 0, len(postorder) - 1,)
}

func flattenBT(root *TreeNode){
	var prev *TreeNode

	var helper func(node *TreeNode)
	helper = func(node *TreeNode) {
		if node == nil {
			return
		}

		helper(node.Right)
		helper(node.Left)

		node.Right = prev
		node.Left = nil
		prev = node
	}

	helper(root)
}

func HardBTMain(){
	rootToLeafString := "[1,2,3,4,5,null,null,null,null,6,7]"
	rootToLeafTree := TreeDeserialization(rootToLeafString)

	fmt.Printf("Root to Leaf path: %v\n", RootToLeafPath(rootToLeafTree, 7))


	widthOfBinaryTreeString := "[1,3,2,5,null,null,9,6,null,7]"
	widthBinaryTree := TreeDeserialization(widthOfBinaryTreeString)

	fmt.Printf("Maximum Width of Binary Tree: %d\n", MaximumWidthBinaryTree(widthBinaryTree))

	distanceKString := "[3,5,1,6,2,0,8,null,null,7,4]"
	distanceKTree := TreeDeserialization(distanceKString)

	fmt.Printf("Nodes at distance K: %v\n", distanceK(distanceKTree, distanceKTree.Left, 2))

	burnTreeString := "[1, 2, 3, 4, null, 5, 6, null, 7]"
	burnTreeTree := TreeDeserialization(burnTreeString)

	fmt.Printf("Time taken to burn Tree: %d\n", burnTree(burnTreeTree, burnTreeTree))

	countNodesString := "[1,2,3,4,5,6]"
	countNodesTree := TreeDeserialization(countNodesString)

	fmt.Printf("Count Nodes: %d\n", countNodes(countNodesTree))

	preorder := []int{3,9,20,15,7}
	inorder := []int{9,3,15,20,7}
	
	treeBuild := buildTree(preorder, inorder)

	fmt.Printf("Building Tree from Preorder and Inorder: %s\n", TreeSerialization(treeBuild))
}