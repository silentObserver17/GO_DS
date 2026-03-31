package linkedlist

import "fmt"

type ListNode struct {
	Data int
	Next *ListNode
}

func ArrayToLinkedList(arr []int) *ListNode {
	if len(arr) == 0 {
		return nil
	}
	
	head := &ListNode{Data: arr[0]}
	current := head
	
	for i := 1; i < len(arr); i++ {
		current.Next = &ListNode{Data: arr[i]}
		current = current.Next
	}
	
	return head
}

func LLTraversal(head *ListNode) []int {
	var result []int
	
	current := head
	for current != nil {
		result = append(result, current.Data)
		current = current.Next
	}
	
	return result
}

func DeleteHead(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return nil
	}
	
	current := head
	current = current.Next
	
	return current
}

func DeleteTail(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return nil
	}
	
	current := head
	
	for current.Next.Next != nil {
		current = current.Next
	}
	
	current.Next = nil
	return head
}

func DeleteKthNode(head *ListNode, k int) *ListNode {
	if head == nil || k < 0 {
		return nil
	}
	
	if k == 1 {
		return head.Next
	}
	
	current := head
	var previous *ListNode 
	count := 0
	
	for current != nil {
		count++ 
		if count == k {
			previous.Next = current.Next
			return head
		}
		previous = current
		current = current.Next
	}
	
	return head
}

func DeleteDataX(head *ListNode, X int) *ListNode {
	if head == nil {
		return nil
	}
	
	if X == head.Data {
		return head.Next
	}
	
	current := head
	var previous *ListNode
	
	for current != nil {
		if current.Data == X {
			previous.Next = current.Next
			return head
		}
		previous = current
		current = current.Next
	}
	
	return head
}

func DeleteKthNode2(head *ListNode, k int) *ListNode {
	if head == nil || k < 0 {
		return nil
	}
	
	if k == 1 {
		return head.Next
	}
	
	current := head
	for i := 1; i < k - 1; i++ {
		current = current.Next
	}
	
	if current != nil && current.Next != nil {
		current.Next = current.Next.Next
	}
	
	return head
}

func InsertAtHead(head *ListNode, X int) *ListNode {
	if head == nil {
		return &ListNode{Data: X}
	}
	
	current := &ListNode{Data: X}
	current.Next = head
	
	return current
}

func InsertTail(head *ListNode, X int) *ListNode {
	if head == nil {
		return &ListNode{Data: X}
	}
	
	current := head
	
	for current.Next != nil {
		current = current.Next
	}
	
	newNode := &ListNode{Data: X}
	current.Next = newNode
	
	return head
}

func InsertKthPosition(head *ListNode, X int, K int) *ListNode {
	if K <= 0 {
		return &ListNode{Data: X}
	}
	
	if K == 1 {
		newNode := &ListNode{Data: X}
		newNode.Next = head
		return newNode
	}
	
	current := head
	
	for i := 1; i < K - 1 && current != nil; i++ {
		current = current.Next
	}
	
	if current != nil {
		newNode := &ListNode{Data: X}
		newNode.Next = current.Next
		current.Next = newNode
	}
	
	return head
}

func InsertBeforeX(head *ListNode, X, val int) *ListNode {
	if head == nil {
		return &ListNode{Data: val}
	}
	
	if head.Data == X {
		current := &ListNode{Data: X}
		current.Next = head
		
		return current
	}
	
	current := head
	for current.Next != nil {
		if current.Next.Data == X {
			newNode := &ListNode{Data: val}
			newNode.Next = current.Next
			current.Next = newNode
			break
		}
		current = current.Next
	}
	
	return head
}

func BasicsMain() {
	arr := []int{1,2,3,4,5}
	head := ArrayToLinkedList(arr)

	traversalLL := LLTraversal(head)
	fmt.Printf("LL Traversal: %v\n", traversalLL)
	
	headDelete := DeleteHead(head)
	fmt.Printf("Delete Head of LL: %v\n", LLTraversal(headDelete))
	
	tailDelete := DeleteTail(head)
	fmt.Printf("Delete Tail of LL: %v\n", LLTraversal(tailDelete))
	
	// kDelete := DeleteKthNode(head, 3)
	kDelete := DeleteKthNode2(head, 3)
	fmt.Printf("Delete Kth Node of LL: %v\n", LLTraversal(kDelete))
	
	xDelete := DeleteDataX(head, 4)
	fmt.Printf("Delete with Dataue X: %v\n", LLTraversal(xDelete))
	
	insertHead := InsertAtHead(head, 0)
	fmt.Printf("Insert At head: %v\n", LLTraversal(insertHead))
	
	insertTail := InsertTail(head, 6)
	fmt.Printf("Insert At Tail: %v\n", LLTraversal(insertTail))
	
	insertKth := InsertKthPosition(head, 7, 3)
	fmt.Printf("Insert At Kth: %v\n", LLTraversal(insertKth))
	
	insertBeforeX := InsertBeforeX(head, 2, 8)
	fmt.Printf("Insert Before X: %v\n", LLTraversal(insertBeforeX))
}