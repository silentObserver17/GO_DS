package linkedlist

import "fmt"

type DListNode struct {
	Data int
	Next *DListNode
	Prev *DListNode
}

func ArrayToDoublyLinkedList(arr []int) *DListNode {
	n := len(arr)
	if n == 0 {
		return nil
	}
	
	head := &DListNode{Data: arr[0]}
	current := head
	
	for i := 1; i < n; i++ {
		newNode := &DListNode{Data: arr[i]}
		current.Next = newNode
		newNode.Prev = current
		current = newNode
	}
	
	return head
}

func DLLdisplay(head *DListNode) []int {
	var result []int
	current := head
	
	for current != nil {
		result = append(result, current.Data)
		current = current.Next
	}
	
	return result
}

func DoublyDeleteHead(head *DListNode) *DListNode {
	if head == nil || head.Next == nil {
		return nil
	}
	
	current := head
	head = head.Next
	current.Next = nil
	head.Prev = nil
	
	return head
}

func DoublyDeleteTail(head *DListNode) *DListNode {
	if head == nil || head.Next == nil {
		return nil
	}
	
	current := head
	
	for current.Next != nil {
		current = current.Next
	}
	
	prev := current.Prev
	prev.Next = nil
	current.Prev = nil

	return head
}

func DoublyDeleteK(head *DListNode, k int) *DListNode {
	if head == nil || k <= 0 {
		return nil
	}
	
	if k == 1 {
		return DoublyDeleteHead(head)
	}
	
	current := head
	for i := 1; i < k && current != nil; i++ {
		current = current.Next
	}
	
	if current == nil {
		return head
	}
	
	if current.Next == nil {
		prev := current.Prev
		prev.Next = nil
		current.Prev = nil
	}else {
		prev := current.Prev
		next := current.Next
		
		prev.Next = next
		next.Prev = prev
		
		current.Prev = nil
		current.Next = nil
	}
	
	return head
}

func InsertBeforeHead(head *DListNode, data int) *DListNode {
	if head == nil {
		return &DListNode{Data: data}
	}
	
	current := &DListNode{Data: data}
	current.Next = head
	head.Prev = current
	
	return current
}

func InsertBeforeTail(head *DListNode, data int) *DListNode {
	if head == nil {
		return &DListNode{Data: data}
	}
	
	current := head
	
	for current.Next != nil {
		current = current.Next
	}
	
	if current.Prev == nil && current.Next == nil {
		newNode := &DListNode{Data: data}
		newNode.Next = current
		current.Prev = newNode
		
		return newNode
	}
	
	prev := current.Prev
	newNode := &DListNode{Data: data}
	
	prev.Next = newNode
	current.Prev = newNode
	
	newNode.Prev = prev
	newNode.Next = current
	
	return head
}

func InsertBeforeKthPosition(head *DListNode, X int, K int) *DListNode {
	if head == nil || K <= 0 {
		return &DListNode{Data: X}
	}
	
	if K == 1 {
		newNode := &DListNode{Data: X}
		newNode.Next = head
		head.Prev = newNode
		
		return newNode
	}
	
	current := head
	for i := 1; i < K && current != nil; i++ {
		current = current.Next
	}
	
	prev := current.Prev
	newNode := &DListNode{Data: X}
	
	prev.Next = newNode
	current.Prev = newNode
	
	newNode.Prev = prev
	newNode.Next = current
	
	return head
}

func BasicDLLMain(){
	arr := []int{1,2,3,4,5,6}
	head := ArrayToDoublyLinkedList(arr)
	
	fmt.Printf("Array to Doubly Linked List: %v\n", DLLdisplay(head))
	
	head = DoublyDeleteHead(head)
	fmt.Printf("Deleting Head of Doubly Linked List: %v\n", DLLdisplay(head))
	
	head = DoublyDeleteTail(head)
	fmt.Printf("Deleting Tail of Doubly Linked List: %v\n", DLLdisplay(head))
	
	head = DoublyDeleteK(head, 3)
	fmt.Printf("Deleting Kth of Doubly Linked List: %v\n", DLLdisplay(head))

	head = InsertBeforeHead(head, 22)
	fmt.Printf("Inserting Before Head of DLL: %v\n", DLLdisplay(head))
	
	head = InsertBeforeTail(head, 33)
	fmt.Printf("Inserting Before Tail of DLL: %v\n", DLLdisplay(head))

	head = InsertBeforeKthPosition(head, 7, 2)
	fmt.Printf("Inserting Before X Postition in DLL: %v\n", DLLdisplay(head))
}