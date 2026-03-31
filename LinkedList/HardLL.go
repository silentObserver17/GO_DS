package linkedlist

import (
	"fmt"
)

// Input: head -> 1 -> 2 -> 3 -> 4 -> 5, k = 2
// Output: head -> 2 -> 1 -> 4 -> 3 -> 5
func ReverseLLInKGroups(head *ListNode, k int) *ListNode {
	if head == nil || k == 1 {
		return head
	}

	dummy := &ListNode{Data: 0}
	dummy.Next = head

	prevTail := dummy

	for {
		groupStart := prevTail.Next
		temp := groupStart

		for i := 0; i < k; i++ {
			if temp == nil {
				return dummy.Next
			}
			temp = temp.Next
		}

		var prev *ListNode
		curr := groupStart
		var next *ListNode

		for i := 0; i < k; i++ {
			next = curr.Next

			curr.Next = prev
			prev = curr
			curr = next
		}

		prevTail.Next = prev
		groupStart.Next = curr
		prevTail = groupStart
	}
}

func RotateLinkedList(head *ListNode, k int) *ListNode {
	if head == nil || head.Next == nil || k <= 0 {
		return head
	}

	length := 1
	tail := head

	for tail.Next != nil {
		length++
		tail = tail.Next
	}

	k = k % length
	if k == 0 {
		return head
	}

	tail.Next = head // making it circular.

	newTail := head
	for i := 1; i < length-k; i++ {
		newTail = newTail.Next
	}

	newHead := newTail.Next
	newTail.Next = nil

	return newHead
}

func MergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	if list1 == nil {
		return list2
	}

	if list2 == nil {
		return list1
	}

	dummy := &ListNode{Data: 0}
	temp := dummy

	for list1 != nil && list2 != nil {
		if list1.Data <= list2.Data {
			temp.Next = list1
			list1 = list1.Next
		} else {
			temp.Next = list2
			list2 = list2.Next
		}
		temp = temp.Next
	}

	if list1 != nil {
		temp.Next = list1
	}

	if list2 != nil {
		temp.Next = list2
	}

	return dummy.Next
}

type FlattenListNode struct {
	Val   int
	Next  *FlattenListNode
	Child *FlattenListNode
}

func flattenMergeList(list1, list2 *FlattenListNode) *FlattenListNode {
	dummy := &FlattenListNode{Val: -1}
	temp := dummy

	for list1 != nil && list2 != nil {
		if list1.Val <= list2.Val {
			temp.Child = list1
			temp = list1
			list1 = list1.Child
		} else {
			temp.Child = list2
			temp = list2
			list2 = list2.Child
		}
		temp.Next = nil
	}

	if list1 != nil {
		temp.Child = list1
	}

	if list2 != nil {
		temp.Child = list2
	}

	if dummy.Child != nil {
		dummy.Child.Next = nil
	}

	return dummy.Child
}

func flattenLinkedList(head *FlattenListNode) *FlattenListNode {
	if head == nil || head.Next == nil {
		return head
	}

	mergedHead := flattenLinkedList(head.Next)

	head = flattenMergeList(head, mergedHead)

	return head
}

type RandomList struct {
	Val    int
	Next   *RandomList
	Random *RandomList
}

func CopyRandomList(head *RandomList) *RandomList {
	if head == nil {
		return head
	}

	listMap := make(map[*RandomList]*RandomList)

	curr := head

	for curr != nil {
		listMap[curr] = &RandomList{Val: curr.Val}
		curr = curr.Next
	}

	curr = head
	for curr != nil {
		listMap[curr].Next = listMap[curr.Next]
		listMap[curr].Random = listMap[curr.Random]
		curr = curr.Next
	}

	return listMap[head]
}

func CopyRandomListOptimal(head *RandomList) *RandomList {
	if head == nil {
		return head
	}

	curr := head
	for curr != nil {
		copy := &RandomList{Val: curr.Val}
		copy.Next = curr.Next
		curr.Next = copy
		curr = curr.Next.Next
	}

	curr = head
	for curr != nil {
		if curr.Random != nil {
			curr.Next.Random = curr.Random.Next
		}
		curr = curr.Next.Next
	}

	newHead := head.Next
	copyCurr := newHead
	curr = head

	for curr != nil {
		curr.Next = curr.Next.Next
		if copyCurr.Next != nil {
			copyCurr.Next = copyCurr.Next.Next
		}
		curr = curr.Next
		copyCurr = copyCurr.Next
	}

	return newHead
}

func HardLLMain() {
	rotateArr := []int{1, 2, 3, 4, 5}
	rotateLL := ArrayToLinkedList(rotateArr)
	rotateLL = RotateLinkedList(rotateLL, 7)
	fmt.Printf("Rotating Linked List: %v\n", LLTraversal(rotateLL))

}
